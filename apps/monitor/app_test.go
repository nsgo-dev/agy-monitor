package main

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/config"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/history"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/metrics"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/mock"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/desktop"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/tray"
	_ "github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

type visualHistory struct {
	res history.QueryResult
}

func (v *visualHistory) Refresh(context.Context) error { return nil }
func (v *visualHistory) Query(r history.Range, _ time.Time) history.QueryResult {
	out := v.res
	out.Range = r
	return out
}
func (v *visualHistory) ConsumptionSince(time.Time) history.PoolConsumption {
	return history.PoolConsumption{}
}
func (v *visualHistory) Close() error { return nil }

func makeVisualHistory() *visualHistory {
	return &visualHistory{
		res: history.QueryResult{
			Range:           history.Range7D,
			TotalTokens:     24_850_000,
			OutputTokens:    2_620_000,
			InputTokens:     1_730_000,
			CacheReadTokens: 20_500_000,
			TotalCostUSD:    56.42,
			AvgCostUSD:      8.06,
			CacheSavedUSD:   164.80,
			CacheHitRate:    92.2,
			SessionCount:    34,
			RequestCount:    812,
			Buckets: []history.BucketSummary{
				{Label: "11/26", CacheReadTokens: 2_600_000, InputTokens: 230_000, OutputTokens: 320_000, TotalTokens: 3_150_000, GeminiCostUSD: 4.10, ClaudeGPTCostUSD: 3.05, TotalCostUSD: 7.15, CacheHitPct: 91.9},
				{Label: "11/27", CacheReadTokens: 3_400_000, InputTokens: 290_000, OutputTokens: 420_000, TotalTokens: 4_110_000, GeminiCostUSD: 5.50, ClaudeGPTCostUSD: 4.10, TotalCostUSD: 9.60, CacheHitPct: 92.1},
				{Label: "11/28", CacheReadTokens: 2_100_000, InputTokens: 190_000, OutputTokens: 260_000, TotalTokens: 2_550_000, GeminiCostUSD: 3.30, ClaudeGPTCostUSD: 2.35, TotalCostUSD: 5.65, CacheHitPct: 91.7},
				{Label: "11/29", CacheReadTokens: 3_950_000, InputTokens: 310_000, OutputTokens: 520_000, TotalTokens: 4_780_000, GeminiCostUSD: 6.40, ClaudeGPTCostUSD: 5.10, TotalCostUSD: 11.50, CacheHitPct: 92.7},
				{Label: "11/30", CacheReadTokens: 2_900_000, InputTokens: 250_000, OutputTokens: 360_000, TotalTokens: 3_510_000, GeminiCostUSD: 4.55, ClaudeGPTCostUSD: 3.45, TotalCostUSD: 8.00, CacheHitPct: 92.1},
				{Label: "12/01", CacheReadTokens: 3_350_000, InputTokens: 270_000, OutputTokens: 440_000, TotalTokens: 4_060_000, GeminiCostUSD: 5.20, ClaudeGPTCostUSD: 3.92, TotalCostUSD: 9.12, CacheHitPct: 92.5},
				{Label: "12/02", CacheReadTokens: 2_200_000, InputTokens: 190_000, OutputTokens: 300_000, TotalTokens: 2_690_000, GeminiCostUSD: 3.15, ClaudeGPTCostUSD: 2.25, TotalCostUSD: 5.40, CacheHitPct: 92.1},
			},
			ByModel: []history.ModelUsage{
				{Name: "Gemini 4 Neon (High)", Pool: metrics.PoolGemini, CostUSD: 29.34, Tokens: 13_400_000, Share: 52},
				{Name: "Claude Opus 5.5", Pool: metrics.PoolClaudeGPT, CostUSD: 18.62, Tokens: 6_800_000, Share: 33},
				{Name: "Gemini 4 Flash", Pool: metrics.PoolGemini, CostUSD: 8.46, Tokens: 4_650_000, Share: 15},
			},
			TopSessions: []history.SessionSummary{
				{ConvID: "conv-1", Title: "重构 Antigravity Monitor (NSGo)", PrimaryPool: metrics.PoolGemini, TotalTokens: 8_920_000, CostUSD: 21.40},
				{ConvID: "conv-2", Title: "Apple Liquid Glass 渲染管线调优", PrimaryPool: metrics.PoolClaudeGPT, TotalTokens: 5_410_000, CostUSD: 16.85},
				{ConvID: "conv-3", Title: "SQLite WAL 增量解析与缓存", PrimaryPool: metrics.PoolGemini, TotalTokens: 3_680_000, CostUSD: 8.90},
			},
		},
	}
}

func TestMonitorAppDesktopAndTrayIntegration(t *testing.T) {
	prov := mock.New(time.Hour)
	defer prov.Close()

	storePath := filepath.Join(t.TempDir(), "settings.json")
	store, err := config.NewStore(storePath)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		runMonitorApp(cx, monitorDeps{
			provider:    prov,
			history:     makeVisualHistory(),
			store:       store,
			startHidden: false,
		})
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, ReduceMotion: true}))

	// Main desktop window should be open and visible.
	mainWin := app.Surface("title:Antigravity Monitor")
	mainWin.Find("id:flight-topbar")
	mainWin.Find("id:hero-context-card")
	mainWin.Find("id:kpi-grid")
	mainWin.Find("id:telemetry-card")
	mainWin.Find("id:live-stream-col")

	// Right-click tray icon -> verify context menu items & Auto-Follow toggle sync.
	app.ClickTray("index:0", core.MouseButtonRight)
	if len(app.PopupMenu) < 5 {
		t.Fatalf("expected tray menu items, got %d", len(app.PopupMenu))
	}
	app.ChoosePopup("自动跟随活跃对话")
	if store.Get().AutoFollowActive {
		t.Fatalf("expected AutoFollowActive=false after tray popup toggle")
	}
	app.ClickTray("index:0", core.MouseButtonRight)
	app.ChoosePopup("自动跟随活跃对话")
	if !store.Get().AutoFollowActive {
		t.Fatalf("expected AutoFollowActive=true after second tray popup toggle")
	}

	// Left-click tray icon -> opens Pulse flyout panel.
	app.ClickTray("index:0", core.MouseButtonLeft)
	app.Settle()

	var traySurf *nsgotest.Surface
	for _, s := range app.Surfaces() {
		if s != mainWin {
			traySurf = s
			break
		}
	}
	if traySurf == nil {
		t.Fatalf("expected tray flyout surface after left-clicking tray")
	}
	traySurf.Find("id:dot-matrix")

	// Tray Agents tab -> clicking sub-browser focuses browser in desktop main window.
	traySurf.Press("id:tab-2")
	traySurf.Press("id:agent-row-sub-browser")
	mainWin.Find("id:main-header >> text:browser")

	// Tray History -> clicking Top 3 session switches desktop back to live view.
	traySurf.Press("id:tray-history-nav")
	traySurf.Press("id:th-sess-conv-1")
	mainWin.Find("id:main-canvas")
	traySurf.Press("id:tray-hist-back")

	// Bidirectional settings sync: Tray -> Dark + EN updates Store, Desktop, and App Menu.
	traySurf.Press("id:settings-gear-btn")
	traySurf.Press("id:theme-dark")
	traySurf.Press("id:lang-en")
	got := store.Get()
	if got.ThemeMode != "dark" || got.Language != "en" {
		t.Fatalf("after tray settings: got (%q, %q), want (dark, en)", got.ThemeMode, got.Language)
	}
	// Verify native application menu switched to English.
	app.ChooseMenu("View", "Usage History")
	mainWin.Find("id:history-canvas")
	app.ChooseMenu("View", "Live Monitor")
	mainWin.Find("id:main-canvas")

	// Bidirectional settings sync: Desktop -> Light + ZH updates Store, Tray, and App Menu.
	mainWin.Press("id:settings-btn")
	mainWin.Press("id:settings-theme-1") // Light
	mainWin.Press("id:settings-lang-0")  // ZH
	mainWin.Press("id:settings-done")
	got = store.Get()
	if got.ThemeMode != "light" || got.Language != "zh" {
		t.Fatalf("after desktop settings: got (%q, %q), want (light, zh)", got.ThemeMode, got.Language)
	}
	app.ChooseMenu("视图", "历史消耗统计")
	mainWin.Find("id:history-canvas")

	// Close main window with KeepInTrayOnClose=true -> canceled (hidden), reopen via tray popup.
	if closed := mainWin.Close(); closed {
		t.Fatalf("expected Close()=false when KeepInTrayOnClose=true")
	}
	if app.Quits != 0 {
		t.Fatalf("expected 0 quits after keep-in-tray close, got %d", app.Quits)
	}
	app.ClickTray("index:0", core.MouseButtonRight)
	app.ChoosePopup("打开主面板")
	mainWin.Find("id:flight-topbar")

	// Quit via tray right-click menu.
	app.ClickTray("index:0", core.MouseButtonRight)
	app.ChoosePopup("退出 Antigravity Monitor")
	if app.Quits != 1 {
		t.Fatalf("expected Quits=1 after tray Quit, got %d", app.Quits)
	}
}

// TestMonitorAppMenusAndLifecycle verifies native Application Menu, Dock Menu,
// KeepInTrayOnClose hide+reopen, and OnQuitRequest on both headless and `-target macos`.
func TestMonitorAppMenusAndLifecycle(t *testing.T) {
	prov := mock.New(time.Hour)
	defer prov.Close()

	storePath := filepath.Join(t.TempDir(), "settings.json")
	store, err := config.NewStore(storePath)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		runMonitorApp(cx, monitorDeps{
			provider:    prov,
			history:     makeVisualHistory(),
			store:       store,
			startHidden: false,
		})
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, ReduceMotion: true}))

	mainWin := app.Surface("title:Antigravity Monitor")
	mainWin.Find("id:hero-context-card")

	// 1. Native Application Menu: View -> History / Live / Toggle Theme.
	app.ChooseMenu("视图", "历史消耗统计")
	mainWin.Find("id:history-canvas")
	app.ChooseMenu("视图", "实时监控")
	mainWin.Find("id:main-canvas")

	// Default theme is Obsidian Dark; first toggle switches to light, second back to dark.
	app.ChooseMenu("视图", "切换浅色/深色玻璃")
	if store.Get().ThemeMode != "light" {
		t.Fatalf("after menu toggle theme: got %q, want light", store.Get().ThemeMode)
	}
	app.ChooseMenu("视图", "切换浅色/深色玻璃")
	if store.Get().ThemeMode != "dark" {
		t.Fatalf("after second menu toggle theme: got %q, want dark", store.Get().ThemeMode)
	}

	// 2. Native Application Menu: Window -> Always on Top.
	app.ChooseMenu("窗口", "主窗始终置顶")
	if !store.Get().AlwaysOnTop {
		t.Fatalf("expected AlwaysOnTop=true after Window menu toggle")
	}
	app.ChooseMenu("窗口", "主窗始终置顶")
	if store.Get().AlwaysOnTop {
		t.Fatalf("expected AlwaysOnTop=false after second Window menu toggle")
	}

	// 3. Native Application Menu: Antigravity Monitor -> Settings…
	app.ChooseMenu("Antigravity Monitor", "设置…")
	mainWin.Find("id:settings-theme-seg")
	mainWin.Press("id:settings-done")

	// 4. Native Dock Menu: Usage History + Auto-Follow Active toggle.
	app.ChooseDockMenu("历史消耗统计")
	mainWin.Find("id:history-canvas")
	app.ChooseDockMenu("自动跟随活跃对话")
	if store.Get().AutoFollowActive {
		t.Fatalf("expected AutoFollowActive=false after Dock menu toggle")
	}
	app.ChooseDockMenu("自动跟随活跃对话")
	if !store.Get().AutoFollowActive {
		t.Fatalf("expected AutoFollowActive=true after second Dock menu toggle")
	}

	// 5. KeepInTrayOnClose=true: Close hides window instead of quitting, then Dock menu reopens.
	if closed := mainWin.Close(); closed {
		t.Fatalf("expected Close()=false when KeepInTrayOnClose=true")
	}
	if app.Quits != 0 {
		t.Fatalf("expected Quits=0 when closing with KeepInTrayOnClose=true, got %d", app.Quits)
	}
	if nsgotest.Target() != "" {
		if st := mainWin.WindowState(); st.Visible {
			t.Fatalf("expected native window hidden after KeepInTrayOnClose close")
		}
	}
	app.ChooseDockMenu("打开主面板")
	mainWin.Find("id:flight-topbar")
	if nsgotest.Target() != "" {
		if st := mainWin.WindowState(); !st.Visible {
			t.Fatalf("expected native window visible after Dock Open Dashboard")
		}
	}

	// 6. OnQuitRequest (Cmd+Q) quits cleanly even while KeepInTrayOnClose=true.
	app.RequestQuit(false)
	if app.Quits != 1 {
		t.Fatalf("expected Quits=1 after RequestQuit, got %d", app.Quits)
	}
}

// TestMonitorAppCloseToQuitAndTrayOnly covers KeepInTrayOnClose=false quitting on close,
// -tray-only deferred main window creation, and OnReopen restoration.
func TestMonitorAppCloseToQuitAndTrayOnly(t *testing.T) {
	t.Run("CloseToQuit", func(t *testing.T) {
		prov := mock.New(time.Hour)
		defer prov.Close()

		storePath := filepath.Join(t.TempDir(), "settings.json")
		store, err := config.NewStore(storePath)
		if err != nil {
			t.Fatalf("NewStore: %v", err)
		}
		if _, err := store.Update(func(s *model.Settings) {
			s.KeepInTrayOnClose = false
		}); err != nil {
			t.Fatalf("store.Update: %v", err)
		}

		app := nsgotest.StartApp(t, func(cx *core.Scope) {
			runMonitorApp(cx, monitorDeps{
				provider:    prov,
				history:     makeVisualHistory(),
				store:       store,
				startHidden: false,
			})
		}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, ReduceMotion: true}))

		mainWin := app.Surface("title:Antigravity Monitor")
		if closed := mainWin.Close(); !closed {
			t.Fatalf("expected Close()=true when KeepInTrayOnClose=false")
		}
		if app.Quits != 1 {
			t.Fatalf("expected Quits=1 when closing with KeepInTrayOnClose=false, got %d", app.Quits)
		}
	})

	t.Run("TrayOnlyStartHidden", func(t *testing.T) {
		prov := mock.New(time.Hour)
		defer prov.Close()

		storePath := filepath.Join(t.TempDir(), "settings.json")
		store, err := config.NewStore(storePath)
		if err != nil {
			t.Fatalf("NewStore: %v", err)
		}

		app := nsgotest.StartApp(t, func(cx *core.Scope) {
			runMonitorApp(cx, monitorDeps{
				provider:    prov,
				history:     makeVisualHistory(),
				store:       store,
				startHidden: true,
			})
		}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, ReduceMotion: true}))

		for _, s := range app.Surfaces() {
			if s.Config().Title == "Antigravity Monitor" {
				t.Fatalf("expected no Antigravity Monitor desktop window on startHidden")
			}
		}
		// Choosing Dock Menu "打开主面板" creates the desktop window on demand.
		app.ChooseDockMenu("打开主面板")
		mainWin := app.Surface("title:Antigravity Monitor")
		mainWin.Find("id:hero-context-card")
	})
}

// TestVisualAcceptanceDesktop renders all desktop dashboard states and captures
// real macOS screenshots when run with `nsgo test -target macos`.
func TestVisualAcceptanceDesktop(t *testing.T) {
	prov := mock.New(time.Hour)
	defer prov.Close()

	s := model.DefaultSettings()
	s.ThemeMode = "light"
	s.Language = "zh"

	dApp := desktop.New(prov, desktop.Options{
		Settings:       &s,
		History:        makeVisualHistory(),
		ShowDevToolbar: true,
		LiveRunning:    true,
		OnTriggerBurst: func() { prov.TriggerBurst() },
		OnToggleLive:   func() bool { return true },
	})
	defer dApp.Close()

	app := nsgotest.Start(t, dApp.View,
		nsgotest.Size(1160, 700),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{ReduceMotion: true}),
	)

	// 1. Light Glass, ZH, Whole Tree Live (with Y-axis ticks & production quick actions checked below)
	app.Find("id:hero-context-card")
	app.Find("id:curve-y-ticks")
	app.Screenshot("desktop_light_zh_tree")

	// 1b. Pinned request state ("已固定 · 返回最新" pill in telemetry header)
	app.Press("id:prev-req-btn")
	app.Find("id:curve-unpin-pill")
	app.Screenshot("desktop_light_zh_pinned")
	app.Press("id:curve-unpin-pill")

	// 2. Single-Node view (Main Agent via Swarm Bay tile)
	app.Press("id:ctx-row-root")
	app.Screenshot("desktop_light_zh_single")

	// 3. Back to Whole Tree + Per-Request List with expanded accordion
	app.Press("id:node-combined")
	app.Press("id:req-view-1")
	snap := prov.Snapshot()
	if conv, ok := snap.FindConversation(snap.ActiveConversationID); ok && len(conv.Requests) > 0 {
		lastSeq := conv.Requests[len(conv.Requests)-1].Seq
		app.Press("id:req-row-" + intToStr(lastSeq))
	}
	app.Screenshot("desktop_light_zh_list")
	app.Press("id:req-view-0")

	// 4. Usage History (Light)
	app.Press("id:history-nav-btn")
	app.Find("id:hist-chart-card")
	app.Screenshot("desktop_light_zh_history")

	// 5. Usage History (Dark)
	app.Post(func() { dApp.SetThemeMode("dark") })
	app.Settle()
	app.Screenshot("desktop_dark_zh_history")

	// 6. Dark Glass, ZH, Whole Tree Live
	app.Press("id:hist-back-btn")
	app.Find("id:hero-context-card")
	app.Screenshot("desktop_dark_zh_tree")

	// 7. Light Glass, EN, Whole Tree Live
	app.Post(func() {
		dApp.SetThemeMode("light")
		dApp.SetLanguage("en")
	})
	app.Settle()
	app.Screenshot("desktop_light_en_tree")

	// 8. Session Switcher popover (ZH)
	app.Post(func() { dApp.SetLanguage("zh") })
	app.Settle()
	app.Press("id:session-picker")
	app.Find("id:auto-follow-row")
	app.Screenshot("desktop_session_popover")
	app.Press("id:session-picker")

	// 9. Settings popover (Light + Dark)
	app.Press("id:settings-btn")
	app.Find("id:settings-theme-seg")
	app.Screenshot("desktop_settings_popover")
	app.Press("id:settings-theme-2") // Dark
	app.Settle()
	app.Screenshot("desktop_dark_settings_popover")
	app.Press("id:settings-theme-1") // Light
	app.Press("id:settings-done")

	// 10. Spotlight Command Palette (⌘K) — Light & Dark
	app.Key("mod+k")
	app.Find("id:cmd-palette")
	app.Screenshot("desktop_cmd_palette")
	app.Post(func() { dApp.SetThemeMode("dark") })
	app.Settle()
	app.Screenshot("desktop_dark_cmd_palette")
	app.Post(func() { dApp.SetThemeMode("light") })
	app.Settle()
	app.Key("escape")

	// 11. Dual-metric curve overlay + right-side slide-over Inspector Drawer (Light & Dark)
	app.Press("id:curve-overlay-btn")
	app.Settle()
	app.Screenshot("desktop_curve_overlay")
	app.Press("id:curve-inspect-btn")
	app.Find("id:inspector-drawer")
	app.Settle()
	app.Screenshot("desktop_inspector_drawer")
	app.Post(func() { dApp.SetThemeMode("dark") })
	app.Settle()
	app.Screenshot("desktop_dark_inspector_drawer")
	app.Key("escape")
	app.Press("id:curve-overlay-btn")

	// 12. Parallel Agent Swimlane Waterfall view (Dark & Light)
	app.Press("id:req-view-2")
	app.Find("id:req-swimlane-wrap")
	app.Settle()
	app.Screenshot("desktop_dark_swimlane")
	app.Post(func() { dApp.SetThemeMode("light") })
	app.Settle()
	app.Screenshot("desktop_swimlane")
	app.Press("id:req-view-0")

	// 13. Floating Compact HUD Mini-Mode (Light & Dark)
	app.Key("mod+m")
	app.Find("id:hud-view")
	app.Resize(408, 142)
	app.Settle()
	app.Screenshot("desktop_compact_hud")
	app.Post(func() { dApp.SetThemeMode("dark") })
	app.Settle()
	app.Screenshot("desktop_dark_compact_hud")
	app.Post(func() { dApp.SetThemeMode("light") })
	app.Key("escape")

	// 14. v4.0 Dedicated Agents View (Squads Light/Dark + Full-Height Lanes)
	app.Resize(1060, 680)
	app.Key("mod+2")
	app.Find("id:agents-canvas")
	app.Settle()
	app.Screenshot("desktop_v4_agents_squads")
	app.Post(func() { dApp.SetThemeMode("dark") })
	app.Settle()
	app.Screenshot("desktop_dark_v4_agents_squads")
	app.Post(func() { dApp.SetThemeMode("light") })
	app.Press("id:agents-mode-2")
	app.Find("id:agents-lanes-card")
	app.Settle()
	app.Screenshot("desktop_v4_agents_lanes")
	app.Press("id:agents-mode-0")

	// 15. v4.0 Dedicated Cost & Models Attribution View (Light/Dark) + Model-Filtered Curve
	app.Key("mod+3")
	app.Find("id:cost-canvas")
	app.Settle()
	app.Screenshot("desktop_v4_cost_attribution")
	app.Post(func() { dApp.SetThemeMode("dark") })
	app.Settle()
	app.Screenshot("desktop_dark_v4_cost_attribution")
	app.Post(func() { dApp.SetThemeMode("light") })
	app.Settle()
	app.Press("id:cost-model-row-0")
	app.Find("id:curve-model-filter-pill")
	app.Settle()
	app.Screenshot("desktop_v4_model_filtered_curve")
	app.Press("id:curve-model-filter-pill")

	// 16. Wide screen responsive editorial layout
	app.Resize(1440, 900)
	app.Settle()
	app.Screenshot("desktop_wide_1440x900")
}

// TestVisualAcceptanceEmptyState renders the upgraded Liquid Glass Empty State Card in Light & Dark.
func TestVisualAcceptanceEmptyState(t *testing.T) {
	dApp := desktop.New(nil, desktop.Options{
		ThemeMode: "light",
		History:   makeVisualHistory(),
	})
	defer dApp.Close()

	app := nsgotest.Start(t, dApp.View,
		nsgotest.Size(1160, 700),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{ReduceMotion: true}),
	)

	app.Find("id:live-empty-card")
	app.Screenshot("desktop_empty_light")

	app.Post(func() { dApp.SetThemeMode("dark") })
	app.Settle()
	app.Screenshot("desktop_empty_dark")
}

// TestVisualAcceptanceTray renders all Pulse tray flyout states and captures
// real macOS screenshots when run with `nsgo test -target macos`.
func TestVisualAcceptanceTray(t *testing.T) {
	prov := mock.New(time.Hour)
	defer prov.Close()

	ctl := tray.New(tray.Options{
		Provider: prov,
		History:  makeVisualHistory(),
	})
	defer ctl.Close()

	s := model.DefaultSettings()
	s.ThemeMode = "light"
	s.Language = "zh"
	ctl.State().ApplySettings(s)

	app := nsgotest.Start(t, ctl.FlyoutView,
		nsgotest.Size(336, 512),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{ReduceMotion: true}),
	)

	// 1. Light Overview
	app.Find("id:dot-matrix")
	app.Screenshot("tray_light_overview")

	// 2. Light Perf
	app.Press("id:tab-1")
	app.Find("id:perf-last-hit")
	app.Screenshot("tray_light_perf")

	// 3. Light Agents
	app.Press("id:tab-2")
	app.Find("id:agent-split-track")
	app.Screenshot("tray_light_agents")

	// 4. Light History (Token mode + clickable Cost mode)
	app.Press("id:tray-history-nav")
	app.Find("id:tray-hist-bars")
	app.Screenshot("tray_light_history")
	app.Press("id:tray-hist-hero-cost")
	app.Find("id:th-legend-cost")
	app.Screenshot("tray_light_history_cost")
	app.Press("id:tray-hist-hero-tok")

	// 5. Light Session Switcher & Settings popovers
	app.Press("id:tray-hist-back")
	app.Press("id:tab-0")
	app.Press("id:conv-switcher")
	app.Find("id:pop-autofollow")
	app.Screenshot("tray_light_sessions")
	app.Press("id:conv-switcher")

	app.Press("id:settings-gear-btn")
	app.Find("id:settings-done")
	app.Screenshot("tray_light_settings")
	app.Press("id:theme-dark")
	app.Settle()
	app.Screenshot("tray_dark_settings")
	app.Press("id:settings-done")

	// 6. Dark Overview
	app.Settle()
	app.Screenshot("tray_dark_overview")
}

// TestFullFeatureAcceptanceDesktop exhaustively verifies every interactive desktop
// feature in a real macOS window (hover readouts, context row click, all 4 KPI metrics,
// curve scrubbing + pinning + keyboard shortcuts, concurrent badge + session switch +
// auto-follow, all settings toggles + Check Updates, all History ranges/metrics/hover/Top-3
// jump, and responsive min/default/wide sizing).
func TestFullFeatureAcceptanceDesktop(t *testing.T) {
	prov := mock.New(time.Hour)
	defer prov.Close()

	s := model.DefaultSettings()
	s.ThemeMode = "light"
	s.Language = "zh"

	var burstCount int
	var lastSettings model.Settings
	dApp := desktop.New(prov, desktop.Options{
		Settings:         &s,
		History:          makeVisualHistory(),
		ShowDevToolbar:   true,
		LiveRunning:      true,
		OnTriggerBurst:   func() { burstCount++; prov.TriggerBurst() },
		OnToggleLive:     func() bool { return true },
		OnSettingsChange: func(next model.Settings) { lastSettings = next },
	})
	defer dApp.Close()

	app := nsgotest.Start(t, dApp.View,
		nsgotest.Size(900, 590),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{ReduceMotion: false}),
	)

	// 1. Focus root agent -> Single-Node Semantic Context Anatomy legend hover -> floating readout pill appears.
	app.Press("id:ctx-row-root")
	for i := 0; i < 4; i++ {
		app.Advance(240 * time.Millisecond)
	}
	app.Hover("id:ctx-leg-0")
	app.Find("id:ctx-hover-pill")
	app.Screenshot("full_ctx_hover")
	app.HoverOut()
	app.Press("id:node-combined")
	for i := 0; i < 4; i++ {
		app.Advance(240 * time.Millisecond)
	}

	// 2. Clicking a subagent tile in the Live Swarm Bay jumps to that subagent + spring converges.
	app.Press("id:ctx-row-sub-browser")
	for i := 0; i < 6; i++ {
		app.Advance(240 * time.Millisecond)
	}
	app.Find("id:main-header >> text:browser")
	app.Find("id:hero-context-card >> text:9.7%")

	// 3. Back to Whole Tree + cycle ALL 4 KPI cards (Cache, Cost, TTFT, TPS).
	app.Press("id:node-combined")
	for i := 0; i < 4; i++ {
		app.Advance(240 * time.Millisecond)
	}
	app.Press("id:kpi-cache")
	app.Find("id:telemetry-hdr >> text:缓存命中率")
	for i := 0; i < 4; i++ {
		app.Advance(240 * time.Millisecond)
	}
	app.Screenshot("full_kpi_cache")

	app.Press("id:kpi-cost")
	app.Find("id:telemetry-hdr >> text:单次费用")
	for i := 0; i < 4; i++ {
		app.Advance(240 * time.Millisecond)
	}
	app.Screenshot("full_kpi_cost")

	app.Press("id:kpi-ttft")
	app.Find("id:telemetry-hdr >> text:首字时长 TTFT")
	app.Press("id:kpi-tps")
	app.Find("id:telemetry-hdr >> text:纯吐字速度")

	// 4. Curve hover scrubbing (floating readout pill) + click-to-pin + '<'/'>' stepper + keyboard shortcuts.
	app.HoverAt("id:morph-chart-box", core.Point{X: 160, Y: 40})
	app.Find("id:curve-hover-pill")
	app.Screenshot("full_curve_hover")
	app.PressAt("id:morph-chart-box", core.Point{X: 160, Y: 40})
	app.Press("id:prev-req-btn")
	app.Press("id:next-req-btn")
	app.Key("left")
	app.Key("right")
	app.Key("b")
	if burstCount != 1 {
		t.Fatalf("keyboard 'b' burstCount = %d, want 1", burstCount)
	}
	app.Key("t") // light -> dark
	if lastSettings.ThemeMode != "dark" {
		t.Fatalf("keyboard 't' ThemeMode = %q, want dark", lastSettings.ThemeMode)
	}
	app.Key("t") // dark -> light
	if lastSettings.ThemeMode != "light" {
		t.Fatalf("second keyboard 't' ThemeMode = %q, want light", lastSettings.ThemeMode)
	}

	// 5. Session switcher pill opens Session Switcher -> manual switch disables AutoFollow -> toggle back ON.
	app.Press("id:session-picker")
	app.Find("id:auto-follow-row")
	convs := prov.Snapshot().Conversations
	if len(convs) < 2 {
		t.Fatalf("expected >= 2 mock conversations, got %d", len(convs))
	}
	app.Press("id:conv-" + convs[1].ID)
	if lastSettings.AutoFollowActive {
		t.Fatalf("expected AutoFollowActive=false after manual session select")
	}
	app.Press("id:session-picker")
	app.Press("id:auto-follow-sw")
	if !lastSettings.AutoFollowActive {
		t.Fatalf("expected AutoFollowActive=true after toggling switch back on")
	}
	app.Press("id:session-picker") // close

	// 6. Settings: toggle all 4 switches (LaunchAtLogin, KeepInTray, AlwaysOnTop, ContextWarn80) + Check Updates.
	app.Press("id:settings-btn")
	app.Press("id:set-launch-sw")
	if !lastSettings.LaunchAtLogin {
		t.Fatalf("expected LaunchAtLogin=true")
	}
	app.Press("id:set-tray-sw")
	if lastSettings.KeepInTrayOnClose {
		t.Fatalf("expected KeepInTrayOnClose=false")
	}
	app.Press("id:set-ontop-sw")
	if !lastSettings.AlwaysOnTop {
		t.Fatalf("expected AlwaysOnTop=true")
	}
	app.Press("id:set-warn-sw")
	if lastSettings.ContextWarnThreshold != 0 {
		t.Fatalf("expected ContextWarnThreshold=0 after toggling warn off, got %v", lastSettings.ContextWarnThreshold)
	}
	app.Press("id:set-warn-sw")
	if lastSettings.ContextWarnThreshold != 0.80 {
		t.Fatalf("expected ContextWarnThreshold=0.80 after toggling warn back on, got %v", lastSettings.ContextWarnThreshold)
	}
	app.Press("id:desk-check-updates") // closes popover & invokes updater cleanly

	// 7. History view: all 4 ranges (Today/7D/30D/All), all 3 metrics (Token/Cost/Cache), bar hover, Top 3 session click.
	app.Press("id:history-nav-btn")
	app.Find("id:history-canvas")
	app.Press("id:hist-range-0") // Today
	app.Press("id:hist-range-2") // 30D
	app.Press("id:hist-range-3") // All
	app.Press("id:hist-range-1") // 7D
	app.Press("id:hist-metric-1") // Cost
	app.Find("id:hist-chart-hdr >> text:费用走势")
	app.Press("id:hist-metric-2") // Cache Rate
	app.Find("id:hist-chart-hdr >> text:缓存命中率")
	app.HoverAt("id:hist-bars-canvas", core.Point{X: 120, Y: 60})
	app.Find("id:hist-hover-pill")
	app.Screenshot("full_hist_cache_hover")
	app.HoverOut()
	app.Press("id:hsess-conv-1") // Top 3 session click -> jumps back to Live Monitor
	app.Find("id:main-canvas")

	// 8. Responsive min & wide window sizes.
	app.Resize(760, 520)
	app.Settle()
	app.Find("id:hero-context-card")
	app.Resize(1440, 900)
	app.Settle()
	app.Find("id:telemetry-card")
}

// TestFullFeatureAcceptanceTray exhaustively verifies every interactive Pulse tray
// flyout feature in a real macOS window (dot-matrix hover pill, context row focus,
// agent row focus, history all 4 ranges + bar hover pill + Top 3 session click,
// all 5 settings switches + theme + language + Check Updates).
func TestFullFeatureAcceptanceTray(t *testing.T) {
	prov := mock.New(time.Hour)
	defer prov.Close()

	var focusedConv, focusedAgent string
	var lastSettings model.Settings
	ctl := tray.New(tray.Options{
		Provider: prov,
		History:  makeVisualHistory(),
		Callbacks: tray.Callbacks{
			OnFocusAgent: func(c, a string) {
				focusedConv = c
				focusedAgent = a
			},
			OnSettingsChange: func(s model.Settings) { lastSettings = s },
		},
	})
	defer ctl.Close()

	app := nsgotest.Start(t, ctl.FlyoutView,
		nsgotest.Size(336, 512),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{ReduceMotion: false}),
	)

	// 1. 34x8 Dot Matrix hover -> micro floating hover pill appears.
	app.HoverAt("id:dot-matrix", core.Point{X: 280, Y: 29})
	app.Find("id:dot-pill")
	app.Screenshot("full_tray_dot_hover")
	app.HoverOut()

	// 2. Overview Context bar click -> OnFocusAgent(convID, "root").
	app.Press("id:ctx-root")
	if focusedConv == "" || focusedAgent != model.RootAgentID {
		t.Fatalf("ctx-root OnFocusAgent = (%q, %q), want non-empty conv + root", focusedConv, focusedAgent)
	}

	// 3. Agents tab subagent click -> OnFocusAgent(convID, "sub-browser").
	app.Press("id:tab-2")
	for i := 0; i < 60; i++ {
		app.Advance(16 * time.Millisecond)
	}
	app.Press("id:agent-row-sub-browser")
	if focusedAgent != "sub-browser" {
		t.Fatalf("agent-row-sub-browser focusedAgent = %q, want sub-browser", focusedAgent)
	}

	// 4. Tray History: all 4 ranges + bar hover pill + Top 3 session click.
	app.Press("id:tray-history-nav")
	app.Find("id:th-bars-canvas")
	app.Press("id:hrng-0")
	app.Press("id:hrng-2")
	app.Press("id:hrng-3")
	app.Press("id:hrng-1")
	app.HoverAt("id:th-bars-canvas", core.Point{X: 150, Y: 28})
	app.Find("id:th-hover-pill")
	app.Screenshot("full_tray_hist_hover")
	app.HoverOut()
	app.Press("id:th-sess-conv-1")
	if focusedConv != "conv-1" || focusedAgent != "" {
		t.Fatalf("th-sess-conv-1 OnFocusAgent = (%q, %q), want (conv-1, \"\")", focusedConv, focusedAgent)
	}
	app.Press("id:tray-hist-back")

	// 5. Tray Settings: all 5 switches + theme + language + Check Updates.
	app.Press("id:settings-gear-btn")
	app.Press("id:set-launch")
	if !lastSettings.LaunchAtLogin {
		t.Fatalf("tray LaunchAtLogin = false, want true")
	}
	app.Press("id:set-keep-tray")
	if lastSettings.KeepInTrayOnClose {
		t.Fatalf("tray KeepInTrayOnClose = true, want false")
	}
	app.Press("id:set-top")
	if !lastSettings.AlwaysOnTop {
		t.Fatalf("tray AlwaysOnTop = false, want true")
	}
	app.Press("id:set-warn")
	if lastSettings.ContextWarnThreshold != 0 {
		t.Fatalf("tray ContextWarnThreshold = %v, want 0", lastSettings.ContextWarnThreshold)
	}
	app.Press("id:set-follow")
	if lastSettings.AutoFollowActive {
		t.Fatalf("tray AutoFollowActive = true, want false")
	}
	app.Press("id:theme-dark")
	app.Press("id:lang-en")
	if lastSettings.ThemeMode != "dark" || lastSettings.Language != "en" {
		t.Fatalf("tray settings = (%q, %q), want (dark, en)", lastSettings.ThemeMode, lastSettings.Language)
	}
	app.Press("id:tray-check-updates") // closes popover & invokes updater cleanly
}

func intToStr(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	pos := len(buf)
	for n > 0 {
		pos--
		buf[pos] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[pos:])
}
