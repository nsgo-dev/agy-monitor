package desktop

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/i18n"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/ui/theme"
	"github.com/nsgo-dev/nsgo/core"
)

// AnomalySeverity indicates the urgency of a live diagnostic signal.
type AnomalySeverity int

const (
	AnomalyInfo AnomalySeverity = iota
	AnomalyWarn
	AnomalyCritical
)

// AnomalyKind classifies actionable runtime issues surfaced by the Anomaly Radar.
type AnomalyKind string

const (
	AnomalyActiveContext AnomalyKind = "active_ctx"
	AnomalyCacheDrop     AnomalyKind = "cache_drop"
	AnomalySlowTTFT      AnomalyKind = "slow_ttft"
	AnomalyCostSpike     AnomalyKind = "cost_spike"
)

// AnomalySignal represents a single actionable live issue (never stale dead-worker noise).
type AnomalySignal struct {
	Kind      AnomalyKind
	Severity  AnomalySeverity
	Title     string
	Detail    string
	AgentID   string
	ReqSeq    int
	MetricVal string
}

// ModelAttribution aggregates live session telemetry for a single model.
type ModelAttribution struct {
	Name           string
	RequestCount   int
	CostUSD        float64
	CostShare      float64
	CacheSavedUSD  float64
	AvgCacheHitPct float64
	AvgTTFT        time.Duration
	WeightedTPS    float64
	TotalTokens    int64
	InputTokens    int64
	CacheTokens    int64
	OutputTokens   int64
}

// RoleSquad aggregates subagents sharing a normalized role family (e.g. "Rebaser", "Reviewer", "Worker").
type RoleSquad struct {
	RoleName        string
	TotalCount      int
	ActiveCount     int
	WarnCount       int
	TotalCostUSD    float64
	AvgTPS          float64
	PeakContext     float64
	LatestTimestamp time.Time
	Agents          []model.AgentNode
}

// SessionAnalytics holds derived real-time intelligence for the v4.0 Mission Control views.
type SessionAnalytics struct {
	TotalCostUSD        float64
	CacheSavedUSD       float64
	BurnRatePerHour     float64
	BurnWindowReqs      int
	BurnActive          bool
	ActiveCount         int
	ActiveWarnCount     int
	HistWarnCount       int
	ActivePeakRatio     float64
	ActivePeakAgentID   string
	ActivePeakAgentName string
	HasActivePeak       bool
	ActiveFleet         []model.AgentNode
	RecentFleet         []model.AgentNode
	Anomalies           []AnomalySignal
	Models              []ModelAttribution
	RoleSquads          []RoleSquad
	AvgTTFT             time.Duration
	AvgTotalDur         time.Duration
	TTFTShare           float64
	TopExpensiveReqs    []model.RequestRecord
	TopSlowReqs         []model.RequestRecord
	TopLowCacheReqs     []model.RequestRecord
}

// NormalizeRoleFamily collapses numbered swarm worker labels into clean role families
// (e.g., "PR #2906 Rebaser #4" -> "Rebaser", "Issue #1623 Worker" -> "Worker").
func NormalizeRoleFamily(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "Subagent"
	}
	// Strip trailing instance numbers like " #2", " #14".
	if idx := strings.LastIndex(s, " #"); idx > 0 {
		tail := strings.TrimSpace(s[idx+2:])
		if isAllDigits(tail) {
			s = strings.TrimSpace(s[:idx])
		}
	}
	// Strip leading ticket prefixes like "PR #2906 ", "Issue #1623 ", "Task #12 ".
	fields := strings.Fields(s)
	if len(fields) >= 3 && strings.HasPrefix(fields[1], "#") && isAllDigits(fields[1][1:]) {
		prefix := strings.ToLower(fields[0])
		if prefix == "pr" || prefix == "issue" || prefix == "task" || prefix == "bug" || prefix == "fix" || prefix == "ticket" {
			rest := strings.Join(fields[2:], " ")
			if rest != "" {
				s = rest
			}
		}
	} else if len(fields) >= 2 && strings.HasPrefix(fields[0], "#") && isAllDigits(fields[0][1:]) {
		rest := strings.Join(fields[1:], " ")
		if rest != "" {
			s = rest
		}
	}
	return s
}

// ShortModelChipName produces a compact, zero-truncation label for Flight Deck
// model filter chips (e.g. "Gemini 4 Neon (High)" -> "Neon High",
// "Gemini 3.5 Flash Lite" -> "Flash Lite", "Claude 4.5 Sonnet" -> "Sonnet 4.5").
func ShortModelChipName(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "Model"
	}
	// Flatten parenthesized effort tags: "Gemini 4 Neon (High)" -> "Gemini 4 Neon High".
	s = strings.ReplaceAll(s, "(", "")
	s = strings.ReplaceAll(s, ")", "")
	fields := strings.Fields(s)
	if len(fields) >= 3 {
		head := strings.ToLower(fields[0])
		if (head == "gemini" || head == "claude" || head == "gpt" || head == "openai") && (fields[1][0] >= '0' && fields[1][0] <= '9') {
			// "Claude 4.5 Sonnet" -> "Sonnet 4.5" when 3 tokens and family is Sonnet/Opus/Haiku
			if head == "claude" && len(fields) == 3 {
				return fields[2] + " " + fields[1]
			}
			// "Gemini 4 Neon High" -> "Neon High"; "Gemini 3.5 Flash Lite" -> "Flash Lite"
			return strings.Join(fields[2:], " ")
		}
	}
	return theme.ShortName(strings.Join(fields, " "), 16)
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// ModelAccentColor returns a stable semantic accent color for a model name.
func ModelAccentColor(pal theme.Palette, modelName string) core.Color {
	low := strings.ToLower(modelName)
	switch {
	case strings.Contains(low, "flash") || strings.Contains(low, "haiku") || strings.Contains(low, "mini"):
		return pal.Green
	case strings.Contains(low, "claude") || strings.Contains(low, "opus") || strings.Contains(low, "sonnet") || strings.Contains(low, "fable"):
		return pal.Indigo
	case strings.Contains(low, "gpt") || strings.Contains(low, "codex") || strings.Contains(low, "o3") || strings.Contains(low, "o4"):
		return pal.Amber
	case strings.Contains(low, "gemini") || strings.Contains(low, "neon") || strings.Contains(low, "pro"):
		return pal.Accent
	default:
		// Deterministic hash fallback across the 4 palette accents.
		var h uint32
		for i := 0; i < len(low); i++ {
			h = h*31 + uint32(low[i])
		}
		switch h % 4 {
		case 0:
			return pal.Accent
		case 1:
			return pal.Indigo
		case 2:
			return pal.Green
		default:
			return pal.Amber
		}
	}
}

// ComputeSessionAnalytics derives live Mission Control metrics for conv (within vm scope).
func ComputeSessionAnalytics(conv model.ConversationSnapshot, vm scopeView, warnThreshold float64, tr *i18n.Strings) SessionAnalytics {
	var out SessionAnalytics
	out.TotalCostUSD = vm.metrics.SessionCostUSD

	if warnThreshold <= 0 {
		warnThreshold = 0.80
	}

	// 1. Fleet classification: separate actively running agents from finished/historical ones.
	allAgents := make([]model.AgentNode, 0, 1+len(conv.Subagents))
	allAgents = append(allAgents, conv.Root)
	allAgents = append(allAgents, conv.Subagents...)

	for _, ag := range allAgents {
		isActive := ag.Active || (conv.Running && ag.ID == conv.ActiveAgentID)
		if isActive {
			out.ActiveCount++
			out.ActiveFleet = append(out.ActiveFleet, ag)
			if !out.HasActivePeak || ag.ContextRatio > out.ActivePeakRatio {
				out.HasActivePeak = true
				out.ActivePeakRatio = ag.ContextRatio
				out.ActivePeakAgentID = ag.ID
				out.ActivePeakAgentName = tr.AgentName(ag.ID, ag.Name)
			}
			if ag.ContextRatio >= warnThreshold {
				out.ActiveWarnCount++
			}
		} else if ag.ContextRatio >= warnThreshold {
			out.HistWarnCount++
		}
	}

	// Order ActiveFleet: highest context / latest timestamp first (keeping Root pinned at top if active).
	sort.SliceStable(out.ActiveFleet, func(i, j int) bool {
		if out.ActiveFleet[i].ID == conv.Root.ID {
			return true
		}
		if out.ActiveFleet[j].ID == conv.Root.ID {
			return false
		}
		ti := agentLatestTS(out.ActiveFleet[i])
		tj := agentLatestTS(out.ActiveFleet[j])
		if !ti.Equal(tj) {
			return ti.After(tj)
		}
		return out.ActiveFleet[i].ContextRatio > out.ActiveFleet[j].ContextRatio
	})

	// Build RecentFleet fallback (top agents by recency, Root first).
	recent := make([]model.AgentNode, len(allAgents))
	copy(recent, allAgents)
	sort.SliceStable(recent, func(i, j int) bool {
		if recent[i].ID == conv.Root.ID {
			return true
		}
		if recent[j].ID == conv.Root.ID {
			return false
		}
		ti := agentLatestTS(recent[i])
		tj := agentLatestTS(recent[j])
		if !ti.Equal(tj) {
			return ti.After(tj)
		}
		return recent[i].Metrics.SessionCostUSD > recent[j].Metrics.SessionCostUSD
	})
	if len(recent) > 6 {
		recent = recent[:6]
	}
	out.RecentFleet = recent

	// 2. Role Squad aggregation across subagents.
	if len(conv.Subagents) > 0 {
		squadMap := make(map[string]*RoleSquad, 12)
		tpsSum := make(map[string]float64, 12)
		tpsCnt := make(map[string]int, 12)
		for _, sub := range conv.Subagents {
			role := NormalizeRoleFamily(sub.Name)
			sq := squadMap[role]
			if sq == nil {
				sq = &RoleSquad{RoleName: role}
				squadMap[role] = sq
			}
			sq.TotalCount++
			sq.TotalCostUSD += sub.Metrics.SessionCostUSD
			if sub.Active || (conv.Running && sub.ID == conv.ActiveAgentID) {
				sq.ActiveCount++
			}
			if sub.ContextRatio >= warnThreshold {
				sq.WarnCount++
			}
			if sub.ContextRatio > sq.PeakContext {
				sq.PeakContext = sub.ContextRatio
			}
			if ts := agentLatestTS(sub); ts.After(sq.LatestTimestamp) {
				sq.LatestTimestamp = ts
			}
			if sub.Metrics.WeightedDecodeTPS > 0 {
				tpsSum[role] += sub.Metrics.WeightedDecodeTPS
				tpsCnt[role]++
			}
			sq.Agents = append(sq.Agents, sub)
		}
		out.RoleSquads = make([]RoleSquad, 0, len(squadMap))
		for role, sq := range squadMap {
			if c := tpsCnt[role]; c > 0 {
				sq.AvgTPS = tpsSum[role] / float64(c)
			}
			// Sort agents inside squad: active first, then cost desc.
			sort.SliceStable(sq.Agents, func(i, j int) bool {
				ai := sq.Agents[i].Active || (conv.Running && sq.Agents[i].ID == conv.ActiveAgentID)
				aj := sq.Agents[j].Active || (conv.Running && sq.Agents[j].ID == conv.ActiveAgentID)
				if ai != aj {
					return ai
				}
				return sq.Agents[i].Metrics.SessionCostUSD > sq.Agents[j].Metrics.SessionCostUSD
			})
			out.RoleSquads = append(out.RoleSquads, *sq)
		}
		sort.SliceStable(out.RoleSquads, func(i, j int) bool {
			if (out.RoleSquads[i].ActiveCount > 0) != (out.RoleSquads[j].ActiveCount > 0) {
				return out.RoleSquads[i].ActiveCount > 0
			}
			if out.RoleSquads[i].TotalCostUSD != out.RoleSquads[j].TotalCostUSD {
				return out.RoleSquads[i].TotalCostUSD > out.RoleSquads[j].TotalCostUSD
			}
			return out.RoleSquads[i].TotalCount > out.RoleSquads[j].TotalCount
		})
	}

	// 3. Per-request pass: cache saved, burn rate, latency split, model attribution, anomalies.
	reqs := vm.requests
	if len(reqs) == 0 {
		return out
	}

	type modelAcc struct {
		name         string
		count        int
		cost         float64
		saved        float64
		inTok        int64
		cacheTok     int64
		outTok       int64
		ttftSum      time.Duration
		ttftCnt      int
		tpsOutTok    float64
		tpsDecodeSec float64
	}
	modelMap := make(map[string]*modelAcc, 6)

	var (
		totalTTFT     time.Duration
		ttftCount     int
		totalDur      time.Duration
		durCount      int
		latestReqTime time.Time
	)
	for _, r := range reqs {
		out.CacheSavedUSD += r.CacheSavedUSD
		if r.Timestamp.After(latestReqTime) {
			latestReqTime = r.Timestamp
		}
		if r.TTFT > 0 {
			totalTTFT += r.TTFT
			ttftCount++
		}
		dur := r.TotalDuration
		if dur < r.TTFT {
			dur = r.TTFT
		}
		if dur > 0 {
			totalDur += dur
			durCount++
		}

		mName := strings.TrimSpace(r.ModelDisplay)
		if mName == "" {
			mName = strings.TrimSpace(r.ModelSlug)
		}
		if mName == "" {
			mName = "Unknown"
		}
		ma := modelMap[mName]
		if ma == nil {
			ma = &modelAcc{name: mName}
			modelMap[mName] = ma
		}
		ma.count++
		ma.cost += r.CostUSD
		ma.saved += r.CacheSavedUSD
		ma.inTok += r.InputTokens
		ma.cacheTok += r.CacheReadTokens
		ma.outTok += r.OutputTokens
		if r.TTFT > 0 {
			ma.ttftSum += r.TTFT
			ma.ttftCnt++
		}
		if r.DecodeTPS > 0 && r.OutputTokens > 0 {
			ma.tpsOutTok += float64(r.OutputTokens)
			ma.tpsDecodeSec += float64(r.OutputTokens) / r.DecodeTPS
		}
	}

	if ttftCount > 0 {
		out.AvgTTFT = totalTTFT / time.Duration(ttftCount)
	}
	if durCount > 0 {
		out.AvgTotalDur = totalDur / time.Duration(durCount)
	}
	if out.AvgTotalDur > 0 && out.AvgTTFT > 0 {
		out.TTFTShare = math.Min(1.0, float64(out.AvgTTFT)/float64(out.AvgTotalDur))
	}

	// Trailing 10-minute burn rate anchored at latestReqTime.
	if !latestReqTime.IsZero() {
		const burnWindow = 10 * time.Minute
		cutoff := latestReqTime.Add(-burnWindow)
		var winCost float64
		var earliest time.Time
		for i := len(reqs) - 1; i >= 0; i-- {
			r := reqs[i]
			if r.Timestamp.IsZero() {
				continue
			}
			if r.Timestamp.Before(cutoff) {
				break
			}
			winCost += r.CostUSD
			out.BurnWindowReqs++
			if earliest.IsZero() || r.Timestamp.Before(earliest) {
				earliest = r.Timestamp
			}
		}
		if out.BurnWindowReqs > 0 && winCost > 0 {
			span := latestReqTime.Sub(earliest)
			if span < time.Minute {
				span = time.Minute
			}
			out.BurnRatePerHour = winCost * (float64(time.Hour) / float64(span))
			out.BurnActive = conv.Running || time.Since(latestReqTime) <= 15*time.Minute
		}
	}

	// Finalize ModelAttribution list sorted by CostUSD DESC.
	out.Models = make([]ModelAttribution, 0, len(modelMap))
	for _, ma := range modelMap {
		share := 0.0
		if out.TotalCostUSD > 0 {
			share = ma.cost / out.TotalCostUSD
		}
		hitPct := 0.0
		if denom := ma.inTok + ma.cacheTok; denom > 0 {
			hitPct = (float64(ma.cacheTok) / float64(denom)) * 100
		}
		var avgTTFT time.Duration
		if ma.ttftCnt > 0 {
			avgTTFT = ma.ttftSum / time.Duration(ma.ttftCnt)
		}
		var wtps float64
		if ma.tpsDecodeSec > 0 {
			wtps = ma.tpsOutTok / ma.tpsDecodeSec
		}
		out.Models = append(out.Models, ModelAttribution{
			Name:           ma.name,
			RequestCount:   ma.count,
			CostUSD:        ma.cost,
			CostShare:      share,
			CacheSavedUSD:  ma.saved,
			AvgCacheHitPct: hitPct,
			AvgTTFT:        avgTTFT,
			WeightedTPS:    wtps,
			TotalTokens:    ma.inTok + ma.cacheTok + ma.outTok,
			InputTokens:    ma.inTok,
			CacheTokens:    ma.cacheTok,
			OutputTokens:   ma.outTok,
		})
	}
	sort.SliceStable(out.Models, func(i, j int) bool {
		if out.Models[i].CostUSD != out.Models[j].CostUSD {
			return out.Models[i].CostUSD > out.Models[j].CostUSD
		}
		return out.Models[i].RequestCount > out.Models[j].RequestCount
	})

	// 4. Real Actionable Anomaly Radar (zero dead-worker noise!).
	// 4a. Active agent exceeding context warning threshold.
	for _, ag := range out.ActiveFleet {
		if ag.ContextRatio >= warnThreshold {
			out.Anomalies = append(out.Anomalies, AnomalySignal{
				Kind:      AnomalyActiveContext,
				Severity:  AnomalyCritical,
				Title:     tr.AnomalyActiveCtxTitle,
				Detail:    tr.AgentName(ag.ID, ag.Name),
				AgentID:   ag.ID,
				MetricVal: fmt.Sprintf("%.0f%%", ag.ContextRatio*100),
			})
			break
		}
	}

	// Scan the most recent 24 requests for acute performance / cache / cost anomalies.
	recentStart := len(reqs) - 24
	if recentStart < 0 {
		recentStart = 0
	}
	var (
		worstCacheDrop *model.RequestRecord
		worstSlowTTFT  *model.RequestRecord
		worstCostSpike *model.RequestRecord
	)
	avgReqCost := out.TotalCostUSD / float64(len(reqs))
	for i := recentStart; i < len(reqs); i++ {
		r := reqs[i]
		promptToks := r.InputTokens + r.CacheReadTokens
		if promptToks >= 20000 && r.CacheHitRate < 0.50 {
			if worstCacheDrop == nil || r.CacheHitRate < worstCacheDrop.CacheHitRate {
				rc := r
				worstCacheDrop = &rc
			}
		}
		if r.TTFT >= 10*time.Second {
			if worstSlowTTFT == nil || r.TTFT > worstSlowTTFT.TTFT {
				rc := r
				worstSlowTTFT = &rc
			}
		}
		if r.CostUSD >= 0.50 && (avgReqCost <= 0 || r.CostUSD >= avgReqCost*3.5) {
			if worstCostSpike == nil || r.CostUSD > worstCostSpike.CostUSD {
				rc := r
				worstCostSpike = &rc
			}
		}
	}
	if worstCacheDrop != nil {
		agName := tr.AgentName(worstCacheDrop.AgentID, worstCacheDrop.AgentName)
		out.Anomalies = append(out.Anomalies, AnomalySignal{
			Kind:      AnomalyCacheDrop,
			Severity:  AnomalyWarn,
			Title:     tr.AnomalyCacheDropTitle,
			Detail:    fmt.Sprintf("#%d · %s", worstCacheDrop.Seq, agName),
			AgentID:   worstCacheDrop.AgentID,
			ReqSeq:    worstCacheDrop.Seq,
			MetricVal: fmt.Sprintf("%.0f%%", worstCacheDrop.CacheHitRate*100),
		})
	}
	if worstSlowTTFT != nil {
		agName := tr.AgentName(worstSlowTTFT.AgentID, worstSlowTTFT.AgentName)
		out.Anomalies = append(out.Anomalies, AnomalySignal{
			Kind:      AnomalySlowTTFT,
			Severity:  AnomalyWarn,
			Title:     tr.AnomalySlowTTFTTitle,
			Detail:    fmt.Sprintf("#%d · %s", worstSlowTTFT.Seq, agName),
			AgentID:   worstSlowTTFT.AgentID,
			ReqSeq:    worstSlowTTFT.Seq,
			MetricVal: theme.FormatSec(worstSlowTTFT.TTFT.Seconds()),
		})
	}
	if worstCostSpike != nil && len(out.Anomalies) < 3 {
		agName := tr.AgentName(worstCostSpike.AgentID, worstCostSpike.AgentName)
		out.Anomalies = append(out.Anomalies, AnomalySignal{
			Kind:      AnomalyCostSpike,
			Severity:  AnomalyInfo,
			Title:     tr.AnomalyCostSpikeTitle,
			Detail:    fmt.Sprintf("#%d · %s", worstCostSpike.Seq, agName),
			AgentID:   worstCostSpike.AgentID,
			ReqSeq:    worstCostSpike.Seq,
			MetricVal: theme.FormatUSD(worstCostSpike.CostUSD),
		})
	}

	// 5. Notable requests (top 8 expensive / slowest / lowest cache) from trailing 200 requests
	// so even 40,000-request sessions compute instantaneously (<0.2ms).
	sampleStart := len(reqs) - 200
	if sampleStart < 0 {
		sampleStart = 0
	}
	sample := reqs[sampleStart:]
	out.TopExpensiveReqs = topNRequests(sample, 8, func(a, b model.RequestRecord) bool {
		return a.CostUSD > b.CostUSD
	})
	out.TopSlowReqs = topNRequests(sample, 8, func(a, b model.RequestRecord) bool {
		return a.TTFT > b.TTFT
	})
	// Low cache: prioritize meaningful prompt sizes (>=4K tokens) with low hit rate.
	var lowCachePool []model.RequestRecord
	for _, r := range sample {
		if r.InputTokens+r.CacheReadTokens >= 4000 {
			lowCachePool = append(lowCachePool, r)
		}
	}
	if len(lowCachePool) == 0 {
		lowCachePool = sample
	}
	out.TopLowCacheReqs = topNRequests(lowCachePool, 8, func(a, b model.RequestRecord) bool {
		return a.CacheHitRate < b.CacheHitRate
	})

	return out
}

func agentLatestTS(ag model.AgentNode) time.Time {
	if ag.Metrics.LatestRequest != nil {
		return ag.Metrics.LatestRequest.Timestamp
	}
	return time.Time{}
}

func topNRequests(src []model.RequestRecord, n int, better func(a, b model.RequestRecord) bool) []model.RequestRecord {
	if len(src) == 0 {
		return nil
	}
	cp := make([]model.RequestRecord, len(src))
	copy(cp, src)
	sort.SliceStable(cp, func(i, j int) bool { return better(cp[i], cp[j]) })
	if len(cp) > n {
		cp = cp[:n]
	}
	return cp
}
