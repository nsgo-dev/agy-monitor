package desktop

import (
	"testing"
	"time"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/i18n"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
)

func TestAnalyticsRoleSquadsBurnRateAndAnomalies(t *testing.T) {
	if got := NormalizeRoleFamily("PR #2906 Rebaser #4"); got != "Rebaser" {
		t.Fatalf("expected Rebaser, got %q", got)
	}
	if got := NormalizeRoleFamily("Issue #1623 Worker"); got != "Worker" {
		t.Fatalf("expected Worker, got %q", got)
	}
	if got := NormalizeRoleFamily("PR #3000 Reviewer #2"); got != "Reviewer" {
		t.Fatalf("expected Reviewer, got %q", got)
	}
	if got := ShortModelChipName("Gemini 4 Neon (High)"); got != "Neon High" {
		t.Fatalf("expected Neon High, got %q", got)
	}
	if got := ShortModelChipName("Gemini 3.5 Flash Lite"); got != "Flash Lite" {
		t.Fatalf("expected Flash Lite, got %q", got)
	}
	if got := ShortModelChipName("Claude 4.5 Sonnet"); got != "Sonnet 4.5" {
		t.Fatalf("expected Sonnet 4.5, got %q", got)
	}

	now := time.Now()
	// Dead historical worker at 99% MUST NOT trigger ActivePeak or AnomalyActiveContext!
	deadWorker := model.AgentNode{
		ID:           "sub-dead",
		Name:         "Issue #1623 Worker",
		ModelDisplay: "Gemini 4 Neon",
		Active:       false,
		ContextUsed:  507_000,
		ContextLimit: 512_000,
		ContextRatio: 0.99,
		Metrics:      model.ScopeMetrics{SessionCostUSD: 14.5},
	}
	activeWorker := model.AgentNode{
		ID:           "sub-live",
		Name:         "PR #3000 Reviewer #2",
		ModelDisplay: "Gemini 4 Flash",
		Active:       true,
		ContextUsed:  120_000,
		ContextLimit: 512_000,
		ContextRatio: 0.23,
		Metrics:      model.ScopeMetrics{SessionCostUSD: 2.5, WeightedDecodeTPS: 420},
	}
	reqs := []model.RequestRecord{
		{
			Seq: 1, Timestamp: now.Add(-40 * time.Minute), AgentID: "sub-dead", AgentName: "Issue #1623 Worker",
			ModelDisplay: "Gemini 4 Neon", InputTokens: 5_000, CacheReadTokens: 200_000, OutputTokens: 1_000,
			TTFT: 2 * time.Second, TotalDuration: 8 * time.Second, DecodeTPS: 166.7, CacheHitRate: 0.975,
			CostUSD: 0.40, CacheSavedUSD: 1.20,
		},
		{
			Seq: 2, Timestamp: now.Add(-3 * time.Minute), AgentID: "sub-live", AgentName: "PR #3000 Reviewer #2",
			ModelDisplay: "Gemini 4 Flash", InputTokens: 30_000, CacheReadTokens: 10_000, OutputTokens: 800,
			TTFT: 12 * time.Second, TotalDuration: 14 * time.Second, DecodeTPS: 400.0, CacheHitRate: 0.25,
			CostUSD: 0.15, CacheSavedUSD: 0.05,
		},
		{
			Seq: 3, Timestamp: now.Add(-1 * time.Minute), AgentID: "sub-live", AgentName: "PR #3000 Reviewer #2",
			ModelDisplay: "Gemini 4 Flash", InputTokens: 1_000, CacheReadTokens: 30_000, OutputTokens: 1_200,
			TTFT: 1 * time.Second, TotalDuration: 3 * time.Second, DecodeTPS: 600.0, CacheHitRate: 0.968,
			CostUSD: 0.05, CacheSavedUSD: 0.25,
		},
	}
	conv := model.ConversationSnapshot{
		ID:            "conv-an",
		Title:         "Parallel PR Review",
		Running:       true,
		ActiveAgentID: "sub-live",
		Root: model.AgentNode{
			ID: model.RootAgentID, Name: "主 Agent", ModelDisplay: "Gemini 4 Neon",
			Active: false, ContextUsed: 90_000, ContextLimit: 512_000, ContextRatio: 0.175,
			Metrics: model.ScopeMetrics{SessionCostUSD: 3.0},
		},
		Subagents: []model.AgentNode{deadWorker, activeWorker},
		Requests:  reqs,
	}
	vm := scopeView{
		isTreeView: true,
		metrics:    model.ScopeMetrics{SessionCostUSD: 20.0},
		requests:   reqs,
	}

	tr := i18n.Get(i18n.LangZH)
	an := ComputeSessionAnalytics(conv, vm, 0.80, &tr)
	if !an.HasActivePeak || an.ActivePeakAgentID != "sub-live" {
		t.Fatalf("expected ActivePeak to be live worker sub-live (0.23), got has=%v id=%q ratio=%.2f",
			an.HasActivePeak, an.ActivePeakAgentID, an.ActivePeakRatio)
	}
	for _, sig := range an.Anomalies {
		if sig.Kind == AnomalyActiveContext {
			t.Fatalf("dead 99%% worker must NOT raise AnomalyActiveContext, got %+v", sig)
		}
	}
	// Verify recent slow TTFT (12s) and cache drop (25% on 40K prompt) WERE detected!
	var sawSlow, sawCache bool
	for _, sig := range an.Anomalies {
		if sig.Kind == AnomalySlowTTFT && sig.ReqSeq == 2 {
			sawSlow = true
		}
		if sig.Kind == AnomalyCacheDrop && sig.ReqSeq == 2 {
			sawCache = true
		}
	}
	if !sawSlow || !sawCache {
		t.Fatalf("expected slow TTFT and cache drop anomalies for seq #2, got %+v", an.Anomalies)
	}
	if !an.BurnActive || an.BurnRatePerHour <= 0 {
		t.Fatalf("expected positive live burn rate, got active=%v rate=%.2f", an.BurnActive, an.BurnRatePerHour)
	}
	if an.CacheSavedUSD < 1.49 || an.CacheSavedUSD > 1.51 {
		t.Fatalf("expected CacheSavedUSD ~= 1.50, got %.4f", an.CacheSavedUSD)
	}
	if len(an.Models) != 2 || an.Models[0].Name != "Gemini 4 Neon" {
		t.Fatalf("expected 2 models sorted by spend desc with Gemini 4 Neon first, got %+v", an.Models)
	}
	if len(an.RoleSquads) != 2 {
		t.Fatalf("expected 2 role squads (Worker & Reviewer), got %+v", an.RoleSquads)
	}
}
