package tray

import (
	"log"
	"runtime"
	"sync"
	"time"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/config"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/history"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/i18n"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/anim"
	appupdater "github.com/nsgo-dev/agy-monitor/apps/monitor/internal/updater"
	"github.com/nsgo-dev/nsgo/core"
	nsgodesktop "github.com/nsgo-dev/nsgo/desktop"
)

// Callbacks connects tray actions to the host application shell.
type Callbacks struct {
	OnOpenDesktop     func()
	OnOpenHUD         func()
	OnOpenView        func(ViewMode)
	OnFocusAgent      func(convID, agentID string)
	OnSettingsChange  func(model.Settings)
	OnHistoryViewOpen func()
	OnQuit            func()
}

// Options configures a tray Controller.
type Options struct {
	Provider    model.SnapshotProvider
	History     history.Aggregator
	Store       *config.Store
	Now         func() time.Time
	Callbacks   Callbacks
	ShowOnStart bool
}

// Controller manages the system tray icon, right-click menu, Pulse frosted-glass
// flyout panel, live snapshot subscription, and settings persistence.
type Controller struct {
	opts  Options
	state *State

	appCx  *core.Scope
	viewCx *core.Scope
	tray   *nsgodesktop.Tray
	panel  *nsgodesktop.Window

	toolTip string
	title   string

	// Reactive signals driving the flyout view.
	stateRevSig    *core.Signal[uint64]
	viewModeSig    *core.Signal[ViewMode]
	tabSig         *core.Signal[Tab]
	hoverDotColSig *core.Signal[int]
	hoverHistSig   *core.Signal[int]
	histRangeSig   *core.Signal[history.Range]
	histMetricSig  *core.Signal[string]
	sessionMenuSig *core.Signal[bool]
	settingsSig    *core.Signal[bool]
	animTickSig    *core.Signal[uint64]
	breathPhaseSig *core.Signal[float64]

	// Smooth hero/bar spring & dot-matrix loop (engine goroutine only).
	springs       *anim.SpringBank
	lastAnimStep  time.Time
	animRunning   bool
	breathRunning bool
	stopAnimTimer func() bool
	stopBreath    func() bool

	// Lightweight short-lived cache for tray History view queries.
	histCached    history.QueryResult
	histCachedAt  time.Time
	histCachedRng history.Range
	histHasCache  bool

	stopOnce sync.Once
	cancel   func()
	doneCh   chan struct{}
}

// New constructs a tray Controller. Call Start(app) inside nsgo.Run's App function.
func New(opts Options) *Controller {
	settings := model.DefaultSettings()
	if opts.Store != nil {
		settings = opts.Store.Get()
	}
	var initial model.AppSnapshot
	if opts.Provider != nil {
		initial = opts.Provider.Snapshot()
	}
	return &Controller{
		opts:    opts,
		state:   NewState(settings, initial),
		springs: anim.NewSpringBank(anim.DefaultSpringConfig()),
		doneCh:  make(chan struct{}),
	}
}

// State returns the underlying pure UI state (intended for tests and inspection).
func (ctl *Controller) State() *State { return ctl.state }

// Start creates the native system tray icon, Pulse flyout panel, menus,
// and subscribes to SnapshotProvider updates.
func (ctl *Controller) Start(app *core.Scope) {
	ctl.appCx = app
	ctl.applyAppearance(ctl.state.Settings.ThemeMode)

	ctl.panel = nsgodesktop.OpenPanel(app, nsgodesktop.PanelOptions{
		Width:       flyoutWidth,
		Height:      580,
		FitContent:  true,
		Transparent: true,
		HideOnBlur:  true,
		Material:    nsgodesktop.WindowMaterialPopover,
	}, ctl.FlyoutView)

	ctl.toolTip = TrayTooltipLang(ctl.state.Snapshot, ctl.state.SelectedConvID, ctl.state.Settings.Language)
	ctl.title = ctl.macTrayTitle()

	ctl.tray = nsgodesktop.NewTray(app, nsgodesktop.TrayOptions{
		Icon:     TrayIconPNG(app.Dark()),
		Template: runtime.GOOS == "darwin",
		Title:    ctl.title,
		Tooltip:  ctl.toolTip,
		Panel:    ctl.panel,
		Menu:     ctl.buildContextMenu,
	})

	// Keep tray icon contrast synced on non-macOS systems when appearance changes.
	app.Effect(func() {
		dark := app.Dark()
		if ctl.tray != nil {
			ctl.tray.SetIcon(TrayIconPNG(dark), runtime.GOOS == "darwin")
		}
	})

	// Clear transient popovers/hovers and pause animation loops whenever panel hides.
	if ctl.panel != nil {
		app.Effect(func() {
			vis := ctl.panel.Visible()
			if !vis {
				ctl.state.SessionMenuOpen = false
				ctl.state.SettingsOpen = false
				ctl.state.HoverDotCol = -1
				ctl.state.HoverHistIdx = -1
				if ctl.sessionMenuSig != nil {
					ctl.sessionMenuSig.Set(false)
				}
				if ctl.settingsSig != nil {
					ctl.settingsSig.Set(false)
				}
				if ctl.hoverDotColSig != nil {
					ctl.hoverDotColSig.Set(-1)
				}
				if ctl.hoverHistSig != nil {
					ctl.hoverHistSig.Set(-1)
				}
				ctl.stopBreathingLoop()
				if ctl.stopAnimTimer != nil {
					ctl.stopAnimTimer()
					ctl.stopAnimTimer = nil
				}
				ctl.animRunning = false
			} else {
				ctl.histHasCache = false
				ctl.syncHeroTargets(false)
				ctl.bumpState()
				ctl.kickAnimLoop()
			}
			ctl.notifyViewActivity()
		})
	}

	app.Cleanup(func() {
		ctl.Close()
	})

	ctl.startSubscription(app)

	if ctl.opts.ShowOnStart && ctl.panel != nil {
		ctl.ShowFlyout()
	}
}

// ToggleFlyout opens or closes the Pulse tray flyout panel.
func (ctl *Controller) ToggleFlyout() {
	if ctl.panel == nil {
		return
	}
	if ctl.panel.Visible() {
		ctl.HideFlyout()
	} else {
		ctl.ShowFlyout()
	}
}

// ShowFlyout shows and focuses the Pulse flyout panel.
func (ctl *Controller) ShowFlyout() {
	if ctl.panel == nil {
		return
	}
	ctl.histHasCache = false
	if ctl.tray != nil {
		if bounds, ok := ctl.tray.ClickBounds(); ok {
			ctl.panel.ShowAt(bounds, core.PlaceBottom)
			ctl.notifyViewActivity()
			return
		}
	}
	ctl.panel.Show()
	ctl.panel.Focus()
	ctl.notifyViewActivity()
}

// HideFlyout hides the Pulse flyout panel.
func (ctl *Controller) HideFlyout() {
	if ctl.panel != nil {
		ctl.panel.Hide()
	}
}

// InvalidateHistory clears the tray History query cache and triggers a reactive re-query
// (must be called on the engine goroutine).
func (ctl *Controller) InvalidateHistory() {
	ctl.histHasCache = false
	ctl.bumpState()
}

const trayPinSlot = "tray"

func (ctl *Controller) pinConversation(convID string) {
	if ctl.opts.Provider == nil {
		return
	}
	if h, ok := ctl.opts.Provider.(model.ConversationHydrator); ok {
		h.PinConversation(trayPinSlot, convID)
	}
}

func (ctl *Controller) notifyViewActivity() {
	visible := ctl.panel == nil || ctl.panel.Visible()
	if visible && ctl.state.View == ViewHistory && ctl.opts.Callbacks.OnHistoryViewOpen != nil {
		ctl.opts.Callbacks.OnHistoryViewOpen()
	}
}

// ApplySettings synchronizes external settings updates (e.g. from the desktop window)
// into the tray flyout without rewriting disk. Must be called on the engine goroutine.
func (ctl *Controller) ApplySettings(s model.Settings) {
	ctl.state.ApplySettings(s)
	if s.AutoFollowActive {
		ctl.pinConversation("")
	}
	ctl.applyAppearance(s.ThemeMode)
	ctl.syncTrayMetadata()
	ctl.bumpState()
}

// Close unsubscribes from snapshots and removes the tray icon.
func (ctl *Controller) Close() {
	ctl.stopOnce.Do(func() {
		ctl.pinConversation("")
		if ctl.cancel != nil {
			ctl.cancel()
		}
		close(ctl.doneCh)
		if ctl.tray != nil {
			ctl.tray.Remove()
			ctl.tray = nil
		}
	})
}

func (ctl *Controller) startSubscription(app *core.Scope) {
	if ctl.opts.Provider == nil {
		return
	}
	ch, cancel := ctl.opts.Provider.Subscribe()
	ctl.cancel = cancel
	go func() {
		for {
			select {
			case <-ctl.doneCh:
				return
			case snap, ok := <-ch:
				if !ok {
					return
				}
				snapCopy := snap
				app.Post(func() {
					ctl.state.ApplySnapshot(snapCopy)
					ctl.syncTrayMetadata()
					ctl.syncHeroTargets(false)
					ctl.bumpState()
					ctl.kickAnimLoop()
				})
			}
		}
	}()
}

func (ctl *Controller) updateSettings(mut func(*model.Settings)) {
	var next model.Settings
	if ctl.opts.Store != nil {
		var err error
		next, err = ctl.opts.Store.Update(mut)
		if err != nil {
			log.Printf("[tray] save settings failed: %v", err)
			return
		}
	} else {
		next = ctl.state.Settings
		if mut != nil {
			mut(&next)
		}
		next = config.Normalize(next)
	}

	prevLaunch := ctl.state.Settings.LaunchAtLogin
	ctl.state.ApplySettings(next)
	if next.AutoFollowActive {
		ctl.pinConversation("")
	}
	ctl.applyAppearance(next.ThemeMode)

	if next.LaunchAtLogin != prevLaunch && ctl.appCx != nil {
		nsgodesktop.SetLaunchAtLogin(ctl.appCx, next.LaunchAtLogin)
	}

	ctl.syncTrayMetadata()
	ctl.bumpState()
	if ctl.opts.Callbacks.OnSettingsChange != nil {
		ctl.opts.Callbacks.OnSettingsChange(next)
	}
}

func (ctl *Controller) applyAppearance(mode string) {
	cx := ctl.appCx
	if cx == nil {
		cx = ctl.viewCx
	}
	if cx == nil {
		return
	}
	switch mode {
	case "dark":
		cx.SetAppearance(core.AppearanceDark)
	case "light":
		cx.SetAppearance(core.AppearanceLight)
	default:
		cx.SetAppearance(core.AppearanceSystem)
	}
}

func (ctl *Controller) openDesktop() {
	view := ctl.state.View
	ctl.HideFlyout()
	if ctl.opts.Callbacks.OnOpenView != nil {
		ctl.opts.Callbacks.OnOpenView(view)
		return
	}
	if ctl.opts.Callbacks.OnOpenDesktop != nil {
		ctl.opts.Callbacks.OnOpenDesktop()
	}
}

func (ctl *Controller) now(fallback time.Time) time.Time {
	if ctl.opts.Now != nil {
		return ctl.opts.Now()
	}
	return fallback
}

func (ctl *Controller) queryHistory(now time.Time) history.QueryResult {
	if ctl.opts.History == nil {
		return history.QueryResult{Range: ctl.state.HistoryRange}
	}
	if ctl.histHasCache && ctl.histCachedRng == ctl.state.HistoryRange && now.Sub(ctl.histCachedAt) < 2*time.Second {
		return ctl.histCached
	}
	res := ctl.opts.History.Query(ctl.state.HistoryRange, now)
	ctl.histCached = res
	ctl.histCachedRng = ctl.state.HistoryRange
	ctl.histCachedAt = now
	ctl.histHasCache = true
	return res
}

func (ctl *Controller) focusAgent(convID, agentID string) {
	ctl.HideFlyout()
	if ctl.opts.Callbacks.OnFocusAgent != nil {
		ctl.opts.Callbacks.OnFocusAgent(convID, agentID)
		return
	}
	if ctl.opts.Callbacks.OnOpenDesktop != nil {
		ctl.opts.Callbacks.OnOpenDesktop()
	}
}

func (ctl *Controller) buildContextMenu() []nsgodesktop.MenuItem {
	tr := i18n.GetPtr(ctl.state.Settings.Language)
	checkLabel := tr.CheckUpdates + "…"
	return []nsgodesktop.MenuItem{
		{
			Label:    tr.MenuToggleFlyout,
			OnSelect: func() { ctl.ToggleFlyout() },
		},
		{
			Label:    tr.MenuOpenDesktop,
			OnSelect: func() { ctl.openDesktop() },
		},
		{
			Label: tr.HUDToggleTip,
			OnSelect: func() {
				ctl.HideFlyout()
				if ctl.opts.Callbacks.OnOpenHUD != nil {
					ctl.opts.Callbacks.OnOpenHUD()
					return
				}
				ctl.openDesktop()
			},
		},
		{Separator: true},
		{
			Label:   tr.MenuAutoFollow,
			Checked: ctl.state.Settings.AutoFollowActive,
			OnSelect: func() {
				next := !ctl.state.Settings.AutoFollowActive
				ctl.updateSettings(func(s *model.Settings) {
					s.AutoFollowActive = next
				})
			},
		},
		{
			Label: checkLabel,
			OnSelect: func() {
				if ctl.appCx != nil {
					appupdater.CheckNow(ctl.appCx)
				}
			},
		},
		{Separator: true},
		{
			Label: tr.MenuQuit,
			Role:  nsgodesktop.MenuQuit,
			OnSelect: func() {
				if ctl.opts.Callbacks.OnQuit != nil {
					ctl.opts.Callbacks.OnQuit()
					return
				}
				if ctl.appCx != nil {
					ctl.appCx.Quit()
				}
			},
		},
	}
}

func (ctl *Controller) syncTrayMetadata() {
	if ctl.tray == nil {
		return
	}
	if tip := TrayTooltipLang(ctl.state.Snapshot, ctl.state.SelectedConvID, ctl.state.Settings.Language); tip != ctl.toolTip {
		ctl.tray.SetTooltip(tip)
		ctl.toolTip = tip
	}
	if runtime.GOOS == "darwin" {
		if title := ctl.macTrayTitle(); title != ctl.title {
			ctl.tray.SetTitle(title)
			ctl.title = title
		}
	}
}

func (ctl *Controller) macTrayTitle() string {
	if runtime.GOOS != "darwin" {
		return ""
	}
	return TrayTitle(ctl.state.Snapshot, ctl.state.SelectedConvID)
}

func (ctl *Controller) bumpState() {
	if ctl.stateRevSig != nil {
		ctl.stateRevSig.Update(func(n uint64) uint64 { return n + 1 })
	}
	if ctl.viewModeSig != nil {
		ctl.viewModeSig.Set(ctl.state.View)
	}
	if ctl.tabSig != nil {
		ctl.tabSig.Set(ctl.state.Tab)
	}
	if ctl.histRangeSig != nil {
		ctl.histRangeSig.Set(ctl.state.HistoryRange)
	}
}

func (ctl *Controller) syncHeroTargets(instant bool) {
	conv, hasConv := ctl.state.ActiveConversation()
	var lastTPS, lastTTFT float64
	if hasConv {
		if conv.TreeMetrics.LatestRequest != nil {
			lastTPS = conv.TreeMetrics.LatestRequest.DecodeTPS
			lastTTFT = conv.TreeMetrics.LatestRequest.TTFT.Seconds()
		} else {
			lastTPS = conv.TreeMetrics.WeightedDecodeTPS
			lastTTFT = conv.TreeMetrics.AvgTTFT.Seconds()
		}
	}
	var t1, t2 float64
	switch ctl.state.Tab {
	case TabPerf:
		t1 = lastTPS
		t2 = lastTTFT
	case TabAgents:
		t1 = conv.Root.Metrics.SessionCostUSD
		t2 = conv.SubagentsCostUSD
	default:
		t1 = conv.TreeMetrics.TurnCostUSD
		t2 = lastTPS
	}
	set := func(k string, v float64) {
		if instant {
			ctl.springs.Jump(k, v)
		} else {
			ctl.springs.Set(k, v)
		}
	}
	set("h1", t1)
	set("h2", t2)
	rootRatio := 1.0
	if hasConv && conv.TreeMetrics.SessionCostUSD > 0 {
		rootRatio = conv.Root.Metrics.SessionCostUSD / conv.TreeMetrics.SessionCostUSD
		if rootRatio < 0 {
			rootRatio = 0
		} else if rootRatio > 1 {
			rootRatio = 1
		}
	}
	set("split", rootRatio)
}

func (ctl *Controller) kickAnimLoop() {
	cx := ctl.viewCx
	if cx == nil || ctl.animRunning {
		return
	}
	if ctl.panel != nil && !ctl.panel.Visible() {
		ctl.state.DotLevelsA = ctl.state.DotTargetsA
		ctl.state.DotLevelsB = ctl.state.DotTargetsB
		ctl.syncHeroTargets(true)
		return
	}
	if cx.Env().ReduceMotion() {
		ctl.state.DotLevelsA = ctl.state.DotTargetsA
		ctl.state.DotLevelsB = ctl.state.DotTargetsB
		ctl.syncHeroTargets(true)
		if ctl.animTickSig != nil {
			ctl.animTickSig.Update(func(n uint64) uint64 { return n + 1 })
		}
		return
	}
	ctl.animRunning = true
	ctl.lastAnimStep = cx.Now()
	ctl.scheduleAnimStep()
}

func (ctl *Controller) scheduleAnimStep() {
	cx := ctl.viewCx
	if cx == nil {
		ctl.animRunning = false
		return
	}
	cx.Run(func() {
		ctl.stopAnimTimer = cx.AfterFunc(16*time.Millisecond, func() {
			if ctl.viewCx == nil {
				ctl.animRunning = false
				return
			}
			now := cx.Now()
			dt := float32(now.Sub(ctl.lastAnimStep).Seconds())
			if dt <= 0 || dt > 0.05 {
				dt = 1.0 / 60.0
			}
			ctl.lastAnimStep = now

			active := ctl.state.StepDotMatrix(dt)
			if ctl.springs.StepAll(float64(dt)) {
				active = true
			}
			if ctl.animTickSig != nil {
				ctl.animTickSig.Update(func(n uint64) uint64 { return n + 1 })
			}
			if active {
				ctl.scheduleAnimStep()
			} else {
				ctl.animRunning = false
			}
		})
	})
}

func (ctl *Controller) startBreathingLoop(cx *core.Scope) {
	ctl.breathRunning = true
	var tick func()
	tick = func() {
		if !ctl.breathRunning || ctl.viewCx == nil || (ctl.panel != nil && !ctl.panel.Visible()) {
			ctl.breathRunning = false
			return
		}
		p := float64(cx.Now().UnixMilli()%2200) / 2200.0
		ctl.breathPhaseSig.Set(p)
		cx.Run(func() {
			ctl.stopBreath = cx.AfterFunc(120*time.Millisecond, tick)
		})
	}
	cx.Run(func() {
		ctl.stopBreath = cx.AfterFunc(120*time.Millisecond, tick)
	})
}

func (ctl *Controller) stopBreathingLoop() {
	ctl.breathRunning = false
	if ctl.stopBreath != nil {
		ctl.stopBreath()
		ctl.stopBreath = nil
	}
}
