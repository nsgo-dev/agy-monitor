package i18n

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/agy-monitor/apps/monitor/internal/model"
)

const (
	LangZH = "zh"
	LangEN = "en"
)

// Normalize normalizes any language string into "zh" or "en" (defaulting to "zh").
func Normalize(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "en", "en-us", "en_us", "english":
		return LangEN
	default:
		return LangZH
	}
}

// Strings holds all localized UI copy across Desktop, Tray Flyout, and System Tray Menu.
type Strings struct {
	Lang string

	// Common & Agent Topology
	MainAgent      string
	WholeTree      string
	TreeSubtitle   string // fmt: "%d" subagents
	AgentStructure string
	RootOnly       string
	RootAndSubs    string // fmt: "%d" subagents
	SingleAgent    string

	// Session Switcher & Concurrency
	RunningBadge    string // fmt: "%d"
	SwitchParallel  string
	SwitchSession   string
	AutoFollowShort string
	ConvCountFmt    string // fmt: "%d"
	NoLocalSessions string
	NoActiveSession string

	// Main Header & Cost Split
	CostTotal     string
	CostRoot      string
	CostSub       string
	NoRequests    string
	RecentFmt     string // fmt: "#%d · %s"
	RecentNodeFmt string // fmt: "#%d"

	// Context Window & Breakdown
	ContextWindow  string
	PeakWatermark  string
	WaitingData    string
	WaitingSession string
	CtxSegSystem   string
	CtxSegTools    string
	CtxSegToolOut  string
	CtxSegMessages string
	CtxSegSummary  string
	CtxSegCache    string
	CtxSegInput    string
	CtxSegOutput   string
	CtxSubPrompt   string
	CtxSubRules    string
	CtxSubPlugins  string
	CtxSubBuiltIn  string
	CtxSubMCP      string
	CtxSubSkills   string
	CtxSubUser     string
	CtxSubModel    string
	CtxSubSubagent string

	// KPI Tiles (Tree vs Single-Node)
	KPITreeTurnCost    string
	KPINodeTurnCost    string
	KPITreeSessionCost string
	KPINodeSessionCost string
	KPITreeCache       string
	KPINodeCache       string
	KPITreeTTFT        string
	KPINodeTTFT        string
	KPITreeTPS         string
	KPINodeTPS         string
	SubLatest          string
	SubTotal           string
	SubAvg             string
	SubAvgTPS          string

	// Telemetry Chart & Per-Request List
	MetricTPS    string
	MetricTTFT   string
	MetricCache  string
	MetricCost   string
	ViewCurve    string
	ViewList     string
	PrevRequest  string
	PrevReqTip   string
	NextRequest  string
	NextReqTip   string
	PinnedLive   string
	TokIn        string
	TokCache     string
	TokNewInput  string
	TokOut       string
	InspHit      string
	ColReqNode   string
	ColCacheHit  string
	ColDecodeTPS string
	ColCost      string

	// Empty State & Quick Actions
	EmptyHint          string
	EmptyViewHistory   string
	QuickThemeTip      string
	QuickPinTip        string
	PeakJumpTip        string
	AutoFollowOn       string
	AutoFollowLocked   string
	CopyReportTip      string
	ContextDangerBadge string

	// Sidebar Search, Filter & Sort
	SearchAgents     string
	FilterAll        string
	FilterActive     string
	FilterWarn       string
	SortDefault      string
	SortCost         string
	SortCtx          string
	NoMatchingAgents string

	// Command Palette (Cmd+K)
	CmdPalettePlaceholder string
	CmdPaletteTip         string
	CmdPaletteFooter      string
	CmdGroupSessions      string
	CmdGroupAgents        string
	CmdGroupActions       string
	CmdNoResults          string
	CmdToggleTheme        string
	CmdToggleHistory      string
	CmdTogglePin          string
	CmdToggleFollow       string
	CmdCopyReport         string
	CmdSwitchLang         string

	// Toasts
	ToastCopiedReport  string
	ToastCopiedHistory string
	ToastPinnedOn      string
	ToastPinnedOff     string
	ToastFollowOn      string
	ToastFollowOff     string
	ToastThemeDark     string
	ToastThemeLight    string

	// Telemetry Depth, Mean & Request List Sort
	Depth18         string
	Depth50         string
	DepthAll        string
	CurveMeanLabel  string
	ReqSortLatest   string
	ReqSortCost     string
	ReqSortSlow     string
	ReqSortLowCache string
	FocusThisAgent  string
	ModelSortCost   string
	ModelSortTokens string

	// 3.0 Interactive Engine: Inspector Drawer, Swimlane, Overlay/Zoom, Sidebar Groups, HUD & Alerts
	ViewSwimlane         string
	CurveOverlay         string
	CurveZoomRangeFmt    string // fmt: startSeq, endSeq
	CurveZoomReset       string
	CurveBrushHint       string
	SidebarGroupActiveFmt string // fmt: count
	SidebarGroupWarnFmt   string // fmt: count
	SidebarGroupAllFmt    string // fmt: count
	SidebarShowMoreFmt   string // fmt: remaining
	SidebarShowAll       string
	SidebarSplitterTip   string
	InspectorTitle       string
	InspectorOpenBtn     string
	InspectorContextSec  string
	InspectorCacheSec    string
	InspectorLatencySec  string
	InspectorCostSec     string
	InspectorTTFTPart    string
	InspectorDecodePart  string
	InspectorTotalDur    string
	InspectorCacheSaved  string
	InspectorCopyReq     string
	ToastCopiedReq       string
	ToastCopiedAgent     string
	SwimlaneEmpty        string
	SwimlaneLaneReqFmt   string // fmt: count
	HUDToggleTip         string
	HUDExpandBtn         string
	HUDCompactBadge      string
	CmdToggleHUD         string
	CmdToggleInspector   string
	CmdToggleOverlay     string
	CmdToggleSwimlane    string
	AlertWarnTitle       string
	AlertWarnBodyFmt     string // fmt: agentName, pct
	AlertLocateBtn       string
	AlertDismissBtn      string
	CtxMenuFocusAgent    string
	CtxMenuInspectAgent  string
	CtxMenuCopyAgent     string
	CtxMenuFilterWarn    string
	CtxMenuShowAllAgents string
	CtxMenuWholeTree     string
	CtxMenuInspectReq    string
	CtxMenuPinInCurve    string
	CtxMenuCopyReq       string
	ToastHUDOn           string
	ToastHUDOff          string

	// v4.0 Mission Control Navigation, Active Fleet, Anomaly Radar & Cost Attribution
	NavOverview           string
	NavAgents             string
	NavCost               string
	NavHistory            string
	ParallelSessions      string
	AllSessionsMore       string
	FocusedScopeLabel     string
	BackToWholeTree       string
	StripTotalCost        string
	StripCacheSaved       string
	StripBurnRateFmt      string // fmt: cost/h
	StripBurnIdle         string
	StripActivePeak       string
	StripActiveIdle       string
	ActiveFleetTitle      string
	RecentFleetTitle      string
	ViewAllAgentsFmt      string // fmt: count
	NoActiveAgents        string
	AnomalyRadarTitle     string
	AnomalyAllNominal     string
	AnomalyActiveCtxTitle string
	AnomalyCacheDropTitle string
	AnomalySlowTTFTTitle  string
	AnomalyCostSpikeTitle string
	ModelSplitTitle       string
	FullAttributionLink   string
	AllModelsFilter       string
	AgentsViewTitle       string
	AgentsModeSquads      string
	AgentsModeList        string
	AgentsModeLanes       string
	SquadStatsFmt         string // fmt: total, active
	CostViewTitle         string
	LatencySplitTitle     string
	NotableReqsTitle      string
	CostModelCol          string
	CostReqsCol           string
	CostSpendCol          string
	CostSavedCol          string
	ClickModelToFilter    string
	CacheSavedEffFmt      string // fmt: pct
	FeedFilterAll         string
	FeedFilterAnomaly     string
	FeedNoAnomalies       string

	// Settings Popover & Theme / Language
	Settings        string
	Done            string
	ThemeSystem     string
	ThemeFollow     string
	ThemeLight      string
	ThemeDark       string
	Appearance      string
	LanguageLabel   string
	LaunchAtLogin   string
	KeepInTray      string
	KeepInTrayShort string
	AlwaysOnTop     string
	ContextWarn80   string
	CheckUpdates    string

	// Dev Harness Controls
	DevLightGlass string
	DevDarkGlass  string
	DevPaused     string
	DevLive       string
	DevBurst      string
	DevBurstTip   string

	// Tray Flyout & System Menu
	TrayTabs           [3]string
	TrayTitleOverview  string
	TrayTitlePerf      string
	TrayTitleAgents    string
	TrayHeroTurnCost   string
	TrayHeroTPS        string
	TrayHeroTTFT       string
	TrayHeroSubCost    string
	TrayAvgShort       string // fmt: "%.0f" or "%.2fs"
	TrayCacheSection   string
	TrayLatestSingle   string
	TraySessionTotal   string
	TrayCostSplit      string
	TrayRecentReqs     string
	TrayAgentDetails   string
	TrayNoNodes        string
	TrayLiveMetrics    string
	TrayCacheHitRate   string
	TrayTTFTLabel      string
	TrayOpenDesktop    string
	TrayHoverHitFmt    string // fmt: seq, hitPct, ttftSec, tps
	TrayTooltipWaiting string
	TrayTooltipFmt     string // fmt: title, ctxPct, turnCost, tps
	MenuToggleFlyout   string
	MenuOpenDesktop    string
	MenuAutoFollow     string
	MenuQuit           string

	// R1 Navigation & Shared Sub-View Actions
	BackToLive string

	// R3 Usage History View
	HistoryTitle           string
	HistoryRangeToday      string
	HistoryRange7D         string
	HistoryRange30D        string
	HistoryRangeAll        string
	HistoryKPITokens       string
	HistorySubOutFmt       string // fmt: compact tokens e.g. "2.9M"
	HistoryKPICost         string
	HistorySubDailyAvgFmt  string // fmt: e.g. "$6.12"
	HistorySubHourlyAvgFmt string // fmt: e.g. "$1.36/h"
	HistoryKPICacheSaved   string
	HistorySubHitFmt       string // fmt: e.g. "94.2%"
	HistoryKPISessions     string
	HistorySubCallsFmt     string // fmt: comma-formatted count e.g. "1,846"
	HistoryMetricToken     string
	HistoryMetricCost      string
	HistoryMetricCache     string
	HistoryChartTokens     string
	HistoryChartCost       string
	HistoryChartCache      string
	HistoryLegendHitPct    string
	HistoryInspTokensFmt   string // fmt: cache, input, output
	HistoryByModel         string
	HistoryTopSessions     string
	HistoryUntitledSession string
	HistoryOtherModel      string
	HistoryEmpty           string
	HistoryEmptyRange      string
}

var zhStrings = Strings{
	Lang: LangZH,

	MainAgent:      "主 Agent",
	WholeTree:      "整棵会话树",
	TreeSubtitle:   "主 + %d 子节点",
	AgentStructure: "父子 Agent 结构",
	RootOnly:       "仅主 Agent",
	RootAndSubs:    "1 主 · %d 子",
	SingleAgent:    "单 Agent",

	RunningBadge:    "%d 进行中",
	SwitchParallel:  "切换并行对话",
	SwitchSession:   "切换对话",
	AutoFollowShort: "自动跟随活跃",
	ConvCountFmt:    "· %d 个对话",
	NoLocalSessions: "暂无本地会话记录",
	NoActiveSession: "无活跃会话",

	CostTotal:     "合计",
	CostRoot:      "主",
	CostSub:       "子",
	NoRequests:    "暂无请求",
	RecentFmt:     "最近 #%d · %s",
	RecentNodeFmt: "最近 #%d",

	ContextWindow:  "上下文窗口",
	PeakWatermark:  "最高水位",
	WaitingData:    "等待本地会话遥测数据…",
	WaitingSession: "等待会话数据…",
	CtxSegSystem:   "系统",
	CtxSegTools:    "工具",
	CtxSegToolOut:  "工具返回",
	CtxSegMessages: "对话",
	CtxSegSummary:  "摘要",
	CtxSegCache:    "缓存",
	CtxSegInput:    "输入",
	CtxSegOutput:   "输出",
	CtxSubPrompt:   "提示词",
	CtxSubRules:    "规则",
	CtxSubPlugins:  "插件",
	CtxSubBuiltIn:  "内置",
	CtxSubMCP:      "MCP",
	CtxSubSkills:   "Skills",
	CtxSubUser:     "用户",
	CtxSubModel:    "回复",
	CtxSubSubagent: "子代理",

	KPITreeTurnCost:    "全树本轮",
	KPINodeTurnCost:    "本轮费用",
	KPITreeSessionCost: "全树会话",
	KPINodeSessionCost: "会话",
	KPITreeCache:       "全树命中",
	KPINodeCache:       "缓存命中",
	KPITreeTTFT:        "全树均 TTFT",
	KPINodeTTFT:        "首字时长",
	KPITreeTPS:         "全树均速",
	KPINodeTPS:         "吐字速度",
	SubLatest:          "最新",
	SubTotal:           "总计",
	SubAvg:             "均值",
	SubAvgTPS:          "均速",

	MetricTPS:    "纯吐字速度 · 逐次请求",
	MetricTTFT:   "首字时长 TTFT · 逐次请求",
	MetricCache:  "缓存命中率 · 逐次请求",
	MetricCost:   "单次费用 · 逐次请求",
	ViewCurve:    "曲线",
	ViewList:     "逐次",
	PrevRequest:  "上一次请求",
	PrevReqTip:   "上一次请求 (←)",
	NextRequest:  "下一次请求",
	NextReqTip:   "下一次请求 (→)",
	PinnedLive:   "已固定 · 返回最新",
	TokIn:        "输入",
	TokCache:     "缓存",
	TokNewInput:  "新增输入",
	TokOut:       "输出",
	InspHit:      "命中",
	ColReqNode:   "请求 / 节点",
	ColCacheHit:  "缓存命中",
	ColDecodeTPS: "吐字 TPS",
	ColCost:      "费用",

	EmptyHint:          "自动扫描本地 Antigravity 与 T3 Code 会话数据",
	EmptyViewHistory:   "查看历史消耗统计",
	QuickThemeTip:      "切换浅色 / 深色玻璃 (T)",
	QuickPinTip:        "主窗始终置顶",
	PeakJumpTip:        "聚焦最高水位节点",
	AutoFollowOn:       "跟随活跃",
	AutoFollowLocked:   "已锁定会话",
	CopyReportTip:      "复制 Markdown 遥测报告",
	ContextDangerBadge: "高水位预警",

	SearchAgents:     "筛选节点或模型…",
	FilterAll:        "全部",
	FilterActive:     "活跃",
	FilterWarn:       "预警",
	SortDefault:      "默认",
	SortCost:         "费用↓",
	SortCtx:          "水位↓",
	NoMatchingAgents: "没有匹配的 Agent 节点",

	CmdPalettePlaceholder: "搜索会话、子代理节点或快捷指令…",
	CmdPaletteTip:         "快速跳转 (⌘K)",
	CmdPaletteFooter:      "↑↓ 选择  ·  ↵ 执行  ·  ESC 关闭",
	CmdGroupSessions:      "对话会话",
	CmdGroupAgents:        "当前会话节点",
	CmdGroupActions:       "快捷操作",
	CmdNoResults:          "未找到匹配项",
	CmdToggleTheme:        "切换浅色 / 深色液态玻璃",
	CmdToggleHistory:      "打开 / 返回历史消耗统计",
	CmdTogglePin:          "切换主窗始终置顶",
	CmdToggleFollow:       "切换自动跟随活跃对话",
	CmdCopyReport:         "复制当前遥测 Markdown 摘要",
	CmdSwitchLang:         "切换界面语言 (中文 / EN)",

	ToastCopiedReport:  "已复制会话遥测摘要到剪贴板",
	ToastCopiedHistory: "已复制历史消耗报告到剪贴板",
	ToastPinnedOn:      "已开启主窗始终置顶",
	ToastPinnedOff:     "已取消主窗置顶",
	ToastFollowOn:      "已开启自动跟随活跃对话",
	ToastFollowOff:     "已锁定当前会话",
	ToastThemeDark:     "已切换至深色液态玻璃",
	ToastThemeLight:    "已切换至浅色液态玻璃",

	Depth18:         "18次",
	Depth50:         "50次",
	DepthAll:        "全部",
	CurveMeanLabel:  "均值",
	ReqSortLatest:   "最新",
	ReqSortCost:     "最贵",
	ReqSortSlow:     "最慢",
	ReqSortLowCache: "低命中",
	FocusThisAgent:  "聚焦节点",
	ModelSortCost:   "按费用",
	ModelSortTokens: "按 Token",

	ViewSwimlane:         "泳道",
	CurveOverlay:         "叠加对比",
	CurveZoomRangeFmt:    "已缩放 #%d–#%d",
	CurveZoomReset:       "重置缩放",
	CurveBrushHint:       "拖拽框选区间缩放",
	SidebarGroupActiveFmt: "进行中 (%d)",
	SidebarGroupWarnFmt:   "高水位预警 (%d)",
	SidebarGroupAllFmt:    "全部子节点 (%d)",
	SidebarShowMoreFmt:   "展开更多 (+%d)",
	SidebarShowAll:       "显示全部",
	SidebarSplitterTip:   "拖拽调整侧边栏宽度（双击复位）",
	InspectorTitle:       "请求详情分析",
	InspectorOpenBtn:     "详情",
	InspectorContextSec:  "上下文构成",
	InspectorCacheSec:    "缓存效率与节省",
	InspectorLatencySec:  "延迟拆解（首字 vs 吐字）",
	InspectorCostSec:     "费用明细",
	InspectorTTFTPart:    "首字等待",
	InspectorDecodePart:  "吐字生成",
	InspectorTotalDur:    "总耗时",
	InspectorCacheSaved:  "预估缓存节省",
	InspectorCopyReq:     "复制本条详情",
	ToastCopiedReq:       "已复制请求详情到剪贴板",
	ToastCopiedAgent:     "已复制节点诊断到剪贴板",
	SwimlaneEmpty:        "当前窗口暂无并行请求记录",
	SwimlaneLaneReqFmt:   "%d 次",
	HUDToggleTip:         "切换悬浮迷你 HUD (⌘M)",
	HUDExpandBtn:         "展开面板",
	HUDCompactBadge:      "迷你浮窗",
	CmdToggleHUD:         "切换悬浮迷你 HUD 模式",
	CmdToggleInspector:   "打开 / 关闭右侧请求详情抽屉",
	CmdToggleOverlay:     "切换曲线双指标叠加对比",
	CmdToggleSwimlane:    "切换并行 Agent 泳道瀑布流",
	AlertWarnTitle:       "上下文高水位预警",
	AlertWarnBodyFmt:     "%s 上下文已达 %.1f%%，建议清理或切换节点",
	AlertLocateBtn:       "立即定位",
	AlertDismissBtn:      "忽略",
	CtxMenuFocusAgent:    "聚焦此 Agent 节点",
	CtxMenuInspectAgent:  "打开节点最新请求详情",
	CtxMenuCopyAgent:     "复制节点诊断摘要",
	CtxMenuFilterWarn:    "仅显示高水位预警节点",
	CtxMenuShowAllAgents: "显示全部子节点",
	CtxMenuWholeTree:     "返回整棵会话树",
	CtxMenuInspectReq:    "打开请求详情抽屉",
	CtxMenuPinInCurve:    "在曲线中定位此请求",
	CtxMenuCopyReq:       "复制本条请求详情",
	ToastHUDOn:           "已切换至悬浮迷你 HUD 模式",
	ToastHUDOff:          "已恢复完整监控面板",

	NavOverview:           "驾驶舱",
	NavAgents:             "编排节点",
	NavCost:               "成本归因",
	NavHistory:            "历史账单",
	ParallelSessions:      "并行会话",
	AllSessionsMore:       "全部会话",
	FocusedScopeLabel:     "聚焦节点",
	BackToWholeTree:       "返回全树",
	StripTotalCost:        "会话总花费",
	StripCacheSaved:       "缓存累计节省",
	StripBurnRateFmt:      "速率 %s/h",
	StripBurnIdle:         "空闲",
	StripActivePeak:       "活跃峰值水位",
	StripActiveIdle:       "无活跃预警",
	ActiveFleetTitle:      "活跃舰队",
	RecentFleetTitle:      "近期节点",
	ViewAllAgentsFmt:      "全部 %d 节点 ›",
	NoActiveAgents:        "当前无运行中子节点",
	AnomalyRadarTitle:     "实时异常雷达",
	AnomalyAllNominal:     "运行平稳 · 无活跃异常",
	AnomalyActiveCtxTitle: "活跃节点高水位",
	AnomalyCacheDropTitle: "缓存命中骤降",
	AnomalySlowTTFTTitle:  "首字等待异常慢",
	AnomalyCostSpikeTitle: "单次高额开销",
	ModelSplitTitle:       "模型花费占比",
	FullAttributionLink:   "完整归因 ›",
	AllModelsFilter:       "全部模型",
	AgentsViewTitle:       "编排与节点",
	AgentsModeSquads:      "按角色",
	AgentsModeList:        "列表",
	AgentsModeLanes:       "泳道",
	SquadStatsFmt:         "%d 个 · %d 进行中",
	CostViewTitle:         "成本与模型归因",
	LatencySplitTitle:     "延迟构成 (首字 vs 吐字)",
	NotableReqsTitle:      "高消耗与异常请求",
	CostModelCol:          "模型",
	CostReqsCol:           "请求",
	CostSpendCol:          "花费 / 占比",
	CostSavedCol:          "缓存节省",
	ClickModelToFilter:    "点击模型可跳转驾驶舱按该模型筛选曲线",
	CacheSavedEffFmt:      "省费 %.0f%%",
	FeedFilterAll:         "全部",
	FeedFilterAnomaly:     "异常",
	FeedNoAnomalies:       "暂无异常请求",

	Settings:        "设置",
	Done:            "完成",
	ThemeSystem:     "系统",
	ThemeFollow:     "跟随",
	ThemeLight:      "浅色",
	ThemeDark:       "深色",
	Appearance:      "外观",
	LanguageLabel:   "语言",
	LaunchAtLogin:   "开机驻留托盘",
	KeepInTray:      "关闭主窗驻留托盘",
	KeepInTrayShort: "关闭退守托盘",
	AlwaysOnTop:     "主窗始终置顶",
	ContextWarn80:   "上下文 80% 预警",
	CheckUpdates:    "检查更新",

	DevLightGlass: "浅色玻璃",
	DevDarkGlass:  "深色玻璃",
	DevPaused:     "已暂停",
	DevLive:       "实时流",
	DevBurst:      "模拟请求",
	DevBurstTip:   "立即注入一条模拟请求 (快捷键 B)",

	TrayTabs:           [3]string{"总览", "性能", "Agent 树"},
	TrayTitleOverview:  "实时概览",
	TrayTitlePerf:      "速率与缓存",
	TrayTitleAgents:    "父子 Agent 树",
	TrayHeroTurnCost:   "本轮费用",
	TrayHeroTPS:        "吐字速度",
	TrayHeroTTFT:       "首字时长",
	TrayHeroSubCost:    "子 Agent",
	TrayAvgShort:       "均 %s",
	TrayCacheSection:   "缓存命中",
	TrayLatestSingle:   "最新单次",
	TraySessionTotal:   "会话总计",
	TrayCostSplit:      "费用结构",
	TrayRecentReqs:     "最近请求",
	TrayAgentDetails:   "节点明细",
	TrayNoNodes:        "暂无节点",
	TrayLiveMetrics:    "实时指标",
	TrayCacheHitRate:   "缓存命中率",
	TrayTTFTLabel:      "首字时长",
	TrayOpenDesktop:    "打开主面板",
	TrayHoverHitFmt:    "#%d · 命中 %.0f%% · %.2fs · %.0f t/s",
	TrayTooltipWaiting: "Antigravity Monitor — 等待活跃会话",
	TrayTooltipFmt:     "Antigravity Monitor · %s\n上下文 %.1f%% · 本轮 %s · %.0f t/s",
	MenuToggleFlyout:   "打开实时弹层",
	MenuOpenDesktop:    "打开主面板",
	MenuAutoFollow:     "自动跟随活跃对话",
	MenuQuit:           "退出 Antigravity Monitor",

	BackToLive: "← 返回监控",

	HistoryTitle:           "历史消耗统计",
	HistoryRangeToday:      "今日",
	HistoryRange7D:         "7 天",
	HistoryRange30D:        "30 天",
	HistoryRangeAll:        "全部",
	HistoryKPITokens:       "总 Token",
	HistorySubOutFmt:       "输出 %s",
	HistoryKPICost:         "总费用",
	HistorySubDailyAvgFmt:  "日均 %s",
	HistorySubHourlyAvgFmt: "时均 %s",
	HistoryKPICacheSaved:   "缓存节省",
	HistorySubHitFmt:       "均命中 %s",
	HistoryKPISessions:     "会话与请求",
	HistorySubCallsFmt:     "%s 次请求",
	HistoryMetricToken:     "Token",
	HistoryMetricCost:      "费用",
	HistoryMetricCache:     "缓存率",
	HistoryChartTokens:     "Token 消耗分布",
	HistoryChartCost:       "费用走势",
	HistoryChartCache:      "缓存命中率",
	HistoryLegendHitPct:    "命中率 %",
	HistoryInspTokensFmt:   "缓存 %s · 输入 %s · 输出 %s",
	HistoryByModel:         "模型消耗占比",
	HistoryTopSessions:     "高消耗会话 Top 3",
	HistoryUntitledSession: "未命名会话",
	HistoryOtherModel:      "其他模型",
	HistoryEmpty:           "暂无本地历史消耗记录",
	HistoryEmptyRange:      "当前时间范围内暂无消耗记录",
}

var enStrings = Strings{
	Lang: LangEN,

	MainAgent:      "Main Agent",
	WholeTree:      "Session Tree",
	TreeSubtitle:   "Main + %d Sub",
	AgentStructure: "Agent Topology",
	RootOnly:       "Main Only",
	RootAndSubs:    "1 Main · %d Sub",
	SingleAgent:    "Single Agent",

	RunningBadge:    "%d Active",
	SwitchParallel:  "Switch active sessions",
	SwitchSession:   "Switch Session",
	AutoFollowShort: "Auto-follow",
	ConvCountFmt:    "· %d chats",
	NoLocalSessions: "No local sessions yet",
	NoActiveSession: "No active session",

	CostTotal:     "Total",
	CostRoot:      "Main",
	CostSub:       "Sub",
	NoRequests:    "No requests",
	RecentFmt:     "Latest #%d · %s",
	RecentNodeFmt: "Latest #%d",

	ContextWindow:  "Context Window",
	PeakWatermark:  "Peak",
	WaitingData:    "Waiting for local telemetry…",
	WaitingSession: "Waiting for session data…",
	CtxSegSystem:   "System",
	CtxSegTools:    "Tools",
	CtxSegToolOut:  "Tool Out",
	CtxSegMessages: "Chat",
	CtxSegSummary:  "Summary",
	CtxSegCache:    "Cache",
	CtxSegInput:    "Input",
	CtxSegOutput:   "Output",
	CtxSubPrompt:   "Prompt",
	CtxSubRules:    "Rules",
	CtxSubPlugins:  "Plugins",
	CtxSubBuiltIn:  "Built-in",
	CtxSubMCP:      "MCP",
	CtxSubSkills:   "Skills",
	CtxSubUser:     "User",
	CtxSubModel:    "Model",
	CtxSubSubagent: "Subagent",

	KPITreeTurnCost:    "Tree Turn",
	KPINodeTurnCost:    "Turn Cost",
	KPITreeSessionCost: "Tree",
	KPINodeSessionCost: "Session",
	KPITreeCache:       "Tree Cache",
	KPINodeCache:       "Cache Hit",
	KPITreeTTFT:        "Tree TTFT",
	KPINodeTTFT:        "TTFT",
	KPITreeTPS:         "Tree TPS",
	KPINodeTPS:         "Decode TPS",
	SubLatest:          "Last",
	SubTotal:           "Total",
	SubAvg:             "Avg",
	SubAvgTPS:          "Avg",

	MetricTPS:    "Pure Decode TPS · Per Request",
	MetricTTFT:   "Time to First Token · Per Request",
	MetricCache:  "Prompt Cache Hit · Per Request",
	MetricCost:   "Request Cost · Per Request",
	ViewCurve:    "Curve",
	ViewList:     "List",
	PrevRequest:  "Previous request",
	PrevReqTip:   "Previous request (←)",
	NextRequest:  "Next request",
	NextReqTip:   "Next request (→)",
	PinnedLive:   "Pinned · Live",
	TokIn:        "In",
	TokCache:     "Cache",
	TokNewInput:  "New In",
	TokOut:       "Out",
	InspHit:      "Hit",
	ColReqNode:   "Request / Node",
	ColCacheHit:  "Cache Hit",
	ColDecodeTPS: "Decode TPS",
	ColCost:      "Cost",

	EmptyHint:          "Watching local Antigravity & T3 Code sessions",
	EmptyViewHistory:   "View Usage History",
	QuickThemeTip:      "Toggle Light / Dark Glass (T)",
	QuickPinTip:        "Always on top",
	PeakJumpTip:        "Focus peak context agent",
	AutoFollowOn:       "Auto-follow",
	AutoFollowLocked:   "Locked",
	CopyReportTip:      "Copy Markdown telemetry report",
	ContextDangerBadge: "High Context",

	SearchAgents:     "Filter agents or models…",
	FilterAll:        "All",
	FilterActive:     "Live",
	FilterWarn:       "≥80%",
	SortDefault:      "Order",
	SortCost:         "Cost↓",
	SortCtx:          "Ctx↓",
	NoMatchingAgents: "No matching agents",

	CmdPalettePlaceholder: "Jump to session, subagent, or command…",
	CmdPaletteTip:         "Quick jump (⌘K)",
	CmdPaletteFooter:      "↑↓ Navigate  ·  ↵ Run  ·  ESC Close",
	CmdGroupSessions:      "Sessions",
	CmdGroupAgents:        "Agents in Session",
	CmdGroupActions:       "Commands",
	CmdNoResults:          "No matching results",
	CmdToggleTheme:        "Toggle Light / Dark Liquid Glass",
	CmdToggleHistory:      "Toggle Usage History View",
	CmdTogglePin:          "Toggle Always on Top",
	CmdToggleFollow:       "Toggle Auto-Follow Active Session",
	CmdCopyReport:         "Copy Telemetry Markdown Summary",
	CmdSwitchLang:         "Switch Language (EN / 中文)",

	ToastCopiedReport:  "Copied session report to clipboard",
	ToastCopiedHistory: "Copied usage history report to clipboard",
	ToastPinnedOn:      "Window pinned on top",
	ToastPinnedOff:     "Window unpinned",
	ToastFollowOn:      "Auto-follow active session enabled",
	ToastFollowOff:     "Session locked",
	ToastThemeDark:     "Switched to Dark Liquid Glass",
	ToastThemeLight:    "Switched to Light Liquid Glass",

	Depth18:         "18",
	Depth50:         "50",
	DepthAll:        "All",
	CurveMeanLabel:  "Avg",
	ReqSortLatest:   "Latest",
	ReqSortCost:     "Cost↓",
	ReqSortSlow:     "Slow↓",
	ReqSortLowCache: "Low Hit",
	FocusThisAgent:  "Focus agent",
	ModelSortCost:   "By Cost",
	ModelSortTokens: "By Tokens",

	ViewSwimlane:         "Lanes",
	CurveOverlay:         "Overlay",
	CurveZoomRangeFmt:    "Zoom #%d–#%d",
	CurveZoomReset:       "Reset",
	CurveBrushHint:       "Drag to zoom range",
	SidebarGroupActiveFmt: "Running (%d)",
	SidebarGroupWarnFmt:   "High Watermark (%d)",
	SidebarGroupAllFmt:    "All Subagents (%d)",
	SidebarShowMoreFmt:   "Show more (+%d)",
	SidebarShowAll:       "Show all",
	SidebarSplitterTip:   "Drag to resize sidebar (double-click to reset)",
	InspectorTitle:       "Request Inspector",
	InspectorOpenBtn:     "Inspect",
	InspectorContextSec:  "Context Anatomy",
	InspectorCacheSec:    "Cache Efficiency & Savings",
	InspectorLatencySec:  "Latency Split (TTFT vs Decode)",
	InspectorCostSec:     "Cost Breakdown",
	InspectorTTFTPart:    "TTFT Wait",
	InspectorDecodePart:  "Decode Stream",
	InspectorTotalDur:    "Total",
	InspectorCacheSaved:  "Est. Cache Savings",
	InspectorCopyReq:     "Copy Request Details",
	ToastCopiedReq:       "Copied request details to clipboard",
	ToastCopiedAgent:     "Copied agent diagnostics to clipboard",
	SwimlaneEmpty:        "No parallel requests in this window",
	SwimlaneLaneReqFmt:   "%d req",
	HUDToggleTip:         "Toggle Floating Mini HUD (⌘M)",
	HUDExpandBtn:         "Expand",
	HUDCompactBadge:      "Mini HUD",
	CmdToggleHUD:         "Toggle Floating Compact HUD Mode",
	CmdToggleInspector:   "Toggle Right-Side Request Inspector",
	CmdToggleOverlay:     "Toggle Dual-Metric Curve Overlay",
	CmdToggleSwimlane:    "Switch to Agent Swimlane Waterfall",
	AlertWarnTitle:       "Context Watermark Alert",
	AlertWarnBodyFmt:     "%s reached %.1f%% context usage",
	AlertLocateBtn:       "Locate",
	AlertDismissBtn:      "Dismiss",
	CtxMenuFocusAgent:    "Focus This Agent",
	CtxMenuInspectAgent:  "Inspect Latest Request",
	CtxMenuCopyAgent:     "Copy Agent Diagnostics",
	CtxMenuFilterWarn:    "Filter High-Watermark Only",
	CtxMenuShowAllAgents: "Show All Subagents",
	CtxMenuWholeTree:     "Back to Whole Tree",
	CtxMenuInspectReq:    "Open Request Inspector",
	CtxMenuPinInCurve:    "Locate Request on Curve",
	CtxMenuCopyReq:       "Copy Request Details",
	ToastHUDOn:           "Switched to Floating Mini HUD",
	ToastHUDOff:          "Restored full dashboard",

	NavOverview:           "Overview",
	NavAgents:             "Agents",
	NavCost:               "Cost & Models",
	NavHistory:            "History",
	ParallelSessions:      "Sessions",
	AllSessionsMore:       "All sessions",
	FocusedScopeLabel:     "Focused",
	BackToWholeTree:       "Whole tree",
	StripTotalCost:        "Session Spend",
	StripCacheSaved:       "Cache Saved",
	StripBurnRateFmt:      "Burn %s/h",
	StripBurnIdle:         "Idle",
	StripActivePeak:       "Active Peak",
	StripActiveIdle:       "No active alerts",
	ActiveFleetTitle:      "Live Fleet",
	RecentFleetTitle:      "Recent Agents",
	ViewAllAgentsFmt:      "All %d agents ›",
	NoActiveAgents:        "No running subagents",
	AnomalyRadarTitle:     "Anomaly Radar",
	AnomalyAllNominal:     "All systems nominal",
	AnomalyActiveCtxTitle: "Active high context",
	AnomalyCacheDropTitle: "Cache hit drop",
	AnomalySlowTTFTTitle:  "Slow TTFT spike",
	AnomalyCostSpikeTitle: "High-cost request",
	ModelSplitTitle:       "Spend by Model",
	FullAttributionLink:   "Full breakdown ›",
	AllModelsFilter:       "All models",
	AgentsViewTitle:       "Agent Orchestration",
	AgentsModeSquads:      "Squads",
	AgentsModeList:        "List",
	AgentsModeLanes:       "Lanes",
	SquadStatsFmt:         "%d total · %d live",
	CostViewTitle:         "Cost & Model Attribution",
	LatencySplitTitle:     "Latency Split (TTFT vs Decode)",
	NotableReqsTitle:      "Notable & Outlier Requests",
	CostModelCol:          "Model",
	CostReqsCol:           "Reqs",
	CostSpendCol:          "Spend / Share",
	CostSavedCol:          "Saved",
	ClickModelToFilter:    "Click any model to filter the live telemetry curve",
	CacheSavedEffFmt:      "%.0f%% saved",
	FeedFilterAll:         "All",
	FeedFilterAnomaly:     "Alerts",
	FeedNoAnomalies:       "No anomalous requests",

	Settings:        "Settings",
	Done:            "Done",
	ThemeSystem:     "Auto",
	ThemeFollow:     "Auto",
	ThemeLight:      "Light",
	ThemeDark:       "Dark",
	Appearance:      "Theme",
	LanguageLabel:   "Language",
	LaunchAtLogin:   "Launch at login",
	KeepInTray:      "Keep in tray on close",
	KeepInTrayShort: "Keep in tray",
	AlwaysOnTop:     "Always on top",
	ContextWarn80:   "Context 80% alert",
	CheckUpdates:    "Check Updates",

	DevLightGlass: "Light Glass",
	DevDarkGlass:  "Dark Glass",
	DevPaused:     "Paused",
	DevLive:       "Live",
	DevBurst:      "Simulate",
	DevBurstTip:   "Inject a simulated request (Shortcut B)",

	TrayTabs:           [3]string{"Overview", "Perf", "Agents"},
	TrayTitleOverview:  "Live Overview",
	TrayTitlePerf:      "Speed & Cache",
	TrayTitleAgents:    "Agent Tree",
	TrayHeroTurnCost:   "Turn Cost",
	TrayHeroTPS:        "Decode TPS",
	TrayHeroTTFT:       "TTFT",
	TrayHeroSubCost:    "Sub Agent",
	TrayAvgShort:       "Avg %s",
	TrayCacheSection:   "Cache Hit",
	TrayLatestSingle:   "Latest Call",
	TraySessionTotal:   "Session Total",
	TrayCostSplit:      "Cost Split",
	TrayRecentReqs:     "Recent Calls",
	TrayAgentDetails:   "Agents",
	TrayNoNodes:        "No agents",
	TrayLiveMetrics:    "Live Metrics",
	TrayCacheHitRate:   "Cache Hit Rate",
	TrayTTFTLabel:      "TTFT",
	TrayOpenDesktop:    "Open Dashboard",
	TrayHoverHitFmt:    "#%d · Hit %.0f%% · %.2fs · %.0f t/s",
	TrayTooltipWaiting: "Antigravity Monitor — Waiting for active session",
	TrayTooltipFmt:     "Antigravity Monitor · %s\nContext %.1f%% · Turn %s · %.0f t/s",
	MenuToggleFlyout:   "Show Live Flyout",
	MenuOpenDesktop:    "Open Dashboard",
	MenuAutoFollow:     "Auto-Follow Active Session",
	MenuQuit:           "Quit Antigravity Monitor",

	BackToLive: "← Live View",

	HistoryTitle:           "Usage History",
	HistoryRangeToday:      "Today",
	HistoryRange7D:         "7D",
	HistoryRange30D:        "30D",
	HistoryRangeAll:        "All",
	HistoryKPITokens:       "Total Tokens",
	HistorySubOutFmt:       "Out %s",
	HistoryKPICost:         "Total Cost",
	HistorySubDailyAvgFmt:  "Avg %s",
	HistorySubHourlyAvgFmt: "Avg %s",
	HistoryKPICacheSaved:   "Cache Saved",
	HistorySubHitFmt:       "Hit %s",
	HistoryKPISessions:     "Sessions",
	HistorySubCallsFmt:     "%s calls",
	HistoryMetricToken:     "Token",
	HistoryMetricCost:      "Cost",
	HistoryMetricCache:     "Cache %",
	HistoryChartTokens:     "Token Breakdown",
	HistoryChartCost:       "Cost Trend",
	HistoryChartCache:      "Cache Hit Rate",
	HistoryLegendHitPct:    "Hit Rate %",
	HistoryInspTokensFmt:   "Cache %s · In %s · Out %s",
	HistoryByModel:         "Usage by Model",
	HistoryTopSessions:     "Top 3 Sessions",
	HistoryUntitledSession: "Untitled Session",
	HistoryOtherModel:      "Other",
	HistoryEmpty:           "No local usage history yet",
	HistoryEmptyRange:      "No usage recorded in this range",
}

// Get returns the localized string table for lang ("zh" or "en").
func Get(lang string) Strings {
	return *GetPtr(lang)
}

// GetPtr returns a read-only pointer to the localized string table for lang ("zh" or "en"),
// avoiding ~2.5 KB struct-value copies in UI render loops.
func GetPtr(lang string) *Strings {
	if Normalize(lang) == LangEN {
		return &enStrings
	}
	return &zhStrings
}

// AgentName localizes the canonical root agent label ("主 Agent" <-> "Main Agent")
// while leaving custom subagent roles/names untouched.
func (s Strings) AgentName(agentID, rawName string) string {
	if agentID == model.RootAgentID || rawName == "" || rawName == "主 Agent" || rawName == "Main Agent" {
		return s.MainAgent
	}
	return rawName
}

// SegmentLabel returns the short localized label for a context breakdown segment.
func (s Strings) SegmentLabel(key model.ContextSegmentKey) string {
	switch key {
	case model.ContextSegSystem:
		return s.CtxSegSystem
	case model.ContextSegTools:
		return s.CtxSegTools
	case model.ContextSegToolOutput:
		return s.CtxSegToolOut
	case model.ContextSegMessages:
		return s.CtxSegMessages
	case model.ContextSegSummary:
		return s.CtxSegSummary
	case model.ContextSegCache:
		return s.CtxSegCache
	case model.ContextSegInput:
		return s.CtxSegInput
	case model.ContextSegOutput:
		return s.CtxSegOutput
	default:
		return string(key)
	}
}

// SegmentSubLabel returns the short localized label for a fine-grained context sub-bucket.
func (s Strings) SegmentSubLabel(key model.ContextSubKey) string {
	switch key {
	case model.ContextSubSystemPrompt:
		return s.CtxSubPrompt
	case model.ContextSubUserRules:
		return s.CtxSubRules
	case model.ContextSubSubagentDefs:
		return s.CtxSubPlugins
	case model.ContextSubSystemTools:
		return s.CtxSubBuiltIn
	case model.ContextSubMCPTools:
		return s.CtxSubMCP
	case model.ContextSubSkills:
		return s.CtxSubSkills
	case model.ContextSubUserInput:
		return s.CtxSubUser
	case model.ContextSubAssistant:
		return s.CtxSubModel
	case model.ContextSubSubagentMsg:
		return s.CtxSubSubagent
	default:
		return string(key)
	}
}

// SubagentSummary returns "单 Agent" / "1 主 · N 子" (or English equivalent).
func (s Strings) SubagentSummary(subCount int) string {
	if subCount <= 0 {
		return s.SingleAgent
	}
	return fmt.Sprintf(s.RootAndSubs, subCount)
}
