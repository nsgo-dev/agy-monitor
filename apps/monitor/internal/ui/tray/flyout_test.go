package tray_test

import (
	"context"
	"testing"
	"time"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/history"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/metrics"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/mock"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/tray"
	_ "github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

type stubHistory struct {
	res history.QueryResult
}

func (s *stubHistory) Refresh(context.Context) error { return nil }
func (s *stubHistory) Query(r history.Range, _ time.Time) history.QueryResult {
	out := s.res
	out.Range = r
	return out
}
func (s *stubHistory) ConsumptionSince(time.Time) history.PoolConsumption {
	return history.PoolConsumption{}
}
func (s *stubHistory) Close() error { return nil }

func sampleTrayHistory() *stubHistory {
	return &stubHistory{
		res: history.QueryResult{
			Range:           history.Range7D,
			TotalTokens:     12_600_000,
			OutputTokens:    1_320_000,
			InputTokens:     980_000,
			CacheReadTokens: 10_300_000,
			TotalCostUSD:    28.90,
			AvgCostUSD:      4.13,
			CacheSavedUSD:   84.20,
			CacheHitRate:    91.3,
			SessionCount:    19,
			RequestCount:    412,
			Buckets: []history.BucketSummary{
				{Label: "11/26", CacheReadTokens: 1_500_000, InputTokens: 120_000, OutputTokens: 190_000, TotalTokens: 1_810_000, TotalCostUSD: 4.10, CacheHitPct: 92.6},
				{Label: "11/27", CacheReadTokens: 1_900_000, InputTokens: 180_000, OutputTokens: 240_000, TotalTokens: 2_320_000, TotalCostUSD: 5.20, CacheHitPct: 91.3},
				{Label: "11/28", CacheReadTokens: 1_100_000, InputTokens: 110_000, OutputTokens: 150_000, TotalTokens: 1_360_000, TotalCostUSD: 3.15, CacheHitPct: 90.9},
				{Label: "11/29", CacheReadTokens: 2_100_000, InputTokens: 200_000, OutputTokens: 290_000, TotalTokens: 2_590_000, TotalCostUSD: 5.95, CacheHitPct: 91.3},
				{Label: "11/30", CacheReadTokens: 1_400_000, InputTokens: 140_000, OutputTokens: 180_000, TotalTokens: 1_720_000, TotalCostUSD: 3.90, CacheHitPct: 90.9},
				{Label: "12/01", CacheReadTokens: 1_300_000, InputTokens: 130_000, OutputTokens: 150_000, TotalTokens: 1_580_000, TotalCostUSD: 3.70, CacheHitPct: 90.9},
				{Label: "12/02", CacheReadTokens: 1_000_000, InputTokens: 100_000, OutputTokens: 120_000, TotalTokens: 1_220_000, TotalCostUSD: 2.90, CacheHitPct: 90.9},
			},
			TopSessions: []history.SessionSummary{
				{ConvID: "conv-1", Title: "NSGo 重构验收", PrimaryPool: metrics.PoolGemini, TotalTokens: 4_800_000, CostUSD: 11.40},
				{ConvID: "conv-2", Title: "Liquid Glass 调优", PrimaryPool: metrics.PoolClaudeGPT, TotalTokens: 3_100_000, CostUSD: 8.60},
			},
		},
	}
}

func TestTrayFlyoutAllTabsAndHistory(t *testing.T) {
	prov := mock.New(time.Hour)
	defer prov.Close()

	var focusedConv, focusedAgent string
	var openedDesktop bool

	ctl := tray.New(tray.Options{
		Provider: prov,
		History:  sampleTrayHistory(),
		Callbacks: tray.Callbacks{
			OnOpenDesktop: func() { openedDesktop = true },
			OnFocusAgent: func(c, a string) {
				focusedConv = c
				focusedAgent = a
			},
		},
	})
	defer ctl.Close()

	app := nsgotest.Start(t, ctl.FlyoutView,
		nsgotest.Size(336, 512),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{ReduceMotion: true}),
	)

	// Overview tab renders brand emblem, heroes, dot-matrix, context window, live metrics.
	app.Find("id:tray-shell")
	app.Find("id:tray-brand-emblem")
	app.Find("id:tray-quick-theme")
	app.Find("id:tray-seg")
	app.Find("id:dot-matrix")
	app.Find("text:实时概览")
	app.Find("id:ov-cache")

	// Perf tab + click latest recent request row focuses agent in desktop.
	app.Press("id:tab-1")
	app.Find("text:速率与缓存")
	app.Find("id:perf-last-hit")
	snap := prov.Snapshot()
	if conv, ok := snap.FindConversation(snap.ActiveConversationID); ok && len(conv.Requests) > 0 {
		latest := conv.Requests[len(conv.Requests)-1]
		app.Press("id:recent-" + itoaTray(latest.Seq))
		if focusedConv == "" || focusedAgent != latest.AgentID {
			t.Fatalf("after clicking recent req: OnFocusAgent = (%q, %q), want agent %q", focusedConv, focusedAgent, latest.AgentID)
		}
		focusedConv, focusedAgent = "", ""
	}

	// Agents tab + click root agent row.
	app.Press("id:tab-2")
	app.Find("text:父子 Agent 树")
	app.Find("id:agent-split-track")
	app.Press("id:agent-row-root")
	if focusedConv == "" || focusedAgent != model.RootAgentID {
		t.Fatalf("OnFocusAgent = (%q, %q), want non-empty conv and root", focusedConv, focusedAgent)
	}

	// History view + clickable Token / Cost hero toggle.
	app.Press("id:tray-history-nav")
	app.Find("id:tray-hist-seg")
	app.Find("id:tray-hist-heroes")
	app.Find("id:th-legend-tok")
	app.Press("id:tray-hist-hero-cost")
	app.Find("id:th-legend-cost")
	app.Press("id:tray-hist-hero-tok")
	app.Find("id:th-legend-tok")
	app.Find("id:tray-hist-bars")
	app.Find("id:tray-hist-top")
	app.Press("id:hrng-0")
	app.Press("id:tray-hist-back")
	app.Find("id:tray-seg")

	// Open Desktop button.
	app.Press("id:open-desktop-btn")
	if !openedDesktop {
		t.Fatalf("expected OnOpenDesktop callback")
	}
}

func TestTrayFlyoutPopoversAndSettings(t *testing.T) {
	prov := mock.New(time.Hour)
	defer prov.Close()

	var latest model.Settings
	ctl := tray.New(tray.Options{
		Provider: prov,
		Callbacks: tray.Callbacks{
			OnSettingsChange: func(s model.Settings) { latest = s },
		},
	})
	defer ctl.Close()

	app := nsgotest.Start(t, ctl.FlyoutView,
		nsgotest.Size(336, 512),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{ReduceMotion: true}),
	)

	// Conversation switcher popover.
	app.Press("id:conv-switcher")
	app.Find("id:pop-autofollow")
	convs := prov.Snapshot().Conversations
	if len(convs) > 1 {
		app.Press("id:conv-item-" + convs[1].ID)
		if latest.AutoFollowActive {
			t.Fatalf("expected AutoFollowActive to become false after manual select")
		}
	}

	// Settings popover.
	app.Press("id:settings-gear-btn")
	app.Find("id:settings-done")
	app.Press("id:theme-dark")
	if latest.ThemeMode != "dark" {
		t.Fatalf("ThemeMode = %q, want dark", latest.ThemeMode)
	}
	app.Press("id:lang-en")
	if latest.Language != "en" {
		t.Fatalf("Language = %q, want en", latest.Language)
	}
	app.Find("text:Done")
	app.Press("id:settings-done")
}

// TestTraySpringAnimationConvergesWithoutReduceMotion verifies that switching tabs on the
// tray flyout with ReduceMotion=false drives the spring animation loop to completion.
func TestTraySpringAnimationConvergesWithoutReduceMotion(t *testing.T) {
	prov := mock.New(time.Hour)
	defer prov.Close()

	snap := prov.Snapshot()
	conv, ok := snap.FindConversation(snap.ActiveConversationID)
	if !ok {
		t.Fatalf("expected active mock conversation")
	}

	ctl := tray.New(tray.Options{Provider: prov})
	defer ctl.Close()

	app := nsgotest.Start(t, ctl.FlyoutView,
		nsgotest.Size(336, 512),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Environment(core.Environment{ReduceMotion: false}),
	)

	// Switch to Agents tab and assert root & subagent hero costs converge cleanly.
	app.Press("id:tab-2")
	for i := 0; i < 120; i++ {
		app.Advance(16 * time.Millisecond)
	}
	app.WaitFor("id:tray-heroes >> text:"+tray.FormatUSD(conv.Root.Metrics.SessionCostUSD), 3*time.Second)
	app.WaitFor("id:tray-heroes >> text:"+tray.FormatUSD(conv.SubagentsCostUSD), 3*time.Second)
}

func itoaTray(n int) string {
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
