package desktop

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/history"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
)

// formatLiveReportMarkdown builds a crisp Markdown summary of the current conversation / scope
// suitable for pasting into PRs, Slack, or incident notes.
func (a *App) formatLiveReportMarkdown(conv model.ConversationSnapshot, vm scopeView) string {
	tr := a.tr()
	var b strings.Builder
	scopeTitle := tr.WholeTree
	if !vm.isTreeView {
		scopeTitle = tr.AgentName(vm.activeAgent.ID, vm.activeAgent.Name)
	}
	fmt.Fprintf(&b, "## Antigravity Monitor — %s (%s)\n", conv.Title, scopeTitle)
	if ws := theme.ShortWorkspacePath(conv.Workspace); ws != "" {
		fmt.Fprintf(&b, "- Workspace: `%s`\n", ws)
	}
	fmt.Fprintf(&b, "- Cost: Turn %s · Session %s (Main %s / Sub %s)\n",
		theme.FormatUSD(vm.metrics.TurnCostUSD),
		theme.FormatUSD(conv.TreeMetrics.SessionCostUSD),
		theme.FormatUSD(conv.Root.Metrics.SessionCostUSD),
		theme.FormatUSD(conv.SubagentsCostUSD),
	)
	fmt.Fprintf(&b, "- Context Peak: %s (%s · %s / %s)\n",
		theme.FormatPct(conv.PeakContext.Ratio*100),
		tr.AgentName(conv.PeakContext.AgentID, conv.PeakContext.AgentName),
		theme.FormatTokensK(conv.PeakContext.Used),
		theme.FormatTokensK(conv.PeakContext.Limit),
	)
	fmt.Fprintf(&b, "- Performance: Cache Hit %s · Avg TTFT %s · Decode %s t/s · Agents %d\n",
		theme.FormatPct(vm.metrics.WeightedCacheHitRate*100),
		theme.FormatSec(vm.metrics.AvgTTFT.Seconds()),
		theme.FormatTPS(vm.metrics.WeightedDecodeTPS),
		1+len(conv.Subagents),
	)
	return b.String()
}

// formatHistoryReportMarkdown builds a crisp Markdown summary of the active Usage History range.
func (a *App) formatHistoryReportMarkdown(res history.QueryResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Antigravity Monitor — Usage History (%s)\n", string(res.Range))
	fmt.Fprintf(&b, "- Total Tokens: %s (Output %s)\n",
		theme.FormatCompactTokens(res.TotalTokens),
		theme.FormatCompactTokens(res.OutputTokens),
	)
	fmt.Fprintf(&b, "- Total Cost: %s (Avg %s) · Cache Saved %s (Hit %s)\n",
		theme.FormatUSD2(res.TotalCostUSD),
		theme.FormatUSD2(res.AvgCostUSD),
		theme.FormatUSD2(res.CacheSavedUSD),
		theme.FormatPct(res.CacheHitRate),
	)
	fmt.Fprintf(&b, "- Sessions: %s · Requests: %s\n",
		theme.FormatIntCommas(res.SessionCount),
		theme.FormatIntCommas(res.RequestCount),
	)
	if len(res.ByModel) > 0 {
		b.WriteString("\n### Models\n")
		for i, m := range res.ByModel {
			if i >= 5 {
				break
			}
			fmt.Fprintf(&b, "- %s: %.0f%% · %s · %s\n",
				m.Name, m.Share, theme.FormatCompactTokens(m.Tokens), theme.FormatUSD2(m.CostUSD))
		}
	}
	return b.String()
}

func (a *App) copyLiveReport(cx *core.Scope) {
	conv, vm, ok := a.currentScopeView()
	if !ok {
		return
	}
	cx.SetClipboard(a.formatLiveReportMarkdown(conv, vm))
	a.showToast(a.tr().ToastCopiedReport)
}

func (a *App) copyHistoryReport(cx *core.Scope) {
	res := a.queryHistory(cx)
	cx.SetClipboard(a.formatHistoryReportMarkdown(res))
	a.showToast(a.tr().ToastCopiedHistory)
}

func (a *App) formatRequestReportMarkdown(conv model.ConversationSnapshot, req model.RequestRecord) string {
	tr := a.tr()
	agName := req.AgentName
	if agName == "" {
		if ag, ok := conv.FindAgent(req.AgentID); ok {
			agName = tr.AgentName(ag.ID, ag.Name)
		} else {
			agName = tr.MainAgent
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "### Request #%d — %s (%s)\n", req.Seq, agName, conv.Title)
	if req.ModelDisplay != "" {
		fmt.Fprintf(&b, "- Model: `%s`\n", req.ModelDisplay)
	}
	fmt.Fprintf(&b, "- Tokens: Input %s · Cache %s · Output %s (Hit %s)\n",
		theme.FormatTokensK(req.InputTokens),
		theme.FormatTokensK(req.CacheReadTokens),
		theme.FormatTokensK(req.OutputTokens),
		theme.FormatPct(req.CacheHitRate*100),
	)
	decodeSec := (req.TotalDuration - req.TTFT).Seconds()
	if decodeSec < 0 {
		decodeSec = 0
	}
	fmt.Fprintf(&b, "- Latency: TTFT %s · Decode %s · Total %s · Speed %s t/s\n",
		theme.FormatSec(req.TTFT.Seconds()),
		theme.FormatSec(decodeSec),
		theme.FormatSec(req.TotalDuration.Seconds()),
		theme.FormatTPS(req.DecodeTPS),
	)
	fmt.Fprintf(&b, "- Cost: %s (Cache Saved %s)\n", theme.FormatUSD(req.CostUSD), theme.FormatUSD(req.CacheSavedUSD))
	return b.String()
}

func (a *App) copyRequestReport(cx *core.Scope, req model.RequestRecord) {
	conv, ok := a.currentConversation()
	if !ok {
		return
	}
	cx.SetClipboard(a.formatRequestReportMarkdown(conv, req))
	a.showToast(a.tr().ToastCopiedReq)
}

func (a *App) formatAgentReportMarkdown(conv model.ConversationSnapshot, ag model.AgentNode) string {
	tr := a.tr()
	reqCount := 0
	for _, r := range conv.Requests {
		if r.AgentID == ag.ID {
			reqCount++
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "### Agent — %s (%s)\n", tr.AgentName(ag.ID, ag.Name), conv.Title)
	if ag.ModelDisplay != "" {
		fmt.Fprintf(&b, "- Model: `%s`\n", ag.ModelDisplay)
	}
	fmt.Fprintf(&b, "- Context: %s / %s (%s)\n",
		theme.FormatTokensK(ag.ContextUsed),
		theme.FormatTokensK(ag.ContextLimit),
		theme.FormatPct(ag.ContextRatio*100),
	)
	fmt.Fprintf(&b, "- Cost: Turn %s · Session %s · Requests %d\n",
		theme.FormatUSD(ag.Metrics.TurnCostUSD),
		theme.FormatUSD(ag.Metrics.SessionCostUSD),
		reqCount,
	)
	fmt.Fprintf(&b, "- Performance: Cache Hit %s · Avg TTFT %s · Decode %s t/s\n",
		theme.FormatPct(ag.Metrics.WeightedCacheHitRate*100),
		theme.FormatSec(ag.Metrics.AvgTTFT.Seconds()),
		theme.FormatTPS(ag.Metrics.WeightedDecodeTPS),
	)
	return b.String()
}

func (a *App) copyAgentReport(cx *core.Scope, agID string) {
	conv, ok := a.currentConversation()
	if !ok {
		return
	}
	ag, found := conv.FindAgent(agID)
	if !found {
		return
	}
	cx.SetClipboard(a.formatAgentReportMarkdown(conv, ag))
	a.showToast(a.tr().ToastCopiedAgent)
}
