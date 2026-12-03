package main

import (
	"context"
	"flag"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"sync"
	"time"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/config"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/history"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/i18n"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/metrics"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/mock"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/source"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/desktop"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/tray"
	appupdater "github.com/nsgo-dev/agy-monitor/apps/monitor/internal/updater"
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	nsgodesktop "github.com/nsgo-dev/nsgo/desktop"
)

type launchConfig struct {
	useMock      bool
	mockInterval time.Duration
	dataDir      string
	cfgPath      string
	startHidden  bool
}

var cfg launchConfig

func tuneRuntimeMemory() {
	if os.Getenv("GOGC") == "" {
		debug.SetGCPercent(65)
	}
	if os.Getenv("GOMEMLIMIT") == "" {
		// 256 MiB prevents Go's soft memory limit from entering a GC thrash spiral
		// on 300–500 subagent mega-conversations while GOGC=65 keeps typical RSS low.
		debug.SetMemoryLimit(256 << 20)
	}
}

func cleanupLegacyQuotaCache() {
	cacheDir, err := os.UserCacheDir()
	if err != nil || cacheDir == "" {
		return
	}
	legacyDir := filepath.Join(cacheDir, "antigravity-monitor", "quota-reader")
	if _, err := os.Stat(legacyDir); err != nil {
		return
	}
	_ = os.RemoveAll(legacyDir)
	_ = os.Remove(filepath.Join(cacheDir, "antigravity-monitor"))
}

func main() {
	tuneRuntimeMemory()
	cleanupLegacyQuotaCache()

	useMock := flag.Bool("mock", false, "use simulated SnapshotProvider instead of reading local Antigravity records")
	mockInterval := flag.Duration("mock-interval", 2800*time.Millisecond, "mock stream interval when -mock is enabled")
	dataDir := flag.String("data-dir", "", "optional single data root override (defaults to auto-discovering ~/.gemini/antigravity and T3 Code ACP roots)")
	cfgPath := flag.String("config", "", "optional override path for settings.json")
	startHidden := flag.Bool("tray-only", false, "start resident in system tray without opening the desktop window")
	flag.Parse()

	cfg = launchConfig{
		useMock:      *useMock,
		mockInterval: *mockInterval,
		dataDir:      *dataDir,
		cfgPath:      *cfgPath,
		startHidden:  *startHidden,
	}

	var opts []nsgo.Option
	opts = append(opts, nsgo.WindowSize(1160, 700))
	if cfg.startHidden {
		opts = append(opts, nsgo.HideDock())
	}
	nsgo.Run(App, opts...)
}

// App opens the system tray, Pulse flyout panel, and native Liquid Glass desktop window.
func App(app *core.Scope) {
	store, err := config.NewStore(cfg.cfgPath)
	if err != nil {
		log.Fatalf("[monitor] load settings: %v", err)
	}
	settings := store.Get()

	var histSvc history.Aggregator
	var provider model.SnapshotProvider
	wakeHistoryCh := make(chan struct{}, 1)
	wakeHistory := func() {
		select {
		case wakeHistoryCh <- struct{}{}:
		default:
		}
	}

	var host *monitorHost
	onHistoryRefreshed := func() {
		app.Post(func() {
			if host == nil {
				return
			}
			if host.deskApp != nil {
				host.deskApp.InvalidateHistory()
			}
			if host.trayCtl != nil {
				host.trayCtl.InvalidateHistory()
			}
		})
	}

	if cfg.useMock {
		provider = mock.New(cfg.mockInterval)
	} else {
		var calc *metrics.Calculator
		provider, calc = buildProvider(cfg.dataDir, settings)
		cfgDir := filepath.Dir(store.Path())
		histCachePath := filepath.Join(cfgDir, "usage_cache.json")
		hist := history.NewAggregator(cfg.dataDir, histCachePath, calc)
		histSvc = hist

		ctx, cancel := context.WithCancel(context.Background())
		go refreshHistory(ctx, hist, wakeHistoryCh, onHistoryRefreshed)
		app.Cleanup(func() {
			cancel()
			_ = hist.Close()
		})
	}
	app.Cleanup(func() {
		_ = provider.Close()
	})

	host = runMonitorApp(app, monitorDeps{
		provider:    provider,
		history:     histSvc,
		store:       store,
		startHidden: cfg.startHidden || nsgodesktop.LaunchedAtLogin(app),
		wakeHistory: wakeHistory,
	})
	appupdater.CheckDaily(app)
}

type monitorDeps struct {
	provider    model.SnapshotProvider
	history     history.Aggregator
	store       *config.Store
	startHidden bool
	wakeHistory func()
}

type monitorHost struct {
	appCx       *core.Scope
	deskApp     *desktop.App
	trayCtl     *tray.Controller
	store       *config.Store
	mainWin     *nsgodesktop.Window
	startHidden bool
	mu          sync.Mutex
	settings    model.Settings
	quitting    bool
}

func runMonitorApp(app *core.Scope, deps monitorDeps) *monitorHost {
	nsgodesktop.SetShutdownMode(app, nsgodesktop.ShutdownOnExplicit)

	s := model.DefaultSettings()
	if deps.store != nil {
		s = deps.store.Get()
	}

	h := &monitorHost{
		appCx:       app,
		store:       deps.store,
		startHidden: deps.startHidden,
		settings:    s,
	}

	h.deskApp = desktop.New(deps.provider, desktop.Options{
		Settings:          &s,
		History:           deps.history,
		OnHistoryViewOpen: deps.wakeHistory,
		OnSettingsChange: func(next model.Settings) {
			next = config.Normalize(next)
			if h.store != nil {
				if err := h.store.Save(next); err != nil {
					log.Printf("[monitor] save settings failed: %v", err)
				}
			}
			h.mu.Lock()
			prevLaunch := h.settings.LaunchAtLogin
			h.settings = next
			h.mu.Unlock()

			if next.LaunchAtLogin != prevLaunch {
				nsgodesktop.SetLaunchAtLogin(app, next.LaunchAtLogin)
			}
			if h.trayCtl != nil {
				h.trayCtl.ApplySettings(next)
			}
			h.syncNativeMenus()
		},
	})

	h.trayCtl = tray.New(tray.Options{
		Provider: deps.provider,
		History:  deps.history,
		Store:    deps.store,
		Callbacks: tray.Callbacks{
			OnOpenDesktop: func() {
				h.showDesktop()
			},
			OnOpenHUD: func() {
				h.showDesktop()
				h.deskApp.EnterHUDMode()
			},
			OnOpenView: func(view tray.ViewMode) {
				switch view {
				case tray.ViewHistory:
					h.deskApp.SetActiveView(desktop.ViewHistory)
				default:
					h.deskApp.SetActiveView(desktop.ViewLive)
				}
				h.showDesktop()
			},
			OnFocusAgent: func(convID, agentID string) {
				h.deskApp.FocusConversationAgent(convID, agentID)
				h.showDesktop()
			},
			OnSettingsChange: func(next model.Settings) {
				h.mu.Lock()
				h.settings = next
				h.mu.Unlock()
				h.deskApp.ApplySettings(next)
				h.syncNativeMenus()
			},
			OnHistoryViewOpen: deps.wakeHistory,
			OnQuit: func() {
				h.quitApp()
			},
		},
	})

	nsgodesktop.OnQuitRequest(app, func(q *nsgodesktop.QuitRequest) {
		h.mu.Lock()
		h.quitting = true
		h.mu.Unlock()
	})

	nsgodesktop.OnReopen(app, func() {
		h.showDesktop()
	})

	app.Cleanup(func() {
		h.deskApp.Close()
	})

	h.trayCtl.Start(app)
	h.syncNativeMenus()

	if !deps.startHidden {
		h.showDesktop()
	}
	return h
}

func (h *monitorHost) quitApp() {
	h.mu.Lock()
	h.quitting = true
	h.mu.Unlock()
	h.appCx.Quit()
}

func (h *monitorHost) showDesktop() {
	if h.startHidden {
		nsgodesktop.SetDockVisible(h.appCx, true)
	}
	if h.mainWin == nil {
		h.openMainWindow()
	}
	if h.mainWin != nil {
		h.mainWin.Show()
		h.mainWin.Focus()
	}
	h.deskApp.SetWindowVisible(true)
}

func (h *monitorHost) applySettingsFromHost(mutate func(*model.Settings)) {
	h.mu.Lock()
	next := h.settings
	if mutate != nil {
		mutate(&next)
	}
	next = config.Normalize(next)
	h.settings = next
	h.mu.Unlock()

	if h.store != nil {
		if err := h.store.Save(next); err != nil {
			log.Printf("[monitor] save settings failed: %v", err)
		}
	}
	if h.deskApp != nil {
		h.deskApp.ApplySettings(next)
	}
	if h.trayCtl != nil {
		h.trayCtl.ApplySettings(next)
	}
	h.syncNativeMenus()
}

func (h *monitorHost) syncNativeMenus() {
	h.mu.Lock()
	s := h.settings
	h.mu.Unlock()

	tr := i18n.GetPtr(s.Language)
	en := i18n.Normalize(s.Language) == i18n.LangEN

	viewMenuLabel := "视图"
	winMenuLabel := "窗口"
	liveMenuLabel := "实时监控"
	toggleThemeLabel := "切换浅色/深色玻璃"
	if en {
		viewMenuLabel = "View"
		winMenuLabel = "Window"
		liveMenuLabel = "Live Monitor"
		toggleThemeLabel = "Toggle Light / Dark Glass"
	}

	// Run under the long-lived app root owner so closing a transient settings
	// popover never disposes the application menu or Dock menu cleanups.
	h.appCx.Run(func() {
		nsgodesktop.SetApplicationMenu(h.appCx, []nsgodesktop.MenuItem{
			{
				Label: "Antigravity Monitor",
				Items: []nsgodesktop.MenuItem{
					{Role: nsgodesktop.MenuAbout},
					{
						Label: tr.CheckUpdates + "…",
						OnSelect: func() {
							appupdater.CheckNow(h.appCx)
						},
					},
					{Separator: true},
					{
						Label:    tr.Settings + "…",
						Shortcut: "mod+,",
						OnSelect: func() {
							h.showDesktop()
							h.deskApp.OpenSettings()
						},
					},
					{Separator: true},
					{Role: nsgodesktop.MenuHide},
					{Role: nsgodesktop.MenuHideOthers},
					{Role: nsgodesktop.MenuShowAll},
					{Separator: true},
					{
						Label:    tr.MenuQuit,
						Role:     nsgodesktop.MenuQuit,
						Shortcut: "mod+q",
						OnSelect: func() {
							h.quitApp()
						},
					},
				},
			},
			{
				Label: viewMenuLabel,
				Items: []nsgodesktop.MenuItem{
					{
						Label:    liveMenuLabel,
						Shortcut: "mod+1",
						OnSelect: func() {
							h.deskApp.SetActiveView(desktop.ViewLive)
							h.showDesktop()
						},
					},
					{
						Label:    tr.HistoryTitle,
						Shortcut: "mod+2",
						OnSelect: func() {
							h.deskApp.SetActiveView(desktop.ViewHistory)
							h.showDesktop()
						},
					},
					{Separator: true},
					{
						Label:    toggleThemeLabel,
						Shortcut: "mod+shift+t",
						OnSelect: func() {
							h.applySettingsFromHost(func(s *model.Settings) {
								if s.ThemeMode == theme.ModeDark {
									s.ThemeMode = theme.ModeLight
								} else {
									s.ThemeMode = theme.ModeDark
								}
							})
						},
					},
				},
			},
			{
				Label: winMenuLabel,
				Role:  nsgodesktop.MenuWindowMenu,
				Items: []nsgodesktop.MenuItem{
					{
						Label: tr.MenuOpenDesktop,
						OnSelect: func() {
							h.showDesktop()
						},
					},
					{
						Label:   tr.AlwaysOnTop,
						Checked: s.AlwaysOnTop,
						OnSelect: func() {
							h.applySettingsFromHost(func(s *model.Settings) {
								s.AlwaysOnTop = !s.AlwaysOnTop
							})
						},
					},
					{Separator: true},
					{Role: nsgodesktop.MenuMinimize},
					{Role: nsgodesktop.MenuZoom},
					{Role: nsgodesktop.MenuClose},
					{Separator: true},
					{Role: nsgodesktop.MenuBringAllToFront},
				},
			},
		})

		nsgodesktop.SetDockMenu(h.appCx, []nsgodesktop.MenuItem{
			{
				Label: tr.MenuOpenDesktop,
				OnSelect: func() {
					h.showDesktop()
				},
			},
			{
				Label: tr.HistoryTitle,
				OnSelect: func() {
					h.deskApp.SetActiveView(desktop.ViewHistory)
					h.showDesktop()
				},
			},
			{Separator: true},
			{
				Label:   tr.MenuAutoFollow,
				Checked: s.AutoFollowActive,
				OnSelect: func() {
					h.applySettingsFromHost(func(s *model.Settings) {
						s.AutoFollowActive = !s.AutoFollowActive
					})
				},
			},
		})
	})
}

func (h *monitorHost) openMainWindow() {
	h.appCx.Run(func() {
		win := nsgodesktop.OpenWindow(h.appCx, nsgodesktop.WindowOptions{
			Title:  "Antigravity Monitor",
			Key:    "main",
			Width:  1160,
			Height: 700,
			Constraints: nsgodesktop.WindowConstraints{
				MinWidth:  840,
				MinHeight: 560,
			},
			TitleBar:       nsgodesktop.TitleBarHidden,
			TitleBarHeight: 46,
			Material:       nsgodesktop.WindowMaterialUnderWindow,
		}, h.deskApp.View)
		if win == nil {
			return
		}
		h.mainWin = win
		nsgodesktop.SetMainWindow(h.appCx, win)

		win.OnClosing(h.appCx, func(c *nsgodesktop.WindowClosing) {
			h.mu.Lock()
			keepInTray := !h.quitting && h.settings.KeepInTrayOnClose
			h.mu.Unlock()

			if keepInTray {
				c.Cancel()
				win.Hide()
				h.deskApp.SetWindowVisible(false)
				time.AfterFunc(250*time.Millisecond, func() {
					debug.FreeOSMemory()
				})
				return
			}
			h.mainWin = nil
			h.deskApp.SetWindowVisible(false)
			h.appCx.Quit()
		})
	})
}

func buildProvider(dataDir string, settings model.Settings) (*source.Provider, *metrics.Calculator) {
	calc, err := metrics.NewCalculator(settings.PricingOverridePath)
	if err != nil {
		log.Printf("[monitor] failed to initialize local Antigravity engine (%v); retrying without pricing override", err)
		calc, err = metrics.NewDefaultCalculator()
	}
	if err != nil {
		log.Fatalf("[monitor] initialize local Antigravity data engine: %v", err)
	}
	provider, err := source.NewProvider(source.Options{
		RootDir:    dataDir,
		Calculator: calc,
		AsyncInit:  true,
	})
	if err != nil {
		log.Fatalf("[monitor] initialize local Antigravity data engine: %v", err)
	}
	return provider, calc
}

func refreshHistory(ctx context.Context, hist history.Aggregator, wakeCh <-chan struct{}, onRefreshed func()) {
	initDelay := time.NewTimer(3500 * time.Millisecond)
	select {
	case <-ctx.Done():
		initDelay.Stop()
		return
	case <-initDelay.C:
	case <-wakeCh:
		if !initDelay.Stop() {
			select {
			case <-initDelay.C:
			default:
			}
		}
	}

	run := func(timeout time.Duration) {
		refresh, cancel := context.WithTimeout(ctx, timeout)
		_ = hist.Refresh(refresh)
		cancel()
		if onRefreshed != nil && ctx.Err() == nil {
			onRefreshed()
		}
	}

	run(90 * time.Second)
	lastRun := time.Now()

	ticker := time.NewTicker(2 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-wakeCh:
			if time.Since(lastRun) < 15*time.Second {
				continue
			}
			run(45 * time.Second)
			lastRun = time.Now()
		case <-ticker.C:
			run(45 * time.Second)
			lastRun = time.Now()
		}
	}
}
