package desktop_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/history"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/metrics"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/mock"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/desktop"
	_ "github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

type fakeHistory struct {
	result history.QueryResult
}

func (f *fakeHistory) Refresh(context.Context) error { return nil }
func (f *fakeHistory) Query(r history.Range, _ time.Time) history.QueryResult {
	res := f.result
	res.Range = r
	return res
}
func (f *fakeHistory) ConsumptionSince(time.Time) history.PoolConsumption {
	return history.PoolConsumption{}
}
func (f *fakeHistory) Close() error { return nil }

func sampleHistory() *fakeHistory {
	return &fakeHistory{
		result: history.QueryResult{
			Range:           history.Range7D,
			TotalTokens:     18_420_000,
			OutputTokens:    1_940_000,
			InputTokens:     1_280_000,
			CacheReadTokens: 15_200_000,
			TotalCostUSD:    42.84,
			AvgCostUSD:      6.12,
			CacheSavedUSD:   126.40,
			CacheHitRate:    92.2,
			SessionCount:    28,
			RequestCount:    642,
			Buckets: []history.BucketSummary{
				{Label: "11/26", CacheReadTokens: 1_900_000, InputTokens: 180_000, OutputTokens: 240_000, TotalTokens: 2_320_000, GeminiCostUSD: 3.10, ClaudeGPTCostUSD: 2.20, TotalCostUSD: 5.30, CacheHitPct: 91.3},
				{Label: "11/27", CacheReadTokens: 2_400_000, InputTokens: 210_000, OutputTokens: 310_000, TotalTokens: 2_920_000, GeminiCostUSD: 4.20, ClaudeGPTCostUSD: 3.15, TotalCostUSD: 7.35, CacheHitPct: 92.0},
				{Label: "11/28", CacheReadTokens: 1_650_000, InputTokens: 140_000, OutputTokens: 190_000, TotalTokens: 1_980_000, GeminiCostUSD: 2.80, ClaudeGPTCostUSD: 1.90, TotalCostUSD: 4.70, CacheHitPct: 92.2},
				{Label: "11/29", CacheReadTokens: 2_850_000, InputTokens: 220_000, OutputTokens: 390_000, TotalTokens: 3_460_000, GeminiCostUSD: 5.10, ClaudeGPTCostUSD: 3.95, TotalCostUSD: 9.05, CacheHitPct: 92.8},
				{Label: "11/30", CacheReadTokens: 2_100_000, InputTokens: 190_000, OutputTokens: 270_000, TotalTokens: 2_560_000, GeminiCostUSD: 3.40, ClaudeGPTCostUSD: 2.60, TotalCostUSD: 6.00, CacheHitPct: 91.7},
				{Label: "12/01", CacheReadTokens: 2_600_000, InputTokens: 200_000, OutputTokens: 330_000, TotalTokens: 3_130_000, GeminiCostUSD: 4.00, ClaudeGPTCostUSD: 2.94, TotalCostUSD: 6.94, CacheHitPct: 92.9},
				{Label: "12/02", CacheReadTokens: 1_700_000, InputTokens: 140_000, OutputTokens: 210_000, TotalTokens: 2_050_000, GeminiCostUSD: 2.10, ClaudeGPTCostUSD: 1.40, TotalCostUSD: 3.50, CacheHitPct: 92.4},
			},
			ByModel: []history.ModelUsage{
				{Name: "Gemini 4 Neon (High)", Pool: metrics.PoolGemini, CostUSD: 21.40, Tokens: 10_200_000, Share: 50},
				{Name: "Claude Opus 5.5", Pool: metrics.PoolClaudeGPT, CostUSD: 14.99, Tokens: 4_800_000, Share: 35},
				{Name: "Gemini 4 Flash", Pool: metrics.PoolGemini, CostUSD: 6.45, Tokens: 3_420_000, Share: 15},
			},
			TopSessions: []history.SessionSummary{
				{ConvID: "conv-alpha", Title: "重构 Antigravity Monitor", PrimaryPool: metrics.PoolGemini, TotalTokens: 6_840_000, CostUSD: 16.20},
				{ConvID: "conv-beta", Title: "修复 GPU 渲染管线内存泄漏", PrimaryPool: metrics.PoolClaudeGPT, TotalTokens: 4_120_000, CostUSD: 12.85},
				{ConvID: "conv-gamma", Title: "SQLite WAL 增量解析优化", PrimaryPool: metrics.PoolGemini, TotalTokens: 2_950_000, CostUSD: 6.40},
			},
		},
	}
}

func TestDesktopLiveTreeAndSingleNode(t *testing.T) {
	prov := mock.New(time.Hour)
	defer prov.Close()

	dApp := desktop.New(prov, desktop.Options{
		ThemeMode: "light",
		History:   sampleHistory(),
	})
	defer dApp.Close()

	app := nsgotest.Start(t, dApp.View,
		nsgotest.Size(900, 590),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{ReduceMotion: true}),
	)

	// Whole-tree Flight Deck view is active initially with unified Top Command Bar + Live Stream.
	app.Find("id:flight-topbar")
	app.Find("id:hero-context-card")
	app.Find("id:live-stream-col")
	app.Find("id:kpi-grid")
	app.Find("id:telemetry-card")
	app.Find("id:main-header >> text:antigravity_monitor")

	// Focus root agent node via Live Swarm tile.
	app.Press("id:ctx-row-root")
	app.Find("id:main-header >> text:主 Agent")

	// Switch back to whole tree via breadcrumb pill.
	app.Press("id:node-combined")
	app.Find("id:main-header >> text:antigravity_monitor")
}

func TestDesktopKPIAndTelemetryListAccordion(t *testing.T) {
	prov := mock.New(time.Hour)
	defer prov.Close()

	dApp := desktop.New(prov, desktop.Options{
		ThemeMode: "light",
	})
	defer dApp.Close()

	app := nsgotest.Start(t, dApp.View,
		nsgotest.Size(900, 590),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{ReduceMotion: true}),
	)

	// Click TTFT KPI tile -> chart heading switches.
	app.Press("id:kpi-ttft")
	app.Find("text:首字时长 TTFT · 逐次请求")

	// Click Cache KPI tile.
	app.Press("id:kpi-cache")
	app.Find("text:缓存命中率 · 逐次请求")

	// Switch Curve -> List view.
	app.Press("id:req-view-1")
	app.Find("id:pane-list")
	app.Find("id:req-list-hdr")

	// Expand latest request row accordion.
	snap := prov.Snapshot()
	conv, ok := snap.FindConversation(snap.ActiveConversationID)
	if !ok || len(conv.Requests) == 0 {
		t.Fatalf("expected mock requests")
	}
	latestSeq := conv.Requests[len(conv.Requests)-1].Seq
	app.Press("id:req-row-" + itoa(latestSeq))
	app.Find("id:req-detail-" + itoa(latestSeq))

	// Switch back to Curve view and step prev/next.
	app.Press("id:req-view-0")
	app.Find("id:pane-curve")
	app.Press("id:prev-req-btn")
	app.Press("id:next-req-btn")
}

func TestDesktopSessionAndSettingsPopovers(t *testing.T) {
	prov := mock.New(time.Hour)
	defer prov.Close()

	var lastSettings model.Settings
	settingsChanges := 0
	dApp := desktop.New(prov, desktop.Options{
		ThemeMode: "light",
		OnSettingsChange: func(s model.Settings) {
			lastSettings = s
			settingsChanges++
		},
	})
	defer dApp.Close()

	app := nsgotest.Start(t, dApp.View,
		nsgotest.Size(900, 590),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{ReduceMotion: true}),
	)

	// Open session switcher popover and pick second conversation.
	app.Press("id:session-picker")
	app.Find("id:auto-follow-row")
	convs := prov.Snapshot().Conversations
	if len(convs) > 1 {
		app.Press("id:conv-" + convs[1].ID)
		if lastSettings.AutoFollowActive {
			t.Fatalf("expected manual conversation switch to disable AutoFollowActive")
		}
	}

	// Open settings popover, switch to Dark theme and English language.
	app.Press("id:settings-btn")
	app.Find("id:settings-theme-seg")
	app.Press("id:settings-theme-2")
	if lastSettings.ThemeMode != "dark" {
		t.Fatalf("ThemeMode = %q, want dark", lastSettings.ThemeMode)
	}
	app.Press("id:settings-lang-1")
	if lastSettings.Language != "en" {
		t.Fatalf("Language = %q, want en", lastSettings.Language)
	}
	app.Find("text:Done")
	app.Press("id:settings-done")
	if settingsChanges < 2 {
		t.Fatalf("expected >= 2 settings change callbacks, got %d", settingsChanges)
	}
}

func TestDesktopHistoryView(t *testing.T) {
	prov := mock.New(time.Hour)
	defer prov.Close()

	histOpened := 0
	dApp := desktop.New(prov, desktop.Options{
		ThemeMode:         "light",
		History:           sampleHistory(),
		OnHistoryViewOpen: func() { histOpened++ },
	})
	defer dApp.Close()

	app := nsgotest.Start(t, dApp.View,
		nsgotest.Size(900, 590),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{ReduceMotion: true}),
	)

	app.Press("id:history-nav-btn")
	app.Find("id:history-canvas")
	app.Find("id:hist-kpi-grid")
	app.Find("id:hist-chart-card")
	app.Find("id:hist-model-card")
	app.Find("id:hist-sessions-card")
	if histOpened != 1 {
		t.Fatalf("OnHistoryViewOpen called %d times, want 1", histOpened)
	}

	// Switch chart metric via KPI card & range pill.
	app.Press("id:hkpi-cost")
	app.Find("text:费用走势")
	app.Press("id:hist-range-0")
	app.Press("id:hist-back-btn")
	app.Find("id:main-canvas")
}

func TestDesktopEmptyState(t *testing.T) {
	dApp := desktop.New(nil, desktop.Options{
		ThemeMode: "light",
		History:   sampleHistory(),
	})
	defer dApp.Close()

	app := nsgotest.Start(t, dApp.View,
		nsgotest.Size(900, 590),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{ReduceMotion: true}),
	)

	app.Find("id:live-empty-canvas")
	app.Find("id:live-empty-card")
	app.Find("text:等待本地会话遥测数据…")
	app.Find("id:empty-history-btn")

	// Clicking the Empty State CTA jumps straight into Usage History.
	app.Press("id:empty-history-btn")
	app.Find("id:history-canvas")
}

type staticProvider struct {
	snap model.AppSnapshot
}

func (p *staticProvider) Snapshot() model.AppSnapshot { return p.snap }
func (p *staticProvider) Subscribe() (<-chan model.AppSnapshot, func()) {
	ch := make(chan model.AppSnapshot)
	return ch, func() { close(ch) }
}
func (p *staticProvider) Close() error { return nil }

func TestDesktopKeyboardShortcutsAndCurvePinUnpin(t *testing.T) {
	prov := mock.New(time.Hour)
	defer prov.Close()

	dApp := desktop.New(prov, desktop.Options{
		ThemeMode: "light",
		History:   sampleHistory(),
	})
	defer dApp.Close()

	app := nsgotest.Start(t, dApp.View,
		nsgotest.Size(900, 590),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{ReduceMotion: true}),
	)

	// Y-axis scale ticks exist on the curve chart.
	app.Find("id:curve-y-ticks")
	app.Find("id:curve-y-max")
	app.Find("id:curve-y-mid")

	// Number shortcuts 1/2/3/4 switch KPI metrics.
	app.Key("1")
	app.Find("text:单次费用 · 逐次请求")
	app.Key("2")
	app.Find("text:缓存命中率 · 逐次请求")
	app.Key("3")
	app.Find("text:首字时长 TTFT · 逐次请求")
	app.Key("4")
	app.Find("text:纯吐字速度 · 逐次请求")

	// Stepping to previous request shows clickable "Pinned · Live" reset pill.
	app.Press("id:prev-req-btn")
	app.Find("id:curve-unpin-pill")
	app.Press("id:curve-unpin-pill")
	app.WaitForGone("id:curve-unpin-pill", time.Second)

	// Escape also unpins a pinned curve point.
	app.Press("id:prev-req-btn")
	app.Find("id:curve-unpin-pill")
	app.Key("escape")
	app.WaitForGone("id:curve-unpin-pill", time.Second)

	// 'v' cycles Curve -> List -> Swimlane -> Curve.
	app.Key("v")
	app.Find("id:pane-list")
	app.Key("v")
	app.Find("id:req-swimlane-wrap")
	app.Key("v")
	app.Find("id:pane-curve")

	// 'h' toggles History view, which renders Y-axis ticks and model token counts.
	app.Key("h")
	app.Find("id:history-canvas")
	app.Find("id:hist-y-ticks")
	app.Find("id:hist-model-card >> text:10.2M")

	// Escape returns from History view back to Live monitor.
	app.Key("escape")
	app.Find("id:main-canvas")
}

func TestDesktopPeakWatermarkJumpQuickActionsAndDangerPriority(t *testing.T) {
	now := time.Now()
	subs := []model.AgentNode{
		{ID: "sub-1", Name: "Worker 1", ModelDisplay: "Gemini 4 Flash", ContextUsed: 40_000, ContextLimit: 1_000_000, ContextRatio: 0.04},
		{ID: "sub-2", Name: "Worker 2", ModelDisplay: "Gemini 4 Flash", ContextUsed: 60_000, ContextLimit: 1_000_000, ContextRatio: 0.06},
		{ID: "sub-3", Name: "Worker 3", ModelDisplay: "Gemini 4 Flash", ContextUsed: 80_000, ContextLimit: 1_000_000, ContextRatio: 0.08},
		{ID: "sub-4", Name: "Worker 4", ModelDisplay: "Gemini 4 Flash", ContextUsed: 90_000, ContextLimit: 1_000_000, ContextRatio: 0.09},
		{
			ID: "sub-danger", Name: "Issue #1623 Worker", ModelDisplay: "Gemini 4 Neon (High)",
			ContextUsed: 920_000, ContextLimit: 1_000_000, ContextRatio: 0.92,
			ContextSegments: []model.ContextSegment{
				{Key: model.ContextSegSystem, Tokens: 120_000},
				{Key: model.ContextSegTools, Tokens: 240_000},
				{Key: model.ContextSegToolOutput, Tokens: 360_000},
				{Key: model.ContextSegMessages, Tokens: 200_000},
			},
			Metrics: model.ScopeMetrics{SessionCostUSD: 3.215, TurnCostUSD: 0.412, WeightedDecodeTPS: 142.5, WeightedCacheHitRate: 0.88, AvgTTFT: 450 * time.Millisecond},
		},
	}
	req := model.RequestRecord{
		Seq: 27103, Timestamp: now, AgentID: "sub-danger", AgentName: "Issue #1623 Worker",
		ModelDisplay: "Gemini 4 Neon (High)", InputTokens: 2_300, CacheReadTokens: 25_600, OutputTokens: 1_400,
		CacheHitRate: 0.918, TTFT: 380 * time.Millisecond, DecodeTPS: 158.4, CostUSD: 0.142,
	}
	conv := model.ConversationSnapshot{
		ID:            "conv-prod-like",
		Title:         "并行修复 357 个子代理任务",
		Workspace:     "/Users/dev/Workspace/oss/nsgo-dev/agy-monitor",
		Running:       true,
		ActiveAgentID: "sub-danger",
		Root: model.AgentNode{
			ID: model.RootAgentID, Name: "主 Agent", ModelDisplay: "Gemini 4 Neon (High)",
			ContextUsed: 180_000, ContextLimit: 1_000_000, ContextRatio: 0.18,
			Metrics: model.ScopeMetrics{SessionCostUSD: 1.120, TurnCostUSD: 0.082, WeightedDecodeTPS: 120.0},
		},
		Subagents: subs,
		PeakContext: model.PeakContextInfo{
			AgentID: "sub-danger", AgentName: "Issue #1623 Worker", Used: 920_000, Limit: 1_000_000, Ratio: 0.92,
		},
		TreeMetrics: model.ScopeMetrics{
			SessionCostUSD: 4.335, TurnCostUSD: 0.494, WeightedDecodeTPS: 148.2, WeightedCacheHitRate: 0.91, AvgTTFT: 410 * time.Millisecond,
			LatestRequest: &req,
		},
		SubagentsCostUSD: 3.215,
		Requests:         []model.RequestRecord{req},
	}
	prov := &staticProvider{snap: model.AppSnapshot{
		ActiveConversationID: conv.ID,
		RunningCount:         1,
		Conversations:        []model.ConversationSnapshot{conv},
	}}

	var saved model.Settings
	dApp := desktop.New(prov, desktop.Options{
		ThemeMode:        "light",
		OnSettingsChange: func(s model.Settings) { saved = s },
	})
	defer dApp.Close()

	app := nsgotest.Start(t, dApp.View,
		nsgotest.Size(900, 590),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{ReduceMotion: true}),
	)

	// Active danger subagent is prioritized into Live Swarm Grid AND surfaced in real-time Anomaly Radar.
	app.Find("id:ctx-row-sub-danger")
	app.Find("id:anomaly-radar")
	app.Find("id:anomaly-row-0")
	app.Find("id:kpi-active-peak >> text:92.0%")

	// Production quick actions toggle Dark Glass and AlwaysOnTop.
	app.Press("id:quick-pin-btn")
	if !saved.AlwaysOnTop {
		t.Fatalf("expected AlwaysOnTop=true after pressing quick-pin-btn")
	}
	app.Press("id:quick-theme-btn")
	if saved.ThemeMode != "dark" {
		t.Fatalf("expected ThemeMode=dark after pressing quick-theme-btn, got %q", saved.ThemeMode)
	}

	// Compact Floating HUD mode toggles cleanly from header and expands back.
	app.Press("id:hud-toggle-btn")
	app.Find("id:hud-view")
	app.Find("id:hud-ring-gauge")
	app.Press("id:hud-expand-btn")
	app.WaitForGone("id:hud-view", time.Second)
	app.Find("id:main-canvas")

	// Slide-over Inspector Drawer opens from header, copies request details, and closes via Escape.
	app.Press("id:header-inspect-btn")
	app.Find("id:inspector-drawer")
	app.Press("id:inspector-copy-req")
	app.Find("id:desktop-toast")
	app.Key("escape")
	app.WaitForGone("id:inspector-drawer", time.Second)

	// Clicking the Active Peak telemetry strip cell jumps directly to the 92% active danger subagent!
	app.Press("id:kpi-active-peak")
	app.Find("id:main-header >> text:Issue #1623 Worker")
	app.Find("id:bar-single-sub-danger")
}

func TestDesktopInteractiveEngineV3(t *testing.T) {
	prov := mock.New(time.Hour)
	defer prov.Close()

	dApp := desktop.New(prov, desktop.Options{
		ThemeMode: "light",
	})
	defer dApp.Close()

	app := nsgotest.Start(t, dApp.View,
		nsgotest.Size(960, 620),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{ReduceMotion: true}),
	)

	// Unified Top Command Bar & Live Stream column are mounted; Agents view hosts Active/Live filter pills.
	app.Find("id:flight-topbar")
	app.Find("id:live-stream-col")
	app.Press("id:nav-agents")
	app.Find("id:agents-canvas")
	app.Press("id:filter-active")
	app.Press("id:filter-all")
	app.Press("id:nav-live")

	// Dual-metric overlay toggle mounts the overlay legend & works via button & 'o' shortcut.
	app.Press("id:curve-overlay-btn")
	app.Find("id:curve-overlay-legend")
	app.Key("o")
	app.WaitForGone("id:curve-overlay-legend", time.Second)

	// Swimlane Waterfall view mounts timeline ruler + all agent lanes and opens Inspector Drawer.
	app.Press("id:req-view-2")
	app.Find("id:req-swimlane-wrap")
	app.Find("id:swimlane-ruler")
	app.Find("id:swimlane-lane-root")
	app.Press("id:swimlane-inspect-btn")
	app.Find("id:inspector-drawer")
	app.Press("id:inspector-prev")
	app.Press("id:inspector-next")
	app.Press("id:inspector-close")
	app.WaitForGone("id:inspector-drawer", time.Second)

	// 'w' toggles Swimlane back to Curve; curve inspect button opens drawer too.
	app.Key("w")
	app.Find("id:pane-curve")
	app.Press("id:curve-inspect-btn")
	app.Find("id:inspector-drawer")
	app.Key("escape")
	app.WaitForGone("id:inspector-drawer", time.Second)

	// 'mod+m' enters Compact Floating HUD mode; Escape restores full dashboard.
	app.Key("mod+m")
	app.Find("id:hud-view")
	app.Key("escape")
	app.WaitForGone("id:hud-view", time.Second)
	app.Find("id:main-canvas")
}

func TestDesktopCommandPaletteSearchFilterExportAndDepth(t *testing.T) {
	prov := mock.New(time.Hour)
	defer prov.Close()

	dApp := desktop.New(prov, desktop.Options{
		ThemeMode: "light",
		History:   sampleHistory(),
	})
	defer dApp.Close()

	app := nsgotest.Start(t, dApp.View,
		nsgotest.Size(900, 590),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{ReduceMotion: true}),
	)

	// Single-node Hero radial ring gauge + v5.0 5-cell seamless Hero Telemetry Ribbon are mounted.
	app.Find("id:kpi-cost")
	app.Find("id:kpi-cache")
	app.Find("id:kpi-ttft")
	app.Find("id:kpi-tps")
	app.Find("id:kpi-active-peak")
	app.Press("id:ctx-row-root")
	app.Find("id:hero-ring-gauge")
	app.Press("id:node-combined")

	// Dedicated Agents view hosts full-width search + filter + sort controls.
	app.Press("id:nav-agents")
	app.Find("id:agent-search")
	app.Press("id:sort-cost")
	app.Press("id:sort-ctx")
	app.Press("id:sort-default")
	app.Press("id:filter-warn")
	app.Press("id:filter-all")
	app.Press("id:nav-live")

	// Production quick header: copy Markdown telemetry report -> sets clipboard + shows toast.
	app.Press("id:copy-report-btn")
	app.Find("id:desktop-toast")
	if app.ClipboardChangeCount == 0 {
		t.Fatalf("expected copy-report-btn to write to clipboard")
	}

	// Quick auto-follow capsule toggles AutoFollowActive.
	app.Press("id:quick-follow-btn")
	if dApp.Settings().AutoFollowActive {
		t.Fatalf("expected AutoFollowActive=false after pressing quick-follow-btn")
	}
	app.Press("id:quick-follow-btn")
	if !dApp.Settings().AutoFollowActive {
		t.Fatalf("expected AutoFollowActive=true after pressing quick-follow-btn twice")
	}

	// Spotlight Command Palette opens via header button and closes on Escape.
	app.Press("id:quick-cmd-btn")
	app.Find("id:cmd-palette")
	app.Find("id:cmd-palette-input")
	app.Press("id:cmd-act-history")
	app.Find("id:history-canvas")

	// History view: copy report + toggle model breakdown Cost <-> Tokens.
	app.Press("id:hist-model-sort-tok")
	app.Press("id:hist-model-sort-cost")
	app.Press("id:hist-copy-report-btn")
	app.Find("id:desktop-toast")
	app.Press("id:hist-back-btn")

	// Curve window depth selector (18 / 50 / All) and Request List sort pills.
	app.Press("id:depth-50")
	app.Press("id:depth-all")
	app.Press("id:depth-18")
	app.Press("id:req-view-1")
	app.Press("id:req-sort-cost")
	app.Press("id:req-sort-slow")
	app.Press("id:req-sort-lowcache")
	app.Press("id:req-sort-latest")
}

// TestDesktopSpringAnimationConvergesWithoutReduceMotion verifies that when ReduceMotion is false
// (real desktop runtime), switching between Whole Tree and a subagent actually drives the spring
// animation loop to completion instead of getting cancelled when button/Dynamic scopes dispose.
func TestDesktopSpringAnimationConvergesWithoutReduceMotion(t *testing.T) {
	prov := mock.New(time.Hour)
	defer prov.Close()

	snap := prov.Snapshot()
	conv, ok := snap.FindConversation(snap.ActiveConversationID)
	if !ok || len(conv.Subagents) == 0 {
		t.Fatalf("expected mock conversation with subagents")
	}
	sub := conv.Subagents[0]

	dApp := desktop.New(prov, desktop.Options{ThemeMode: "light"})
	defer dApp.Close()

	app := nsgotest.Start(t, dApp.View,
		nsgotest.Size(900, 590),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{ReduceMotion: false}),
	)

	// Switch from Whole Tree to the first subagent via Swarm Bay tile and verify hero % & KPI session cost converge.
	app.Press("id:ctx-row-" + sub.ID)
	wantPct := fmt.Sprintf("%.1f%%", sub.ContextRatio*100)
	wantCost := fmt.Sprintf("$%.3f", sub.Metrics.SessionCostUSD)
	for i := 0; i < 120; i++ {
		app.Advance(16 * time.Millisecond)
	}
	app.WaitFor("id:hero-context-card >> text:"+wantPct, 3*time.Second)
	app.WaitFor("id:kpi-cost >> text:"+wantCost, 3*time.Second)
}

func itoa(n int) string {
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
