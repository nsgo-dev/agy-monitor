package desktop

import (
	"math"
	"sort"
	"sync"
	"time"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/history"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/i18n"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/anim"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
	nsgodesktop "github.com/nsgo-dev/nsgo/desktop"
)

// MetricKind identifies which KPI metric drives the morphing telemetry curve.
type MetricKind string

const (
	MetricTPS   MetricKind = "tps"
	MetricTTFT  MetricKind = "ttft"
	MetricCache MetricKind = "cache"
	MetricCost  MetricKind = "cost"
)

// ReqViewMode toggles the bottom card between the morphing curve and the per-request list.
type ReqViewMode int

const (
	ReqViewCurve    ReqViewMode = 0
	ReqViewList     ReqViewMode = 1
	ReqViewSwimlane ReqViewMode = 2
)

// ActiveView identifies which right-hand canvas is currently displayed.
type ActiveView string

const (
	ViewLive    ActiveView = "live"
	ViewAgents  ActiveView = "agents"
	ViewCost    ActiveView = "cost"
	ViewHistory ActiveView = "history"
)

const (
	scopeAll       = "all"
	chartWindowLen = 18
	desktopPinSlot = "desktop"
)

// Options configures the desktop UI view.
type Options struct {
	// ThemeMode selects "system", "light", or "dark" (default "system").
	ThemeMode string
	// Settings provides initial user settings; zero values fall back to model.DefaultSettings().
	Settings *model.Settings
	// History provides read-only historical usage aggregation for the Usage History view.
	History history.Aggregator
	// Now optionally overrides the wall-clock timestamp used for history windows.
	Now func() time.Time
	// ShowDevToolbar shows subtle top-right dev harness controls (theme, live toggle, burst).
	ShowDevToolbar bool
	// LiveRunning indicates initial live stream state for the dev harness.
	LiveRunning bool
	// OnTriggerBurst is called when the user triggers a simulated burst.
	OnTriggerBurst func()
	// OnToggleLive toggles the mock stream and returns the new running state.
	OnToggleLive func() bool
	// OnSettingsChange notifies host config persistence / window flags when settings change.
	OnSettingsChange func(model.Settings)
	// OnHistoryViewOpen is invoked when the user enters the Usage History view.
	OnHistoryViewOpen func()
}

// App owns the desktop UI state, snapshot subscription, and 60fps animation engines.
// It is mounted in a core.Scope via View(cx *core.Scope) core.Node.
type App struct {
	provider   model.SnapshotProvider
	historySvc history.Aggregator
	opts       Options

	mu           sync.RWMutex
	winHidden    bool
	desktopPinID string
	stopSub      func()
	closeOnce    sync.Once

	// Bound NSGo scope for posting updates from background goroutines & external callers.
	scopeCx *core.Scope

	// Reactive signals owned by the mounted scope.
	snapSig             *core.Signal[model.AppSnapshot]
	snapRevSig          *core.Signal[uint64]
	settingsSig         *core.Signal[model.Settings]
	activeViewSig       *core.Signal[ActiveView]
	convIDSig           *core.Signal[string]
	scopeSig            *core.Signal[string]
	metricSig           *core.Signal[MetricKind]
	reqViewSig          *core.Signal[ReqViewMode]
	pinnedReqSeqSig     *core.Signal[int]
	expandedReqSeqSig   *core.Signal[int]
	hoverChartIdxSig    *core.Signal[int]
	hoverCtxSegIdxSig   *core.Signal[int]
	sessionPopoverSig   *core.Signal[bool]
	settingsPopoverSig  *core.Signal[bool]
	agentQuerySig       *core.Signal[string]
	agentFilterSig      *core.Signal[string]
	agentSortSig        *core.Signal[string]
	cmdPaletteOpenSig   *core.Signal[bool]
	cmdQuerySig         *core.Signal[string]
	cmdSelIdxSig        *core.Signal[int]
	toastMsgSig         *core.Signal[string]
	curveDepthSig       *core.Signal[int]
	reqSortSig          *core.Signal[string]
	histModelSortSig    *core.Signal[string]
	// 3.0 interactive engine signals.
	sidebarWidthSig         *core.Signal[core.Points]
	sidebarDraggingSig      *core.Signal[bool]
	activeGroupCollapsedSig *core.Signal[bool]
	warnGroupCollapsedSig   *core.Signal[bool]
	allGroupCollapsedSig    *core.Signal[bool]
	sidebarPageLimitSig   *core.Signal[int]
	reqListLimitSig       *core.Signal[int]
	inspectorOpenSig      *core.Signal[bool]
	inspectorReqSeqSig    *core.Signal[int]
	curveOverlaySig       *core.Signal[bool]
	zoomStartSeqSig       *core.Signal[int]
	zoomEndSeqSig         *core.Signal[int]
	brushDraggingSig      *core.Signal[bool]
	brushStartXSig        *core.Signal[float32]
	brushEndXSig          *core.Signal[float32]
	swimlaneHoverSeqSig   *core.Signal[int]
	swimlaneHoverPosSig   *core.Signal[core.Point]
	hudModeSig            *core.Signal[bool]
	alertConvIDSig        *core.Signal[string]
	alertAgentIDSig       *core.Signal[string]
	alertAgentNameSig     *core.Signal[string]
	alertRatioSig         *core.Signal[float64]
	// 4.0 Mission Control signals.
	modelFilterSig    *core.Signal[string]
	agentsModeSig     *core.Signal[string]
	expandedSquadSig  *core.Signal[string]
	costNotableTabSig *core.Signal[string]
	feedFilterSig     *core.Signal[string]

	// O(1) memoized analytics cache (engine goroutine only).
	analyticsRev    uint64
	analyticsConvID string
	analyticsScope  string
	analyticsWarnT  float64
	analyticsLang   string
	analyticsCached SessionAnalytics

	liveRunningSig      *core.Signal[bool]
	histRangeSig        *core.Signal[history.Range]
	histMetricSig       *core.Signal[string]
	histHoverIdxSig     *core.Signal[int]
	histRevSig          *core.Signal[uint64]
	winSizeSig          *core.Signal[core.Size]
	winVisibleSig       *core.Signal[bool]
	animTickSig         *core.Signal[uint64]
	ambientPhaseSig     *core.Signal[float64]

	toastSeq          uint64
	stopToastFn       func() bool
	sidebarDragStartX core.Points
	sidebarDragStartW core.Points
	savedFullFrame    nsgodesktop.WindowFrame
	hasSavedFrame     bool
	preHUDAlwaysOnTop bool
	notifiedWarns     map[string]bool

	// Initial state stored before Mount/View runs.
	initSnap     model.AppSnapshot
	initSettings model.Settings
	initConvID   string
	initView     ActiveView
	initScope    string
	initMetric       MetricKind
	initReqView      ReqViewMode
	initOpenSettings bool

	// History short-lived cache (engine goroutine only).
	histCached    history.QueryResult
	histCachedAt  time.Time
	histCachedRng history.Range
	histHasCache  bool

	// 60fps spring & morphing engines (engine goroutine only).
	springs       *anim.SpringBank
	morpher       *anim.CurveMorpher
	heroPulse     anim.Pulse
	badgePulse    anim.Pulse
	lastAnimStep  time.Time
	animRunning   bool
	ambientActive bool
	stopAnimTimer func() bool
	stopAmbTimer  func() bool
	lastSeenSeq   map[string]int
	chartXs       [chartWindowLen]float32
	chartYs       [chartWindowLen]float32
}

// New constructs a desktop UI App bound to a model.SnapshotProvider.
func New(provider model.SnapshotProvider, opts Options) *App {
	settings := model.DefaultSettings()
	if opts.Settings != nil {
		settings = *opts.Settings
	}
	if opts.ThemeMode != "" {
		settings.ThemeMode = opts.ThemeMode
	}
	if settings.ContextWarnThreshold < 0 {
		settings.ContextWarnThreshold = 0.80
	}

	a := &App{
		provider:     provider,
		historySvc:   opts.History,
		opts:         opts,
		initSettings: settings,
		initView:     ViewLive,
		initScope:    scopeAll,
		initMetric:   MetricTPS,
		initReqView:  ReqViewCurve,
		springs:      anim.NewSpringBank(anim.DefaultSpringConfig()),
		morpher:      anim.NewCurveMorpher(chartWindowLen),
		lastSeenSeq:  make(map[string]int, 4),
	}

	if provider != nil {
		initial := provider.Snapshot()
		a.initSnap = initial
		a.initConvID = initial.ActiveConversationID
		if a.initConvID == "" && len(initial.Conversations) > 0 {
			a.initConvID = initial.Conversations[0].ID
		}
		for _, c := range initial.Conversations {
			if len(c.Requests) > 0 {
				a.lastSeenSeq[c.ID] = c.Requests[len(c.Requests)-1].Seq
			}
		}
	}

	return a
}

// Close unsubscribes from the SnapshotProvider and releases conversation pins.
func (a *App) Close() {
	a.closeOnce.Do(func() {
		a.pinConversation("")
		a.mu.Lock()
		stop := a.stopSub
		a.stopSub = nil
		a.mu.Unlock()
		if stop != nil {
			stop()
		}
	})
}

// SetWindowVisible reports whether the desktop window is currently open and visible,
// releasing the desktop conversation pin while resident in the system tray.
func (a *App) SetWindowVisible(visible bool) {
	a.mu.Lock()
	prevHidden := a.winHidden
	a.winHidden = !visible
	pinID := a.desktopPinID
	cx := a.scopeCx
	a.mu.Unlock()

	if cx != nil {
		cx.Post(func() {
			if a.winVisibleSig != nil {
				a.winVisibleSig.Set(visible)
			}
			if !visible {
				a.stopAmbientLoop()
				if a.stopAnimTimer != nil {
					a.stopAnimTimer()
					a.stopAnimTimer = nil
				}
				a.animRunning = false
			} else {
				a.syncTargetsAndKick(false)
			}
		})
	}

	if prevHidden != !visible && pinID != "" {
		if !visible {
			a.emitPinConversation("")
		} else {
			a.emitPinConversation(pinID)
		}
	}
}

// SyncSnapshot pulls the latest snapshot synchronously (safe on engine goroutine or before mount).
func (a *App) SyncSnapshot() {
	if a.provider == nil {
		return
	}
	snap := a.provider.Snapshot()
	if a.scopeCx == nil || a.snapSig == nil {
		a.initSnap = snap
		return
	}
	a.applyIncomingSnapshot(snap)
}

func (a *App) runOnGraph(fn func()) {
	a.mu.RLock()
	cx := a.scopeCx
	a.mu.RUnlock()
	if cx == nil {
		fn()
		return
	}
	cx.Post(fn)
}

// ActiveView returns the currently displayed main canvas view.
func (a *App) ActiveView() ActiveView {
	if a.activeViewSig != nil {
		v := a.activeViewSig.Get()
		if v != "" {
			return v
		}
		return ViewLive
	}
	if a.initView == "" {
		return ViewLive
	}
	return a.initView
}

// SetActiveView switches the right-hand main canvas across Live, Agents, Cost, and History views.
func (a *App) SetActiveView(v ActiveView) {
	switch v {
	case ViewLive, ViewAgents, ViewCost, ViewHistory:
	default:
		v = ViewLive
	}
	if a.activeViewSig == nil {
		a.initView = v
		return
	}
	a.activeViewSig.Set(v)
	a.sessionPopoverSig.Set(false)
	a.settingsPopoverSig.Set(false)
	a.histHoverIdxSig.Set(-1)
	if v == ViewHistory {
		a.histHasCache = false
		a.histRevSig.Update(func(n uint64) uint64 { return n + 1 })
		if a.opts.OnHistoryViewOpen != nil {
			a.opts.OnHistoryViewOpen()
		}
	}
}

// currentAnalytics returns cached v4.0 SessionAnalytics for the current conversation & scope.
func (a *App) currentAnalytics() (model.ConversationSnapshot, scopeView, SessionAnalytics, bool) {
	conv, vm, ok := a.currentScopeView()
	if !ok {
		return model.ConversationSnapshot{}, scopeView{}, SessionAnalytics{}, false
	}
	rev := a.snapRevSig.Get()
	sc := a.scopeSig.Get()
	st := a.settingsSig.Get()
	if a.analyticsRev == rev &&
		a.analyticsConvID == conv.ID &&
		a.analyticsScope == sc &&
		a.analyticsWarnT == st.ContextWarnThreshold &&
		a.analyticsLang == st.Language {
		return conv, vm, a.analyticsCached, true
	}
	an := ComputeSessionAnalytics(conv, vm, st.ContextWarnThreshold, a.tr())
	a.analyticsRev = rev
	a.analyticsConvID = conv.ID
	a.analyticsScope = sc
	a.analyticsWarnT = st.ContextWarnThreshold
	a.analyticsLang = st.Language
	a.analyticsCached = an
	return conv, vm, an, true
}

// FilterByModel sets the telemetry chart model filter and switches to Live Overview.
func (a *App) FilterByModel(modelName string) {
	if a.modelFilterSig != nil {
		a.modelFilterSig.Set(modelName)
	}
	a.resetChartZoom()
	a.hoverChartIdxSig.Set(-1)
	a.pinnedReqSeqSig.Set(0)
	a.morpher.ClearCrosshair()
	a.SetActiveView(ViewLive)
	a.syncTargetsAndKick(false)
}

// ToggleSubView toggles a sub-view (History); clicking the active one returns to Live Monitor.
func (a *App) ToggleSubView(v ActiveView) {
	if a.ActiveView() == v {
		a.SetActiveView(ViewLive)
		return
	}
	a.SetActiveView(v)
}

// InvalidateHistory clears the short-lived History query cache and notifies the
// reactive History view to re-query fresh data (must be called on the engine goroutine).
func (a *App) InvalidateHistory() {
	a.histHasCache = false
	if a.histRevSig != nil {
		a.histRevSig.Update(func(n uint64) uint64 { return n + 1 })
	}
}

// OpenSettings opens the settings popover inside the desktop sidebar.
func (a *App) OpenSettings() {
	if a.settingsPopoverSig == nil {
		a.initOpenSettings = true
		return
	}
	a.sessionPopoverSig.Set(false)
	a.settingsPopoverSig.Set(true)
}

// FocusConversation selects a conversation; manual=true pins it (disables auto-follow).
func (a *App) FocusConversation(convID string, manual bool) {
	if convID == "" {
		return
	}
	if a.convIDSig == nil {
		a.initConvID = convID
		a.initView = ViewLive
		a.initScope = scopeAll
		return
	}
	a.activeViewSig.Set(ViewLive)
	a.convIDSig.Set(convID)
	a.pinConversation(convID)
	s := a.settingsSig.Get()
	if manual && s.AutoFollowActive {
		s.AutoFollowActive = false
		a.settingsSig.Set(s)
		a.emitSettings(s)
	}
	a.scopeSig.Set(scopeAll)
	if a.modelFilterSig != nil {
		a.modelFilterSig.Set("")
	}
	if a.expandedSquadSig != nil {
		a.expandedSquadSig.Set("")
	}
	a.pinnedReqSeqSig.Set(0)
	a.expandedReqSeqSig.Set(0)
	a.hoverChartIdxSig.Set(-1)
	a.resetChartZoom()
	if a.sidebarPageLimitSig != nil {
		a.sidebarPageLimitSig.Set(24)
	}
	if a.reqListLimitSig != nil {
		a.reqListLimitSig.Set(30)
	}
	a.sessionPopoverSig.Set(false)
	a.morpher.ClearCrosshair()
	a.syncTargetsAndKick(false)
}

func (a *App) pinConversation(convID string) {
	a.mu.Lock()
	a.desktopPinID = convID
	hidden := a.winHidden
	a.mu.Unlock()

	if hidden && convID != "" {
		return
	}
	a.emitPinConversation(convID)
}

func (a *App) emitPinConversation(convID string) {
	if a.provider == nil {
		return
	}
	if h, ok := a.provider.(model.ConversationHydrator); ok {
		h.PinConversation(desktopPinSlot, convID)
	}
}

// FocusAgent switches the active scope to a specific agent node ("all", "root", or subagent ID).
func (a *App) FocusAgent(agentID string) {
	if agentID == "" {
		agentID = scopeAll
	}
	if a.scopeSig == nil {
		a.initScope = agentID
		a.initView = ViewLive
		return
	}
	a.activeViewSig.Set(ViewLive)
	if a.scopeSig.Get() == agentID {
		return
	}
	a.scopeSig.Set(agentID)
	a.pinnedReqSeqSig.Set(0)
	a.expandedReqSeqSig.Set(0)
	a.hoverChartIdxSig.Set(-1)
	a.resetChartZoom()
	if a.reqListLimitSig != nil {
		a.reqListLimitSig.Set(30)
	}
	a.morpher.ClearCrosshair()
	a.syncTargetsAndKick(false)
}

// FocusConversationAgent atomically selects a conversation (pinning it when specified)
// and focuses a specific agent node ("all", "root", or subagent ID).
func (a *App) FocusConversationAgent(convID, agentID string) {
	if a.convIDSig == nil {
		if convID != "" {
			a.initConvID = convID
		}
		if agentID == "" {
			agentID = scopeAll
		}
		a.initScope = agentID
		a.initView = ViewLive
		return
	}
	a.activeViewSig.Set(ViewLive)
	if convID != "" && convID != a.convIDSig.Get() {
		a.convIDSig.Set(convID)
		a.sessionPopoverSig.Set(false)
		s := a.settingsSig.Get()
		if s.AutoFollowActive {
			s.AutoFollowActive = false
			a.settingsSig.Set(s)
			a.emitSettings(s)
		}
	}
	if convID != "" {
		a.pinConversation(convID)
	}
	if agentID == "" {
		agentID = scopeAll
	}
	a.scopeSig.Set(agentID)
	a.pinnedReqSeqSig.Set(0)
	a.expandedReqSeqSig.Set(0)
	a.hoverChartIdxSig.Set(-1)
	a.resetChartZoom()
	if a.reqListLimitSig != nil {
		a.reqListLimitSig.Set(30)
	}
	a.morpher.ClearCrosshair()
	a.syncTargetsAndKick(false)
}

// SetThemeMode updates the theme mode ("system" | "light" | "dark").
func (a *App) SetThemeMode(mode string) {
	if a.settingsSig == nil {
		a.initSettings.ThemeMode = mode
		return
	}
	s := a.settingsSig.Get()
	if s.ThemeMode == mode {
		return
	}
	s.ThemeMode = mode
	a.settingsSig.Set(s)
	a.applyWindowAppearance(s.ThemeMode)
	a.emitSettings(s)
}

// SetLanguage updates the UI language ("zh" | "en").
func (a *App) SetLanguage(lang string) {
	lang = i18n.Normalize(lang)
	if a.settingsSig == nil {
		a.initSettings.Language = lang
		return
	}
	s := a.settingsSig.Get()
	if i18n.Normalize(s.Language) == lang {
		return
	}
	s.Language = lang
	a.settingsSig.Set(s)
	a.emitSettings(s)
}

// SelectMetric switches the active KPI metric driving the morphing chart.
func (a *App) SelectMetric(m MetricKind) {
	if a.metricSig == nil {
		a.initMetric = m
		return
	}
	a.metricSig.Set(m)
	a.syncTargetsAndKick(false)
}

// SetReqView toggles between Curve and Per-Request List view.
func (a *App) SetReqView(v ReqViewMode) {
	if a.reqViewSig == nil {
		a.initReqView = v
		return
	}
	a.reqViewSig.Set(v)
}

// ApplySettings synchronizes external settings updates (e.g. from the Tray Flyout)
// into the desktop view without re-emitting OnSettingsChange.
func (a *App) ApplySettings(s model.Settings) {
	if s.ContextWarnThreshold < 0 {
		s.ContextWarnThreshold = 0.80
	}
	if a.settingsSig == nil {
		a.initSettings = s
		return
	}
	a.settingsSig.Set(s)
	if s.AutoFollowActive {
		a.pinConversation("")
	}
	a.applyWindowLevel(s.AlwaysOnTop)
	a.applyWindowAppearance(s.ThemeMode)
}

// Settings returns a copy of the current desktop settings.
func (a *App) Settings() model.Settings {
	if a.settingsSig != nil {
		return a.settingsSig.Get()
	}
	return a.initSettings
}

func (a *App) emitSettings(s model.Settings) {
	if a.opts.OnSettingsChange != nil {
		a.opts.OnSettingsChange(s)
	}
}

func (a *App) applyWindowLevel(alwaysOnTop bool) {
	if a.scopeCx == nil {
		return
	}
	if alwaysOnTop {
		nsgodesktop.SetWindowLevel(a.scopeCx, nsgodesktop.WindowLevelFloating)
	} else {
		nsgodesktop.SetWindowLevel(a.scopeCx, nsgodesktop.WindowLevelNormal)
	}
}

func (a *App) applyWindowAppearance(mode string) {
	if a.scopeCx == nil {
		return
	}
	switch mode {
	case theme.ModeLight:
		a.scopeCx.SetAppearance(core.AppearanceLight)
	case theme.ModeDark:
		a.scopeCx.SetAppearance(core.AppearanceDark)
	default:
		a.scopeCx.SetAppearance(core.AppearanceSystem)
	}
}

func (a *App) updateSettingsField(mut func(*model.Settings)) {
	s := a.settingsSig.Get()
	mut(&s)
	a.settingsSig.Set(s)
	a.applyWindowLevel(s.AlwaysOnTop)
	a.applyWindowAppearance(s.ThemeMode)
	a.emitSettings(s)
}

func (a *App) showToast(msg string) {
	if a.toastMsgSig == nil || msg == "" {
		return
	}
	a.toastSeq++
	seq := a.toastSeq
	if a.stopToastFn != nil {
		a.stopToastFn()
		a.stopToastFn = nil
	}
	a.toastMsgSig.Set(msg)
	if a.scopeCx != nil {
		cx := a.scopeCx
		cx.Run(func() {
			a.stopToastFn = cx.AfterFunc(2200*time.Millisecond, func() {
				if a.toastSeq == seq && a.toastMsgSig != nil {
					a.toastMsgSig.Set("")
				}
			})
		})
	}
}

func (a *App) tr() *i18n.Strings {
	return i18n.GetPtr(a.settingsSig.Get().Language)
}

func (a *App) palette(cx *core.Scope) theme.Palette {
	return theme.ResolvePalette(cx.Dark(), a.settingsSig.Get().ThemeMode)
}

func (a *App) now(cx *core.Scope) time.Time {
	if a.opts.Now != nil {
		return a.opts.Now()
	}
	return cx.WallTime()
}

func (a *App) layoutMetrics(cx *core.Scope) layoutMetrics {
	sz := a.winSizeSig.Get()
	bar := nsgodesktop.TitleBar(cx)
	lm := computeLayout(sz.Width, sz.Height, bar)
	if a.sidebarWidthSig != nil {
		w := a.sidebarWidthSig.Get()
		if w >= 210 && w <= 380 {
			lm.sidebarW = w
		}
	}
	return lm
}

// View mounts the full Apple Liquid Glass desktop UI inside cx.
func (a *App) View(cx *core.Scope) core.Node {
	a.mu.Lock()
	a.scopeCx = cx
	a.mu.Unlock()

	a.snapSig = core.NewSignalFunc(cx, a.initSnap, func(x, y model.AppSnapshot) bool { return false })
	a.snapRevSig = core.NewSignal(cx, uint64(1))
	a.settingsSig = core.NewSignal(cx, a.initSettings)
	a.activeViewSig = core.NewSignal(cx, a.initView)
	a.convIDSig = core.NewSignal(cx, a.initConvID)
	a.scopeSig = core.NewSignal(cx, a.initScope)
	a.metricSig = core.NewSignal(cx, a.initMetric)
	a.reqViewSig = core.NewSignal(cx, a.initReqView)
	a.pinnedReqSeqSig = core.NewSignal(cx, 0)
	a.expandedReqSeqSig = core.NewSignal(cx, 0)
	a.hoverChartIdxSig = core.NewSignal(cx, -1)
	a.hoverCtxSegIdxSig = core.NewSignal(cx, -1)
	a.sessionPopoverSig = core.NewSignal(cx, false)
	a.settingsPopoverSig = core.NewSignal(cx, a.initOpenSettings)
	a.initOpenSettings = false
	a.agentQuerySig = core.NewSignal(cx, "")
	a.agentFilterSig = core.NewSignal(cx, "all")
	a.agentSortSig = core.NewSignal(cx, "default")
	a.cmdPaletteOpenSig = core.NewSignal(cx, false)
	a.cmdQuerySig = core.NewSignal(cx, "")
	a.cmdSelIdxSig = core.NewSignal(cx, 0)
	a.toastMsgSig = core.NewSignal(cx, "")
	a.curveDepthSig = core.NewSignal(cx, chartWindowLen)
	a.reqSortSig = core.NewSignal(cx, "latest")
	a.histModelSortSig = core.NewSignal(cx, "cost")
	initSideW := sidebarWidth
	if a.initSettings.SidebarWidth >= 216 && a.initSettings.SidebarWidth <= 360 {
		initSideW = core.Points(a.initSettings.SidebarWidth)
	}
	a.sidebarWidthSig = core.NewSignal(cx, initSideW)
	a.sidebarDraggingSig = core.NewSignal(cx, false)
	a.activeGroupCollapsedSig = core.NewSignal(cx, false)
	a.warnGroupCollapsedSig = core.NewSignal(cx, false)
	a.allGroupCollapsedSig = core.NewSignal(cx, false)
	a.sidebarPageLimitSig = core.NewSignal(cx, 24)
	a.reqListLimitSig = core.NewSignal(cx, 30)
	a.inspectorOpenSig = core.NewSignal(cx, false)
	a.inspectorReqSeqSig = core.NewSignal(cx, 0)
	a.curveOverlaySig = core.NewSignal(cx, false)
	a.zoomStartSeqSig = core.NewSignal(cx, 0)
	a.zoomEndSeqSig = core.NewSignal(cx, 0)
	a.brushDraggingSig = core.NewSignal(cx, false)
	a.brushStartXSig = core.NewSignal(cx, float32(0))
	a.brushEndXSig = core.NewSignal(cx, float32(0))
	a.swimlaneHoverSeqSig = core.NewSignal(cx, 0)
	a.swimlaneHoverPosSig = core.NewSignal(cx, core.Point{})
	a.hudModeSig = core.NewSignal(cx, false)
	a.alertConvIDSig = core.NewSignal(cx, "")
	a.alertAgentIDSig = core.NewSignal(cx, "")
	a.alertAgentNameSig = core.NewSignal(cx, "")
	a.alertRatioSig = core.NewSignal(cx, 0.0)
	a.notifiedWarns = make(map[string]bool)
	a.modelFilterSig = core.NewSignal(cx, "")
	a.agentsModeSig = core.NewSignal(cx, "squads")
	a.expandedSquadSig = core.NewSignal(cx, "")
	a.costNotableTabSig = core.NewSignal(cx, "cost")
	a.feedFilterSig = core.NewSignal(cx, "all")

	a.liveRunningSig = core.NewSignal(cx, a.opts.LiveRunning)
	a.histRangeSig = core.NewSignal(cx, history.Range7D)
	a.histMetricSig = core.NewSignal(cx, "tokens")
	a.histHoverIdxSig = core.NewSignal(cx, -1)
	a.histRevSig = core.NewSignal(cx, uint64(0))
	a.winSizeSig = core.NewSignal(cx, core.Size{Width: 960, Height: 640})
	a.mu.RLock()
	initVis := !a.winHidden
	a.mu.RUnlock()
	a.winVisibleSig = core.NewSignal(cx, initVis)
	a.animTickSig = core.NewSignal(cx, uint64(0))
	a.ambientPhaseSig = core.NewSignal(cx, 0.0)

	// Apply initial window level & appearance.
	a.applyWindowLevel(a.initSettings.AlwaysOnTop)
	a.applyWindowAppearance(a.initSettings.ThemeMode)

	// Initialize springs & curve targets settled at the initial snapshot.
	a.syncTargetsAndKick(true)

	// Subscribe to SnapshotProvider on a background goroutine, posting to the engine goroutine.
	if a.provider != nil {
		ch, cancel := a.provider.Subscribe()
		a.mu.Lock()
		a.stopSub = cancel
		a.mu.Unlock()
		done := make(chan struct{})
		cx.Cleanup(func() {
			close(done)
			a.stopAmbientLoop()
			if a.stopAnimTimer != nil {
				a.stopAnimTimer()
				a.stopAnimTimer = nil
			}
			a.animRunning = false
			a.mu.Lock()
			if a.stopSub != nil {
				a.stopSub()
				a.stopSub = nil
			}
			a.scopeCx = nil
			a.mu.Unlock()
		})
		go func() {
			for {
				select {
				case <-done:
					return
				case snap, ok := <-ch:
					if !ok {
						return
					}
					snapCopy := snap
					cx.Post(func() {
						a.applyIncomingSnapshot(snapCopy)
					})
				}
			}
		}()
	} else {
		cx.Cleanup(func() {
			a.mu.Lock()
			a.scopeCx = nil
			a.mu.Unlock()
		})
	}

	// Start/stop the low-overhead ambient phase loop ONLY when the window is visible,
	// a conversation is running, and reduced motion is off (0% CPU/GPU when hidden or idle!).
	cx.Effect(func() {
		snap := a.snapSig.Get()
		vis := a.winVisibleSig.Get()
		reduce := cx.Env().ReduceMotion()
		running := vis && snap.RunningCount > 0 && !reduce
		if running && !a.ambientActive {
			a.startAmbientLoop(cx)
		} else if !running && a.ambientActive {
			a.stopAmbientLoop()
		}
	})

	// Handle native OS notification clicks (jump straight to the alerted agent).
	cx.OnNotificationPress(func(id string) {
		a.handleNotificationPress(cx, id)
	})

	// Keyboard shortcuts.
	notEdit := core.KeyOptions{When: core.KeyNotEditing}
	alwaysKey := core.KeyOptions{When: core.KeyAlways}

	cx.OnKeyWith("mod+k", alwaysKey, func() {
		if a.hudModeSig.Get() {
			a.ToggleHUDMode(cx)
		}
		if a.cmdPaletteOpenSig.Get() {
			a.closeCommandPalette()
		} else {
			a.openCommandPalette()
		}
	})
	cx.OnKeyWith("mod+m", alwaysKey, func() {
		a.ToggleHUDMode(cx)
	})
	cx.OnKeyWith("mod+1", alwaysKey, func() { a.SetActiveView(ViewLive) })
	cx.OnKeyWith("mod+2", alwaysKey, func() { a.SetActiveView(ViewAgents) })
	cx.OnKeyWith("mod+3", alwaysKey, func() { a.SetActiveView(ViewCost) })
	cx.OnKeyWith("mod+4", alwaysKey, func() { a.SetActiveView(ViewHistory) })
	cx.OnKeyWith("i", notEdit, func() {
		if a.activeViewSig.Get() == ViewLive && !a.hudModeSig.Get() {
			if a.inspectorOpenSig.Get() {
				a.CloseInspector()
			} else {
				a.OpenInspectorForCurrent()
			}
		}
	})
	cx.OnKeyWith("w", notEdit, func() {
		if a.activeViewSig.Get() == ViewLive && !a.hudModeSig.Get() {
			if a.reqViewSig.Get() == ReqViewSwimlane {
				a.SetReqView(ReqViewCurve)
			} else {
				a.SetReqView(ReqViewSwimlane)
			}
		}
	})
	cx.OnKeyWith("o", notEdit, func() {
		if a.activeViewSig.Get() == ViewLive && a.reqViewSig.Get() == ReqViewCurve {
			a.curveOverlaySig.Update(func(v bool) bool { return !v })
		}
	})
	cx.OnKeyWith("t", notEdit, func() {
		if a.settingsSig.Get().ThemeMode == theme.ModeDark {
			a.SetThemeMode(theme.ModeLight)
			a.showToast(a.tr().ToastThemeLight)
		} else {
			a.SetThemeMode(theme.ModeDark)
			a.showToast(a.tr().ToastThemeDark)
		}
	})
	cx.OnKeyWith("escape", alwaysKey, func() {
		if a.cmdPaletteOpenSig.Get() {
			a.closeCommandPalette()
			return
		}
		if a.inspectorOpenSig.Get() {
			a.CloseInspector()
			return
		}
		if a.hudModeSig.Get() {
			a.ToggleHUDMode(cx)
			return
		}
		if a.sessionPopoverSig.Get() || a.settingsPopoverSig.Get() {
			a.sessionPopoverSig.Set(false)
			a.settingsPopoverSig.Set(false)
			return
		}
		if a.agentQuerySig.Get() != "" {
			a.agentQuerySig.Set("")
			return
		}
		if a.isChartZoomed() {
			a.resetChartZoom()
			a.syncTargetsAndKick(false)
			return
		}
		if a.pinnedReqSeqSig.Get() > 0 {
			a.pinnedReqSeqSig.Set(0)
			a.hoverChartIdxSig.Set(-1)
			a.morpher.ClearCrosshair()
			a.syncTargetsAndKick(false)
			return
		}
		if a.activeViewSig.Get() != ViewLive {
			a.SetActiveView(ViewLive)
		}
	})
	cx.OnKeyWith("1", notEdit, func() {
		if a.activeViewSig.Get() == ViewLive {
			a.SelectMetric(MetricCost)
		}
	})
	cx.OnKeyWith("2", notEdit, func() {
		if a.activeViewSig.Get() == ViewLive {
			a.SelectMetric(MetricCache)
		}
	})
	cx.OnKeyWith("3", notEdit, func() {
		if a.activeViewSig.Get() == ViewLive {
			a.SelectMetric(MetricTTFT)
		}
	})
	cx.OnKeyWith("4", notEdit, func() {
		if a.activeViewSig.Get() == ViewLive {
			a.SelectMetric(MetricTPS)
		}
	})
	cx.OnKeyWith("v", notEdit, func() {
		if a.activeViewSig.Get() == ViewLive {
			switch a.reqViewSig.Get() {
			case ReqViewCurve:
				a.SetReqView(ReqViewList)
			case ReqViewList:
				a.SetReqView(ReqViewSwimlane)
			default:
				a.SetReqView(ReqViewCurve)
			}
		}
	})
	cx.OnKeyWith("h", notEdit, func() {
		a.ToggleSubView(ViewHistory)
	})
	if a.opts.OnTriggerBurst != nil {
		cx.OnKeyWith("b", notEdit, func() {
			a.opts.OnTriggerBurst()
		})
	}
	cx.OnKeyWith("left", notEdit, func() {
		if a.activeViewSig.Get() == ViewLive && a.reqViewSig.Get() == ReqViewCurve {
			if conv, ok := a.currentConversation(); ok {
				a.stepInspect(a.buildScopeView(conv).requests, -1)
			}
		}
	})
	cx.OnKeyWith("right", notEdit, func() {
		if a.activeViewSig.Get() == ViewLive && a.reqViewSig.Get() == ReqViewCurve {
			if conv, ok := a.currentConversation(); ok {
				a.stepInspect(a.buildScopeView(conv).requests, 1)
			}
		}
	})

	palOf := func() theme.Palette { return a.palette(cx) }

	return core.View{
		TestID: "desktop-shell",
		StyleFunc: func() core.Style {
			pal := palOf()
			return core.Style{
				FlexGrow:   1,
				Width:      core.Pct(100),
				Height:     core.Pct(100),
				Background: pal.ShellBg,
				Color:      pal.Ink1,
				Overflow:   core.Hidden,
			}
		},
		OnLayout: func(b core.Bounds) {
			if b.Size.Width > 0 && b.Size.Height > 0 {
				a.winSizeSig.Set(b.Size)
			}
		},
		Children: []core.Node{
			core.Show{
				When: func() bool { return a.hudModeSig.Get() },
				Then: func(cx *core.Scope) core.Node {
					return a.buildCompactHUDView(cx)
				},
				Else: func(cx *core.Scope) core.Node {
					return core.View{
						TestID: "desktop-layout",
						Style: core.Style{
							Direction:  core.Column,
							FlexGrow:   1,
							Width:      core.Pct(100),
							Height:     core.Pct(100),
							Padding:    core.All(0),
							Gap:        0,
							AlignItems: core.AlignStretch,
						},
						Children: []core.Node{
							a.buildFlightTopBar(cx),
							core.View{
								TestID: "canvas-stage",
								Style: core.Style{
									Direction:  core.Column,
									FlexGrow:   1,
									FlexShrink: core.Shrink(1),
									MinWidth:   core.Pt(0),
									MinHeight:  core.Pt(0),
									Width:      core.Pct(100),
								},
								Children: []core.Node{
									core.View{
										TestID: "canvas-frame",
										Style: core.Style{
											Direction:  core.Column,
											FlexGrow:   1,
											FlexShrink: core.Shrink(1),
											MinHeight:  core.Pt(0),
											Width:      core.Pct(100),
											Height:     core.Pct(100),
										},
										Children: []core.Node{
											core.Show{
												When: func() bool { return a.activeViewSig.Get() == ViewHistory },
												Then: func(cx *core.Scope) core.Node {
													return a.buildHistoryView(cx)
												},
												Else: func(cx *core.Scope) core.Node {
													return core.Show{
														When: func() bool {
															_, ok := a.currentConversation()
															return ok
														},
														Then: func(cx *core.Scope) core.Node {
															return core.Show{
																When: func() bool { return a.activeViewSig.Get() == ViewAgents },
																Then: func(cx *core.Scope) core.Node {
																	return a.buildAgentsView(cx)
																},
																Else: func(cx *core.Scope) core.Node {
																	return core.Show{
																		When: func() bool { return a.activeViewSig.Get() == ViewCost },
																		Then: func(cx *core.Scope) core.Node {
																			return a.buildCostView(cx)
																		},
																		Else: func(cx *core.Scope) core.Node {
																			return a.buildMainCanvas(cx)
																		},
																	}
																},
															}
														},
														Else: func(cx *core.Scope) core.Node {
															return a.buildEmptyState(cx)
														},
													}
												},
											},
										},
									},
								},
							},
						},
					}
				},
			},
			a.buildInspectorDrawer(cx),
			a.buildCommandPalette(cx),
			a.buildToastOverlay(cx),
		},
	}
}

func (a *App) applyIncomingSnapshot(snap model.AppSnapshot) {
	now := time.Now()
	if a.scopeCx != nil {
		now = a.scopeCx.Now()
	}

	updatedConvID := ""
	for _, c := range snap.Conversations {
		lastSeq := 0
		if len(c.Requests) > 0 {
			lastSeq = c.Requests[len(c.Requests)-1].Seq
		}
		if prev, ok := a.lastSeenSeq[c.ID]; ok && lastSeq > prev {
			updatedConvID = c.ID
		}
		a.lastSeenSeq[c.ID] = lastSeq
	}

	curConvID := a.convIDSig.Get()
	settings := a.settingsSig.Get()

	if settings.AutoFollowActive && snap.ActiveConversationID != "" && snap.ActiveConversationID != curConvID {
		curConvID = snap.ActiveConversationID
		a.convIDSig.Set(curConvID)
		a.scopeSig.Set(scopeAll)
		a.pinnedReqSeqSig.Set(0)
		a.hoverChartIdxSig.Set(-1)
		a.morpher.ClearCrosshair()
	} else if curConvID == "" && len(snap.Conversations) > 0 {
		if snap.ActiveConversationID != "" {
			curConvID = snap.ActiveConversationID
		} else {
			curConvID = snap.Conversations[0].ID
		}
		a.convIDSig.Set(curConvID)
	}

	if updatedConvID != "" {
		if updatedConvID == curConvID {
			a.heroPulse.Trigger(now, 800*time.Millisecond)
		} else {
			a.badgePulse.Trigger(now, 900*time.Millisecond)
		}
	}

	a.snapSig.Set(snap)
	a.snapRevSig.Update(func(n uint64) uint64 { return n + 1 })
	a.checkWatermarkAlerts(snap)
	a.syncTargetsAndKick(false)
}

func (a *App) currentConversation() (model.ConversationSnapshot, bool) {
	snap := a.snapSig.Get()
	cid := a.convIDSig.Get()
	return snap.FindConversation(cid)
}

func (a *App) syncTargetsAndKick(instant bool) {
	conv, ok := a.currentConversation()
	if !ok {
		return
	}
	reduce := a.scopeCx != nil && a.scopeCx.Env().ReduceMotion()
	if reduce || (a.winVisibleSig != nil && !a.winVisibleSig.Get()) {
		instant = true
	}

	// Ensure scope is still valid for this conversation.
	sc := a.scopeSig.Get()
	if sc != scopeAll {
		if _, found := conv.FindAgent(sc); !found {
			a.scopeSig.Set(scopeAll)
		}
	}

	vm := a.buildScopeView(conv)
	a.updateAnimationTargets(conv, vm, instant)
	a.updateCrosshairTarget(vm.requests, instant)

	if instant {
		a.morpher.Step(10)
		a.animTickSig.Update(func(n uint64) uint64 { return n + 1 })
		return
	}
	a.kickAnimLoop()
}

func (a *App) kickAnimLoop() {
	if a.scopeCx == nil || a.animRunning {
		return
	}
	a.animRunning = true
	a.lastAnimStep = a.scopeCx.Now()
	a.scheduleAnimStep()
}

func (a *App) scheduleAnimStep() {
	cx := a.scopeCx
	if cx == nil {
		a.animRunning = false
		return
	}
	cx.Run(func() {
		a.stopAnimTimer = cx.AfterFunc(16*time.Millisecond, func() {
			if a.scopeCx == nil {
				a.animRunning = false
				return
			}
			now := cx.Now()
			dtSec := now.Sub(a.lastAnimStep).Seconds()
			if dtSec <= 0 || dtSec > 0.05 {
				dtSec = 1.0 / 60.0
			}
			a.lastAnimStep = now

			active := false
			if a.springs.StepAll(dtSec) {
				active = true
			}
			if a.morpher.Step(dtSec) {
				active = true
			}
			if a.heroPulse.Active(now) || a.badgePulse.Active(now) {
				active = true
			}

			a.animTickSig.Update(func(n uint64) uint64 { return n + 1 })

			if active {
				a.scheduleAnimStep()
			} else {
				a.animRunning = false
			}
		})
	})
}

func (a *App) startAmbientLoop(cx *core.Scope) {
	a.ambientActive = true
	var tick func()
	tick = func() {
		if !a.ambientActive || a.scopeCx == nil {
			return
		}
		snap := a.snapSig.Get()
		conv, hasConv := a.currentConversation()
		if (snap.RunningCount > 0 || (hasConv && conv.Running)) && !cx.Env().ReduceMotion() {
			ms := float64(cx.Now().UnixMilli()%6600) / 6600.0
			a.ambientPhaseSig.Set(ms)
		}
		cx.Run(func() {
			a.stopAmbTimer = cx.AfterFunc(125*time.Millisecond, tick)
		})
	}
	cx.Run(func() {
		a.stopAmbTimer = cx.AfterFunc(125*time.Millisecond, tick)
	})
}

func (a *App) stopAmbientLoop() {
	a.ambientActive = false
	if a.stopAmbTimer != nil {
		a.stopAmbTimer()
		a.stopAmbTimer = nil
	}
}

func (a *App) breathingPhase() float64 {
	// 2.2s period mapped from 6.6s master phase (3 cycles per 6.6s).
	p := a.ambientPhaseSig.Get() * 3.0
	return p - math.Floor(p)
}

func (a *App) shimmerPhase() float64 {
	// ~3.3s period mapped from 6.6s master phase (2 cycles per 6.6s).
	p := a.ambientPhaseSig.Get() * 2.0
	return p - math.Floor(p)
}

func (a *App) flowDashOffset() float32 {
	// ~1.4s smooth dash flow (-24px period).
	p := a.ambientPhaseSig.Get() * (6.6 / 1.4)
	p = p - math.Floor(p)
	return -float32(p * 24.0)
}

type scopeView struct {
	isTreeView   bool
	activeAgent  model.AgentNode
	metrics      model.ScopeMetrics
	requests     []model.RequestRecord
	latestReq    model.RequestRecord
	hasLatestReq bool
	latestSource string
}

func (a *App) buildScopeView(conv model.ConversationSnapshot) scopeView {
	hasSubs := len(conv.Subagents) > 0
	sc := a.scopeSig.Get()
	isTree := sc == scopeAll && hasSubs

	if isTree {
		sv := scopeView{
			isTreeView:  true,
			activeAgent: conv.Root,
			metrics:     conv.TreeMetrics,
			requests:    conv.Requests,
		}
		if conv.TreeMetrics.LatestRequest != nil {
			sv.latestReq = *conv.TreeMetrics.LatestRequest
			sv.hasLatestReq = true
			sv.latestSource = sv.latestReq.AgentName
			if sv.latestSource == "" {
				if ag, ok := conv.FindAgent(sv.latestReq.AgentID); ok {
					sv.latestSource = ag.Name
				}
			}
		} else if len(conv.Requests) > 0 {
			sv.latestReq = conv.Requests[len(conv.Requests)-1]
			sv.hasLatestReq = true
			sv.latestSource = sv.latestReq.AgentName
		}
		return sv
	}

	targetID := sc
	if targetID == scopeAll {
		targetID = conv.Root.ID
	}
	ag, ok := conv.FindAgent(targetID)
	if !ok {
		ag = conv.Root
	}

	count := 0
	for _, r := range conv.Requests {
		if r.AgentID == ag.ID {
			count++
		}
	}
	filtered := conv.Requests
	if count != len(conv.Requests) {
		filtered = make([]model.RequestRecord, 0, count)
		for _, r := range conv.Requests {
			if r.AgentID == ag.ID {
				filtered = append(filtered, r)
			}
		}
	}

	sv := scopeView{
		isTreeView:  false,
		activeAgent: ag,
		metrics:     ag.Metrics,
		requests:    filtered,
	}
	if ag.Metrics.LatestRequest != nil {
		sv.latestReq = *ag.Metrics.LatestRequest
		sv.hasLatestReq = true
		sv.latestSource = ag.Name
	} else if len(filtered) > 0 {
		sv.latestReq = filtered[len(filtered)-1]
		sv.hasLatestReq = true
		sv.latestSource = ag.Name
	}
	return sv
}

func (a *App) updateAnimationTargets(conv model.ConversationSnapshot, vm scopeView, instant bool) {
	set := func(k string, v float64) {
		if instant {
			a.springs.Jump(k, v)
		} else {
			a.springs.Set(k, v)
		}
	}

	set("hdrAll", conv.TreeMetrics.SessionCostUSD)
	set("hdrRoot", conv.Root.Metrics.SessionCostUSD)
	set("hdrSub", conv.SubagentsCostUSD)

	if vm.isTreeView {
		set("heroCtxPct", conv.PeakContext.Ratio*100)
	} else {
		set("heroCtxPct", vm.activeAgent.ContextRatio*100)
	}

	set("turnCost", vm.metrics.TurnCostUSD)
	set("sessionCost", vm.metrics.SessionCostUSD)

	if vm.isTreeView {
		set("cacheMain", vm.metrics.WeightedCacheHitRate*100)
		set("cacheSub", vm.latestReq.CacheHitRate*100)
		set("ttftMain", vm.metrics.AvgTTFT.Seconds())
		set("ttftSub", vm.latestReq.TTFT.Seconds())
		set("tpsMain", vm.metrics.WeightedDecodeTPS)
		set("tpsSub", vm.latestReq.DecodeTPS)
	} else {
		set("cacheMain", vm.latestReq.CacheHitRate*100)
		set("cacheSub", vm.metrics.WeightedCacheHitRate*100)
		set("ttftMain", vm.latestReq.TTFT.Seconds())
		set("ttftSub", vm.metrics.AvgTTFT.Seconds())
		set("tpsMain", vm.latestReq.DecodeTPS)
		set("tpsSub", vm.metrics.WeightedDecodeTPS)
	}

	metric := a.metricSig.Get()
	slice := tailRequests(vm.requests, chartWindowLen)
	var values [chartWindowLen]float64
	vals := values[:len(slice)]
	for i, r := range slice {
		vals[i] = metricValue(metric, r)
	}
	if metric == MetricCache {
		a.morpher.SetTargets(vals, 100)
	} else {
		scaled, ceiling := robustChartScale(vals)
		a.morpher.SetTargets(scaled, ceiling)
	}
}

func (a *App) updateCrosshairTarget(requests []model.RequestRecord, instant bool) {
	_, idx, slice := a.inspectedRequest(requests)
	if idx >= 0 && len(slice) > 0 {
		frac := 0.5
		if len(slice) > 1 {
			frac = float64(idx) / float64(len(slice)-1)
		}
		a.morpher.SetCrosshairTarget(frac, instant)
	}
}

func tailRequests(reqs []model.RequestRecord, maxN int) []model.RequestRecord {
	if len(reqs) <= maxN {
		return reqs
	}
	return reqs[len(reqs)-maxN:]
}

// robustChartScale compresses extreme single-request outliers via a smooth soft-knee
// above 1.6x P85 so normal telemetry waves remain readable while preserving relative peaks.
func robustChartScale(vals []float64) ([]float64, float64) {
	if len(vals) == 0 {
		return vals, 1
	}
	sorted := make([]float64, 0, len(vals))
	rawMax := 0.0
	for _, v := range vals {
		if v > rawMax {
			rawMax = v
		}
		if v > 0 {
			sorted = append(sorted, v)
		}
	}
	if rawMax <= 0 {
		return vals, 1
	}
	if len(sorted) < 4 {
		return vals, rawMax * 1.18
	}
	sort.Float64s(sorted)
	p85 := sorted[int(float64(len(sorted)-1)*0.85)]
	knee := p85 * 1.45
	if knee <= 0 || rawMax <= knee*1.25 {
		return vals, rawMax * 1.18
	}
	ceiling := knee * 1.32
	out := make([]float64, len(vals))
	for i, v := range vals {
		if v <= knee {
			out[i] = v
		} else {
			excess := (v - knee) / (rawMax - knee)
			out[i] = knee + (ceiling*0.95-knee)*math.Sqrt(excess)
		}
	}
	return out, ceiling
}

func metricTitle(tr *i18n.Strings, m MetricKind) string {
	switch m {
	case MetricTTFT:
		return tr.MetricTTFT
	case MetricCache:
		return tr.MetricCache
	case MetricCost:
		return tr.MetricCost
	default:
		return tr.MetricTPS
	}
}

func metricValue(m MetricKind, r model.RequestRecord) float64 {
	switch m {
	case MetricTTFT:
		return r.TTFT.Seconds()
	case MetricCache:
		return r.CacheHitRate * 100
	case MetricCost:
		return r.CostUSD
	default:
		return r.DecodeTPS
	}
}
