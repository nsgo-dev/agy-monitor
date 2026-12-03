export type Lang = 'en' | 'zh' | 'ja' | 'es' | 'fr' | 'de'
export const LANGS: readonly Lang[] = ['en', 'zh', 'ja', 'es', 'fr', 'de']

const rawBase = import.meta.env.BASE_URL ?? '/'
export const BASE_URL = rawBase.endsWith('/') ? rawBase : `${rawBase}/`
export const BASE_PATH = BASE_URL === '/' ? '' : BASE_URL.slice(0, -1)

const envOrigin = (import.meta.env.VITE_SITE_URL as string | undefined)?.trim().replace(/\/+$/, '')
export const SITE_URL = envOrigin ? `${envOrigin}${BASE_PATH}` : 'https://agy-monitor.nsgo.dev'

export const REPO_URL = 'https://github.com/nsgo-dev/agy-monitor'
export const RELEASES_URL = `${REPO_URL}/releases`
export const NSGO_URL = 'https://github.com/nsgo-dev/nsgo'

export const LANG_PATH: Record<Lang, string> = { en: '/', zh: '/zh/', ja: '/ja/', es: '/es/', fr: '/fr/', de: '/de/' }
export const HTML_LANG: Record<Lang, string> = { en: 'en', zh: 'zh-CN', ja: 'ja', es: 'es', fr: 'fr', de: 'de' }
export const OG_LOCALE: Record<Lang, string> = {
  en: 'en_US',
  zh: 'zh_CN',
  ja: 'ja_JP',
  es: 'es_ES',
  fr: 'fr_FR',
  de: 'de_DE',
}
export const LANG_LABEL: Record<Lang, string> = { en: 'EN', zh: '中文', ja: '日本語', es: 'ES', fr: 'FR', de: 'DE' }
export const LANG_NAME: Record<Lang, string> = {
  en: 'English',
  zh: '简体中文',
  ja: '日本語',
  es: 'Español',
  fr: 'Français',
  de: 'Deutsch',
}

export function asset(path: string): string {
  return `${BASE_URL}${path.replace(/^\/+/, '')}`
}

export function langFromPath(pathname: string): Lang {
  const trimmed = BASE_PATH && pathname.startsWith(BASE_PATH) ? pathname.slice(BASE_PATH.length) : pathname
  const segment = trimmed.split('/').filter(Boolean)[0]
  return segment && LANGS.includes(segment as Lang) ? (segment as Lang) : 'en'
}

export interface FeatureItem {
  code: string
  title: string
  body: string
  accent: 'cyan' | 'emerald' | 'amber' | 'rose'
}

export interface ViewTab {
  id: 'cockpit' | 'agents' | 'cost' | 'tray'
  label: string
  shortcut: string
  title: string
  summary: string
  shot: string
  shotAlt: string
  portrait?: boolean
  bullets: readonly string[]
}

export interface PipelineStage {
  step: string
  title: string
  subtitle: string
  detail: string
  code: string
}

export interface FaqItem {
  q: string
  a: string
}

export interface Dict {
  meta: { title: string; description: string; ogImageAlt: string }
  nav: {
    aria: string
    brand: string
    views: string
    features: string
    architecture: string
    download: string
    faq: string
    github: string
    cta: string
    langLabel: string
    langName: string
    home: string
  }
  hero: {
    statusTag: string
    statusMeta: string
    titleLead: string
    titleAccent: string
    sub: string
    primary: string
    secondary: string
    themeDark: string
    themeLight: string
    previewCaptionDark: string
    previewCaptionLight: string
    previewAltDark: string
    previewAltLight: string
    ribbon: readonly { label: string; value: string; sub: string; tone: 'cyan' | 'emerald' | 'amber' | 'ink' }[]
  }
  views: {
    eyebrow: string
    title: string
    sub: string
    tabs: readonly ViewTab[]
  }
  features: {
    eyebrow: string
    title: string
    sub: string
    items: readonly FeatureItem[]
  }
  architecture: {
    eyebrow: string
    title: string
    sub: string
    stages: readonly PipelineStage[]
    footnote: string
  }
  download: {
    eyebrow: string
    title: string
    sub: string
    latestLabel: string
    fallbackBadge: string
    openReleases: string
    platforms: {
      mac: { name: string; arch: string; format: string; cta: string }
      win: { name: string; arch: string; format: string; cta: string }
      linux: { name: string; arch: string; format: string; cta: string }
    }
    sourceTitle: string
    sourceSub: string
    copyLabel: string
    copiedLabel: string
  }
  faq: {
    eyebrow: string
    title: string
    items: readonly FaqItem[]
  }
  cta: {
    title: string
    sub: string
    primary: string
    secondary: string
  }
  footer: {
    builtWith: string
    license: string
    github: string
    releases: string
    nsgo: string
    switchLang: string
  }
  notFound: {
    code: string
    title: string
    body: string
    back: string
  }
}

const englishDict: Dict = {
    meta: {
      title: 'Antigravity Monitor — Local Telemetry Cockpit & Pulse Tray HUD',
      description:
        'Native, zero-cgo desktop telemetry monitor and system-tray HUD for local Antigravity multi-agent sessions. Track active context pressure, 10m burn rate, cache savings, and decode TPS in real time.',
      ogImageAlt: 'Antigravity Monitor Obsidian Flight Deck desktop telemetry interface',
    },
    nav: {
      aria: 'Primary navigation',
      brand: 'Antigravity Monitor',
      views: 'Views',
      features: 'Features',
      architecture: 'Architecture',
      download: 'Download',
      faq: 'FAQ',
      github: 'GitHub',
      cta: 'Get App',
      langLabel: '中文',
      langName: 'Switch to Simplified Chinese',
      home: 'Antigravity Monitor Home',
    },
    hero: {
      statusTag: 'OBSIDIAN FLIGHT DECK',
      statusMeta: 'PURE GO · ZERO CGO · MACOS / WINDOWS / LINUX',
      titleLead: 'Mission control for local ',
      titleAccent: 'Antigravity swarms.',
      sub: 'Watch live context pressure, 10-minute burn rate, cache savings, and per-model decode TPS across hundreds of subagents — in a ~20 MB native NSGo app with a Pulse menu bar HUD. 100% local, zero cloud telemetry.',
      primary: 'Download Latest',
      secondary: 'View on GitHub',
      themeDark: 'Obsidian Dark',
      themeLight: 'Braun Light',
      previewCaptionDark: 'Obsidian Flight Deck — default dark instrument canvas',
      previewCaptionLight: 'Braun Architectural Light — crisp daylight paper canvas',
      previewAltDark: 'Antigravity Monitor Live Cockpit in Obsidian Dark mode',
      previewAltLight: 'Antigravity Monitor Live Cockpit in Braun Light mode',
      ribbon: [
        { label: 'RUNTIME', value: '0 CGO', sub: 'Pure Go + NSGo native UI', tone: 'cyan' },
        { label: 'MEMORY CAP', value: '256 MiB', sub: 'Bounded tail scanner + GOMEMLIMIT', tone: 'emerald' },
        { label: 'SWARM SCALE', value: '500+ Agents', sub: 'Tested on 40K+ live requests', tone: 'ink' },
        { label: 'PRIVACY', value: '100% Local', sub: 'Reads ~/.gemini directly', tone: 'emerald' },
        { label: 'TARGETS', value: '3 Desktop OS', sub: 'macOS · Windows · Linux', tone: 'amber' },
      ],
    },
    views: {
      eyebrow: 'FOUR SPECIALIZED DECKS',
      title: 'Zero sidebar bloat. Every pixel works.',
      sub: 'A unified 46px Top Command Bar replaces cramped navigation drawers, giving each workflow full-bleed 1px precision.',
      tabs: [
        {
          id: 'cockpit',
          label: 'Live Cockpit',
          shortcut: '⌘1',
          title: 'Real-time flight deck with synced request stream',
          summary:
            'Five-cell Hero Telemetry Ribbon across the top, multi-model performance curve with one-click model chips, 2×2 Live Swarm Fleet bay, and an always-visible right-hand Live Request Stream.',
          shot: 'shots/cockpit-dark.png',
          shotAlt: 'Antigravity Monitor Live Cockpit view in Obsidian Dark theme',
          bullets: [
            'Active-only peak context pressure — historical finished agents never pollute live alerts',
            'Filter the Live Request Stream by All or Alerts, click any row to pin the curve & open Inspector',
            'Instant dark Obsidian / light Braun toggle (T) and Compact Floating HUD (⌘M)',
          ],
        },
        {
          id: 'agents',
          label: 'Agents & Fleet',
          shortcut: '⌘2',
          title: 'Built for 500-agent swarms, not 3 toy cards',
          summary:
            'Automatically groups hundreds of workers into normalized Role Squads, with fast search, pressure filters, sortable lists, and full-height execution swimlanes.',
          shot: 'shots/agents-dark.png',
          shotAlt: 'Antigravity Monitor Agents and Fleet view showing Role Squads',
          bullets: [
            'Role Squad normalization collapses repetitive worker IDs into clear fleet totals',
            'Three layouts: Squads overview, dense sortable List, and Full-Height Swimlanes',
            'Click any agent to focus its single-node semantic context breakdown (System / Tools / Tool Out / Chat)',
          ],
        },
        {
          id: 'cost',
          label: 'Cost & Models',
          shortcut: '⌘3',
          title: 'Know where every dollar and token goes',
          summary:
            'Model-level spend attribution, cache-read savings, trailing 10-minute burn rate, and ranked outlier requests for slow TTFT or expensive turns.',
          shot: 'shots/cost-dark.png',
          shotAlt: 'Antigravity Monitor Cost and Models attribution view',
          bullets: [
            'Click any model row to filter the Live Cockpit performance curve to that exact model',
            'Tracks total spend, root vs subagent split, and dollar amount saved by prompt caching',
            'Highlights notable outliers (highest cost, slowest TTFT, highest context watermark)',
          ],
        },
        {
          id: 'tray',
          label: 'Pulse Tray HUD',
          shortcut: '⌘M',
          title: 'Always one glance away in your menu bar',
          summary:
            'Live macOS menu bar readout (<ctx>% · <tps> t/s) plus a compact 336pt frosted popover with 34×8 dot-matrix activity, inline usage history, and quick session switcher.',
          shot: 'shots/tray-dark.png',
          shotAlt: 'Antigravity Monitor Pulse system tray popover HUD',
          portrait: true,
          bullets: [
            'Runs cleanly with -tray-only so you can monitor background swarms without a main window',
            'Three instant popover tabs: Overview, Perf, and Agents, plus inline 7D/30D History',
            'Jump straight from any tray alert or agent row into the full desktop Inspector',
          ],
        },
      ],
    },
    features: {
      eyebrow: 'PRECISION ENGINEERING',
      title: 'Designed like an avionics instrument.',
      sub: 'Every metric answers an operational question during long multi-agent runs — no vanity gradients, no Electron overhead.',
      items: [
        {
          code: '01 · RADAR',
          title: 'Active-Only Anomaly Radar',
          body: 'Separates currently running agents from finished history so high-context (≥80%) and slow-TTFT alerts only fire when a live worker actually needs attention.',
          accent: 'rose',
        },
        {
          code: '02 · ECONOMICS',
          title: 'Burn Rate & Cache Savings',
          body: 'Computes trailing 10-minute spend velocity ($/hr) alongside exact prompt-cache savings from the embedded model pricing table.',
          accent: 'emerald',
        },
        {
          code: '03 · CURVE',
          title: 'Multi-Model Telemetry Curve',
          body: 'Fritsch-Carlson monotone cubic curve across TPS, TTFT, Cache Hit, and Cost — scrub with hover, pin with click, step with ←/→, or isolate by model chip.',
          accent: 'cyan',
        },
        {
          code: '04 · KEYBOARD',
          title: '⌘K Command Palette',
          body: 'Fuzzy-jump to any session, role squad, subagent, view, or theme toggle without leaving the keyboard. Supports ⌘1–⌘4, ⌘M HUD, and T theme flip.',
          accent: 'cyan',
        },
        {
          code: '05 · PERFORMANCE',
          title: 'Bounded CPU & RAM',
          body: 'Incremental transcript tailing with byte caps and a 256 MiB GOMEMLIMIT keeps CPU quiet even on 40,000-request session histories.',
          accent: 'amber',
        },
        {
          code: '06 · NATIVE',
          title: 'Zero-CGO NSGo Binary',
          body: 'Compiles to a ~20 MB standalone native binary for macOS, Windows, and Linux with zero Chromium, zero Node runtime, and zero C toolchain required.',
          accent: 'emerald',
        },
      ],
    },
    architecture: {
      eyebrow: 'LOCAL-FIRST PIPELINE',
      title: 'Zero cloud. Zero proxy. Pure local telemetry.',
      sub: 'Antigravity Monitor never intercepts your API keys or wraps your CLI. It passively watches local Antigravity storage on disk.',
      stages: [
        {
          step: 'STAGE 01',
          title: 'Local Antigravity Storage',
          subtitle: 'Read-only disk observation',
          detail: 'Watches ~/.gemini/antigravity and ~/.gemini/antigravity-cli databases, protobuf metadata, and JSONL conversation transcripts.',
          code: '~/.gemini/antigravity-cli/brain/*/transcript.jsonl',
        },
        {
          step: 'STAGE 02',
          title: 'Incremental Pure-Go Engine',
          subtitle: 'fsnotify + modernc.org/sqlite',
          detail: 'Reads only newly appended bytes via file offsets, computes Role Squads, burn rate, and cache economics inside a 256 MiB memory ceiling.',
          code: 'SessionAnalytics · ActivePeak · Burn10m · CacheSaved',
        },
        {
          step: 'STAGE 03',
          title: 'NSGo Native Surfaces',
          subtitle: 'Desktop Cockpit + Pulse Tray',
          detail: 'Renders directly with platform-native views on macOS, Windows, and Linux — synchronized across the Flight Deck window, Compact HUD, and system tray.',
          code: 'nsgo.dev · AppKit / Win32 / GTK · 0% Electron',
        },
      ],
      footnote: 'Want to try it without local Antigravity logs? Run go tool nsgo dev -- -mock for deterministic multi-agent simulation.',
    },
    download: {
      eyebrow: 'INSTALL & RUN',
      title: 'Ready for macOS, Windows, and Linux.',
      sub: 'Download prebuilt packages from GitHub Releases or build straight from source with the pinned NSGo CLI.',
      latestLabel: 'Latest release',
      fallbackBadge: 'GitHub Releases',
      openReleases: 'Browse all releases',
      platforms: {
        mac: { name: 'macOS', arch: 'Apple Silicon (arm64)', format: '.dmg / .app', cta: 'Download for macOS' },
        win: { name: 'Windows', arch: 'x86_64 (64-bit)', format: '.exe / .zip', cta: 'Download for Windows' },
        linux: { name: 'Linux', arch: 'x86_64 (64-bit)', format: '.AppImage / .deb', cta: 'Download for Linux' },
      },
      sourceTitle: 'Or run directly from source',
      sourceSub: 'Requires Go 1.27+ (NSGo CLI is pinned as a Go tool dependency in apps/monitor/go.mod).',
      copyLabel: 'Copy',
      copiedLabel: 'Copied',
    },
    faq: {
      eyebrow: 'QUESTIONS',
      title: 'Frequently asked.',
      items: [
        {
          q: 'Does Antigravity Monitor send any telemetry or transcripts over the network?',
          a: 'No. All SQLite, protobuf, and JSONL parsing happens strictly on your local machine. The only optional outbound request is checking GitHub Releases when you click Check Updates.',
        },
        {
          q: 'Why NSGo instead of Electron or Tauri?',
          a: 'A telemetry monitor stays open all day beside heavy agent workloads. NSGo renders with native platform views in pure Go without bundling Chromium, keeping binary size around 20 MB and memory bounded.',
        },
        {
          q: 'How does it handle huge sessions with hundreds of subagents?',
          a: 'The analytics engine collapses repetitive subagents into Role Squads, isolates alerts to currently active agents, and uses incremental tail readers so 500+ agent trees stay smooth.',
        },
        {
          q: 'Can I preview the UI without active Antigravity sessions?',
          a: 'Yes. Launch with the -mock flag (go tool nsgo dev -- -mock) to run a realistic simulated multi-agent swarm with live bursts and warnings.',
        },
      ],
    },
    cta: {
      title: 'See every token, agent, and bottleneck in real time.',
      sub: 'Open-source MIT licensed. Built on NSGo for engineers running serious local agent fleets.',
      primary: 'Download Latest',
      secondary: 'Star on GitHub',
    },
    footer: {
      builtWith: 'Built with NSGo · Pure Go, Zero CGO',
      license: 'MIT License',
      github: 'GitHub',
      releases: 'Releases',
      nsgo: 'NSGo Framework',
      switchLang: '简体中文',
    },
    notFound: {
      code: '404 · SIGNAL LOST',
      title: 'Route not found on this deck.',
      body: 'The telemetry path you requested does not exist. Return to the main flight deck.',
      back: 'Return Home',
    },
}

const chineseDict: Dict = {
    meta: {
      title: 'Antigravity Monitor — 本地多 Agent 遥测控制台与 Pulse 托盘 HUD',
      description:
        '基于 NSGo 构建的零 CGO 原生桌面遥测控制台与系统托盘 HUD，实时观测本地 Antigravity 多 Agent 的上下文水位、10 分钟燃速、缓存节省与吐字速度。',
      ogImageAlt: 'Antigravity Monitor Obsidian Flight Deck 桌面遥测界面',
    },
    nav: {
      aria: '主导航',
      brand: 'Antigravity Monitor',
      views: '核心视图',
      features: '特性',
      architecture: '本地架构',
      download: '下载安装',
      faq: '常见问题',
      github: 'GitHub',
      cta: '获取应用',
      langLabel: 'EN',
      langName: 'Switch to English',
      home: 'Antigravity Monitor 首页',
    },
    hero: {
      statusTag: 'OBSIDIAN FLIGHT DECK',
      statusMeta: '纯 GO · 零 CGO · MACOS / WINDOWS / LINUX',
      titleLead: '本地 Antigravity 的',
      titleAccent: '精密遥测驾驶舱。',
      sub: '实时掌控数百个并发子 Agent 的活跃上下文水位、10 分钟燃速、缓存省费与多模型吐字速度。基于 NSGo 构建，仅 ~20 MB 原生体积，自带 Pulse 菜单栏 HUD，数据 100% 留在本地。',
      primary: '下载最新版本',
      secondary: '查看 GitHub',
      themeDark: '黑曜石深色',
      themeLight: '博朗建筑浅色',
      previewCaptionDark: 'Obsidian Flight Deck — 默认深色精密仪表台',
      previewCaptionLight: 'Braun Architectural Light — 清爽高对比日间纸面模式',
      previewAltDark: 'Antigravity Monitor 黑曜石深色实时驾驶舱界面',
      previewAltLight: 'Antigravity Monitor 博朗浅色实时驾驶舱界面',
      ribbon: [
        { label: '技术栈', value: '0 CGO', sub: '纯 Go + NSGo 原生视图', tone: 'cyan' },
        { label: '内存上限', value: '256 MiB', sub: '增量尾扫描 + GOMEMLIMIT', tone: 'emerald' },
        { label: '蜂群规模', value: '500+ 节点', sub: '4 万+ 真实请求压测验证', tone: 'ink' },
        { label: '数据隐私', value: '100% 本地', sub: '直接监听 ~/.gemini 目录', tone: 'emerald' },
        { label: '全平台', value: '3 大桌面端', sub: 'macOS · Windows · Linux', tone: 'amber' },
      ],
    },
    views: {
      eyebrow: '四大独立驾驶视图',
      title: '去掉臃肿侧边栏，每一像素都服务于遥测。',
      sub: '通栏 46px 顶部指令栏整合会话切换与视图导航，释放 100% 水平画布宽度，全界面采用 1px 建筑级精密分割线。',
      tabs: [
        {
          id: 'cockpit',
          label: '实时驾驶舱',
          shortcut: '⌘1',
          title: '5 格遥测丝带 + 曲线与右侧请求流实时联动',
          summary:
            '顶部 5 格无缝遥测丝带、支持模型芯片一键隔离的多模型性能曲线、2×2 实时蜂群监控卡位，右侧常驻实时请求流与抽屉式详情检查器。',
          shot: 'shots/cockpit-dark.png',
          shotAlt: 'Antigravity Monitor 实时驾驶舱深色视图',
          bullets: [
            '仅针对活跃节点计算峰值水位，已完成的历史节点绝不误报红灯',
            '请求流支持「全部 | 异常」一键筛选，点击任意请求同步锁定曲线节点并展开详情',
            '快捷键 T 秒切黑曜石深色 / 博朗浅色，⌘M 切入悬浮精简 HUD',
          ],
        },
        {
          id: 'agents',
          label: 'Agent 编队',
          shortcut: '⌘2',
          title: '专为 500+ 并发子 Agent 打造，而非玩具卡片',
          summary:
            '自动将海量 worker 归类为角色编队（Role Squads），支持全文搜索、高水位过滤、多维排序列表与全高执行泳道视图。',
          shot: 'shots/agents-dark.png',
          shotAlt: 'Antigravity Monitor Agent 编队与蜂群视图',
          bullets: [
            '智能归一化同类子代理名称，一眼看清各编队活跃数与花费占比',
            '提供「角色编队 / 密集列表 / 全高泳道」三种视图按需切换',
            '点击任意节点即刻下钻单节点上下文构成（系统 / 工具 / 工具返回 / 对话）',
          ],
        },
        {
          id: 'cost',
          label: '成本与模型',
          shortcut: '⌘3',
          title: '每一分花费与缓存节省清晰可查',
          summary:
            '按模型维度汇总花费、Token 吞吐、缓存命中节省与 10 分钟燃速，并自动排出最慢 TTFT、最贵单次与最高水位异常请求。',
          shot: 'shots/cost-dark.png',
          shotAlt: 'Antigravity Monitor 成本与模型归因视图',
          bullets: [
            '点击模型表格任意一行，直接联动筛选驾驶舱性能曲线',
            '同时展示总花费、主/子 Agent 拆分与 Prompt Cache 实际节省金额',
            '自动捕捉离群慢请求与高成本单次调用，快速定位性能瓶颈',
          ],
        },
        {
          id: 'tray',
          label: 'Pulse 托盘 HUD',
          shortcut: '⌘M',
          title: '常驻菜单栏，余光即可掌握全局',
          summary:
            'macOS 菜单栏实时展示上下文水位与吐字速度（<ctx>% · <tps> t/s），点击展开 336pt 紧凑弹层，内置 34×8 点阵活跃度与内联历史统计。',
          shot: 'shots/tray-dark.png',
          shotAlt: 'Antigravity Monitor Pulse 系统托盘弹层 HUD',
          portrait: true,
          bullets: [
            '支持 -tray-only 静默驻留后台，不开主窗口也能持续观测蜂群运行',
            '内置「总览 / 性能 / 节点」三标签页与 7 天 / 30 天内联历史柱图',
            '在托盘点击任意告警或节点，一键唤起主窗口并精准聚焦到对应请求',
          ],
        },
      ],
    },
    features: {
      eyebrow: '硬核工程细节',
      title: '像航空仪表一样克制、精准、低开销。',
      sub: '拒绝花哨渐变与 Electron 内存黑洞，每个指标都对应多 Agent 长时间运行中的真实决策问题。',
      items: [
        {
          code: '01 · 雷达',
          title: '活跃态专属异常雷达',
          body: '严格区分正在运行的活跃 Agent 与已结束的历史节点，只有真实处于高水位（≥80%）或慢首字的活跃节点才会触发预警。',
          accent: 'rose',
        },
        {
          code: '02 · 经济学',
          title: '10 分钟燃速与缓存省费',
          body: '内置主流模型价格表，实时测算过去 10 分钟消费速率（$/hr）与 Prompt Caching 帮你省下的真实金额。',
          accent: 'emerald',
        },
        {
          code: '03 · 曲线',
          title: '多模型单调三次曲线',
          body: '覆盖吐字速度、TTFT、缓存命中与单次费用，支持悬浮读数、点击锁定、←/→ 逐条步进与按模型一键过滤。',
          accent: 'cyan',
        },
        {
          code: '04 · 键盘流',
          title: '⌘K 全局命令面板',
          body: '双手不离键盘即可模糊跳转任意会话、角色编队、子节点、主视图或切换主题，支持 ⌘1–⌘4、⌘M 与 T 快捷键。',
          accent: 'cyan',
        },
        {
          code: '05 · 性能',
          title: '超大历史低占用',
          body: '采用偏移量增量尾读与记录上限控制，配合 256 MiB GOMEMLIMIT，在 4 万+ 请求体量下依然保持极低 CPU 占用。',
          accent: 'amber',
        },
        {
          code: '06 · 原生',
          title: '零 CGO 纯 Go 原生包',
          body: '单次编译即可产出 macOS、Windows、Linux 原生安装包，体积约 20 MB，无需 Chromium、Node 或 C 编译器。',
          accent: 'emerald',
        },
      ],
    },
    architecture: {
      eyebrow: '本地优先架构',
      title: '零云端上传，零代理劫持，纯本地被动观测。',
      sub: 'Antigravity Monitor 不会触碰你的 API Key，也不需要给 CLI 挂代理，直接以只读方式监听本地磁盘状态。',
      stages: [
        {
          step: 'STAGE 01',
          title: '本地 Antigravity 数据源',
          subtitle: '只读磁盘监听',
          detail: '直接观测 ~/.gemini/antigravity 与 ~/.gemini/antigravity-cli 的 SQLite 数据库、Protobuf 元数据与 JSONL 转录日志。',
          code: '~/.gemini/antigravity-cli/brain/*/transcript.jsonl',
        },
        {
          step: 'STAGE 02',
          title: '纯 Go 增量分析引擎',
          subtitle: 'fsnotify + modernc.org/sqlite',
          detail: '仅读取文件新增尾部字节，在 256 MiB 内存红线内完成角色编队聚合、燃速计算、缓存经济学与异常雷达检测。',
          code: 'SessionAnalytics · ActivePeak · Burn10m · CacheSaved',
        },
        {
          step: 'STAGE 03',
          title: 'NSGo 原生渲染层',
          subtitle: '桌面驾驶舱 + Pulse 托盘',
          detail: '直接调用 macOS AppKit、Windows Win32 与 Linux GTK 原生视图，主窗口、精简 HUD 与托盘状态完全实时同步。',
          code: 'nsgo.dev · AppKit / Win32 / GTK · 0% Electron',
        },
      ],
      footnote: '本机暂无 Antigravity 会话日志？直接运行 go tool nsgo dev -- -mock 即可启动确定性多 Agent 模拟流量体验完整界面。',
    },
    download: {
      eyebrow: '下载与启动',
      title: '原生支持 macOS、Windows 与 Linux。',
      sub: '直接从 GitHub Releases 下载预构建安装包，或使用项目内置锁定的 NSGo 工具链从源码运行。',
      latestLabel: '最新版本',
      fallbackBadge: 'GitHub Releases',
      openReleases: '查看全部发布版本',
      platforms: {
        mac: { name: 'macOS', arch: 'Apple Silicon (arm64)', format: '.dmg / .app', cta: '下载 macOS 版' },
        win: { name: 'Windows', arch: 'x86_64 (64 位)', format: '.exe / .zip', cta: '下载 Windows 版' },
        linux: { name: 'Linux', arch: 'x86_64 (64 位)', format: '.AppImage / .deb', cta: '下载 Linux 版' },
      },
      sourceTitle: '或直接从源码运行',
      sourceSub: '需要 Go 1.27+（NSGo CLI 已通过 tool 指令锁定在 apps/monitor/go.mod 中，无需额外安装）。',
      copyLabel: '复制',
      copiedLabel: '已复制',
    },
    faq: {
      eyebrow: '常见问题',
      title: '快速解答。',
      items: [
        {
          q: 'Antigravity Monitor 会把我的对话或遥测数据上传到云端吗？',
          a: '绝对不会。所有 SQLite、Protobuf 与 JSONL 解析都在本机完成，零遥测上报；唯一可选的联网动作是你手动点击「检查更新」时访问 GitHub Releases API。',
        },
        {
          q: '为什么选择 NSGo 而不是 Electron 或 Tauri？',
          a: '监控工具通常需要全天常驻后台，与繁重的 AI Agent 任务并行运行。NSGo 使用纯 Go 直接驱动系统原生视图，不打包浏览器内核，体积仅约 20 MB 且内存可控。',
        },
        {
          q: '面对几百个并发子 Agent 的超大会话会卡顿吗？',
          a: '不会。分析引擎会自动将海量重复子代理归纳为角色编队，仅针对活跃节点计算预警，并通过增量尾读与 256 MiB 内存上限保障 500+ 节点依然丝滑。',
        },
        {
          q: '本机还没有安装或运行 Antigravity 可以体验吗？',
          a: '可以。带上 -mock 参数（go tool nsgo dev -- -mock）即可启动内置模拟多 Agent 蜂群，实时体验高水位预警、曲线联动与托盘 HUD。',
        },
      ],
    },
    cta: {
      title: '让每一个 Token、节点与瓶颈尽在掌控。',
      sub: 'MIT 开源协议，基于 NSGo 打造，献给重度运行本地多 Agent 编队的开发者。',
      primary: '下载最新版本',
      secondary: '在 GitHub 点亮 Star',
    },
    footer: {
      builtWith: '基于 NSGo 构建 · 纯 Go 零 CGO',
      license: 'MIT 协议',
      github: 'GitHub',
      releases: '发布版本',
      nsgo: 'NSGo 框架',
      switchLang: 'English',
    },
    notFound: {
      code: '404 · 信号丢失',
      title: '当前控制台未找到该路径。',
      body: '你访问的页面不存在，点击下方按钮返回主驾驶舱。',
      back: '返回首页',
    },
  }

type DeepPartial<T> = {
  [K in keyof T]?: T[K] extends readonly (infer U)[]
    ? readonly DeepPartial<U>[]
    : T[K] extends object
      ? DeepPartial<T[K]>
      : T[K]
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function mergeLocale(base: Dict, overrides: DeepPartial<Dict>): Dict {
  const merge = (left: unknown, right: unknown): unknown => {
    if (right === undefined) return left
    if (Array.isArray(right)) return right
    if (isRecord(left) && isRecord(right)) {
      const result: Record<string, unknown> = { ...left }
      for (const [key, value] of Object.entries(right)) result[key] = merge(result[key], value)
      return result
    }
    return right
  }
  return merge(base, overrides) as Dict
}

const japaneseDict = mergeLocale(englishDict, {
  meta: {
    title: 'Antigravity Monitor — ローカルテレメトリーコックピットと Pulse トレイ HUD',
    description: 'ローカル Antigravity マルチエージェントセッションを監視する、純 Go・ゼロ CGO のネイティブテレメトリーツール。',
  },
  nav: {
    views: 'ビュー', features: '機能', architecture: 'アーキテクチャ', download: 'ダウンロード', faq: 'FAQ',
    langLabel: '言語', langName: '言語を選択', cta: 'アプリを取得',
  },
  hero: {
    titleLead: 'ローカル Antigravity スウォームの', titleAccent: 'ミッションコントロール。',
    sub: '数百のサブエージェントのコンテキスト使用率、10 分間の消費速度、キャッシュ節約、モデル別 TPS をリアルタイムに確認できます。',
    primary: '最新版をダウンロード', secondary: 'GitHub を見る', themeDark: 'Obsidian ダーク', themeLight: 'Braun ライト',
  },
  views: { eyebrow: '4 つの専用デッキ', title: '無駄なサイドバーをなくし、すべてのピクセルを活用。', sub: '統合された 46px のトップコマンドバーで、ワークフローごとの画面を最大化します。', tabs: [
    { id: 'cockpit', label: 'ライブコックピット', shortcut: '⌘1', title: 'リクエストストリームと同期するリアルタイムデッキ', summary: 'テレメトリーリボン、モデル別パフォーマンス曲線、スウォーム一覧、ライブリクエストストリームを一画面に表示します。', shot: 'shots/cockpit-dark.png', shotAlt: 'Obsidian ダークのライブコックピット', bullets: ['アクティブなエージェントだけを警告対象にします', 'すべてまたはアラートでリクエストを絞り込めます', 'T でテーマ、⌘M でコンパクト HUD を切り替えます'] },
    { id: 'agents', label: 'エージェント編成', shortcut: '⌘2', title: '500 エージェントのスウォーム向け', summary: '多数のワーカーをロール別にまとめ、検索、フィルター、ソート、スイムレーンで確認できます。', shot: 'shots/agents-dark.png', shotAlt: 'エージェント編成ビュー', bullets: ['繰り返しのワーカー ID をロール別に集約します', '編成、一覧、スイムレーンを切り替えられます', '任意のエージェントからコンテキスト内訳を開けます'] },
    { id: 'cost', label: 'コストとモデル', shortcut: '⌘3', title: 'すべてのコストとトークンを把握', summary: 'モデル別の支出、キャッシュ節約、燃焼速度、遅いリクエストを集計します。', shot: 'shots/cost-dark.png', shotAlt: 'コストとモデルのビュー', bullets: ['モデルを選ぶとパフォーマンス曲線も絞り込まれます', 'ルートとサブエージェントの支出を分けて表示します', '高コスト、遅い TTFT、高コンテキストを強調します'] },
    { id: 'tray', label: 'Pulse トレイ HUD', shortcut: '⌘M', title: 'メニューバーからいつでも確認', summary: 'コンパクトなポップオーバーにライブ使用率、アクティビティ、履歴、セッション切り替えを表示します。', shot: 'shots/tray-dark.png', shotAlt: 'Pulse トレイ HUD', portrait: true, bullets: ['-tray-only でバックグラウンド監視ができます', '概要、パフォーマンス、エージェントを即座に切り替えます', 'トレイの行からデスクトップの詳細画面を開けます'] },
  ] },
  features: { eyebrow: '精密エンジニアリング', title: '航空計器のように設計。', sub: '長時間のマルチエージェント実行で必要な指標だけを表示します。', items: [
    { code: '01 · レーダー', title: 'アクティブ専用の異常レーダー', body: '実行中のエージェントと履歴を分け、高コンテキストや遅い TTFT だけを通知します。', accent: 'rose' },
    { code: '02 · コスト', title: '燃焼速度とキャッシュ節約', body: '埋め込み価格表から 10 分間の支出速度とキャッシュ節約額を計算します。', accent: 'emerald' },
    { code: '03 · 曲線', title: 'マルチモデルテレメトリー曲線', body: 'TPS、TTFT、キャッシュヒット、コストを曲線で比較できます。', accent: 'cyan' },
    { code: '04 · キーボード', title: '⌘K コマンドパレット', body: 'キーボードからセッション、編成、ビュー、テーマへすばやく移動できます。', accent: 'cyan' },
    { code: '05 · 性能', title: '上限付き CPU と RAM', body: '増分スキャンと 256 MiB の GOMEMLIMIT で大規模履歴でも軽快に動作します。', accent: 'amber' },
    { code: '06 · ネイティブ', title: 'ゼロ CGO の NSGo バイナリ', body: 'Chromium、Node、C ツールチェーンなしで 3 つのデスクトップ OS に対応します。', accent: 'emerald' },
  ] },
  architecture: { eyebrow: 'ローカル優先のパイプライン', title: 'クラウドなし、プロキシなし、純粋なローカルテレメトリー。', sub: 'API キーや CLI に触れず、ローカルの Antigravity ストレージを読み取り専用で監視します。' },
  download: { eyebrow: 'インストールと実行', title: 'macOS、Windows、Linux に対応。', sub: 'GitHub Releases からパッケージを取得するか、固定された NSGo ツールチェーンでソースから実行できます。', latestLabel: '最新版', openReleases: 'すべてのリリースを見る', sourceTitle: 'またはソースから実行', copyLabel: 'コピー', copiedLabel: 'コピーしました' },
  faq: { eyebrow: 'よくある質問', title: 'よくある質問。', items: [
    { q: 'データや会話をネットワークへ送信しますか？', a: 'いいえ。解析はすべてローカルで行い、更新確認をクリックした場合だけ GitHub Releases に接続します。' },
    { q: 'なぜ Electron や Tauri ではなく NSGo ですか？', a: 'ネイティブビューを純 Go で描画するため、Chromium を同梱せずメモリとサイズを抑えられます。' },
    { q: '多数のサブエージェントでも動作しますか？', a: 'ロール編成と増分テール読み取りにより、500 以上のエージェントでも履歴を効率的に扱います。' },
    { q: 'セッションがなくても試せますか？', a: 'はい。go tool nsgo dev -- -mock で決定的なシミュレーションを起動できます。' },
  ] },
  cta: { title: 'すべてのトークン、エージェント、ボトルネックをリアルタイムで把握。', sub: 'MIT ライセンスのオープンソース。ローカルエージェント運用のための NSGo アプリです。', primary: '最新版をダウンロード', secondary: 'GitHub で Star' },
  footer: { builtWith: 'NSGo で構築 · Pure Go、Zero CGO', license: 'MIT ライセンス', github: 'GitHub', releases: 'リリース', nsgo: 'NSGo フレームワーク', switchLang: '言語' },
  notFound: { code: '404 · SIGNAL LOST', title: 'このデッキにルートがありません。', body: '指定されたテレメトリーパスは存在しません。メインデッキに戻ってください。', back: 'ホームに戻る' },
})

const spanishDict = mergeLocale(englishDict, {
  meta: {
    title: 'Antigravity Monitor — Consola de telemetría local y HUD Pulse',
    description: 'Monitor nativo de telemetría, escrito en Go puro y sin CGO, para sesiones locales multiagente de Antigravity.',
  },
  nav: {
    views: 'Vistas', features: 'Funciones', architecture: 'Arquitectura', download: 'Descargar', faq: 'FAQ',
    langLabel: 'Idioma', langName: 'Elegir idioma', cta: 'Obtener app',
  },
  hero: {
    titleLead: 'Control de misión para ', titleAccent: 'enjambres Antigravity locales.',
    sub: 'Observa en tiempo real la presión de contexto, el consumo de 10 minutos, el ahorro de caché y el TPS por modelo en cientos de subagentes.',
    primary: 'Descargar última versión', secondary: 'Ver en GitHub', themeDark: 'Obsidian oscuro', themeLight: 'Braun claro',
  },
  views: { eyebrow: 'CUATRO PANELES ESPECIALIZADOS', title: 'Sin barras laterales innecesarias. Cada píxel cuenta.', sub: 'Una barra de comandos superior unificada de 46px deja todo el espacio para cada flujo de trabajo.', tabs: [
    { id: 'cockpit', label: 'Cockpit en vivo', shortcut: '⌘1', title: 'Panel en tiempo real con flujo de solicitudes', summary: 'Cinta de telemetría, curva por modelo, flota activa y flujo de solicitudes en una sola pantalla.', shot: 'shots/cockpit-dark.png', shotAlt: 'Cockpit en vivo en modo oscuro', bullets: ['Las alertas solo consideran agentes activos', 'Filtra el flujo por todas las solicitudes o alertas', 'Cambia el tema con T y abre el HUD con ⌘M'] },
    { id: 'agents', label: 'Agentes y flota', shortcut: '⌘2', title: 'Creado para enjambres de 500 agentes', summary: 'Agrupa trabajadores por rol y ofrece búsqueda, filtros, listas ordenables y carriles de ejecución.', shot: 'shots/agents-dark.png', shotAlt: 'Vista de agentes y flota', bullets: ['Agrupa identificadores repetidos por escuadrones', 'Cambia entre escuadrones, lista y carriles', 'Abre el contexto detallado de cualquier agente'] },
    { id: 'cost', label: 'Costes y modelos', shortcut: '⌘3', title: 'Sabe dónde va cada dólar y token', summary: 'Atribuye gasto por modelo, ahorro de caché, consumo y solicitudes anómalas.', shot: 'shots/cost-dark.png', shotAlt: 'Vista de costes y modelos', bullets: ['Filtra la curva al seleccionar un modelo', 'Separa el gasto raíz y de subagentes', 'Destaca coste, TTFT y contexto extremos'] },
    { id: 'tray', label: 'HUD Pulse', shortcut: '⌘M', title: 'Siempre a un vistazo en la bandeja', summary: 'Un popover compacto muestra actividad, historial y cambio rápido de sesión.', shot: 'shots/tray-dark.png', shotAlt: 'HUD Pulse de bandeja', portrait: true, bullets: ['Usa -tray-only para monitorización en segundo plano', 'Cambia entre resumen, rendimiento y agentes', 'Abre el inspector desde cualquier alerta'] },
  ] },
  features: { eyebrow: 'INGENIERÍA DE PRECISIÓN', title: 'Diseñado como un instrumento de aviónica.', sub: 'Cada métrica responde a una pregunta operativa durante ejecuciones multiagente prolongadas.', items: [
    { code: '01 · RADAR', title: 'Radar de anomalías activas', body: 'Separa agentes activos del historial para alertar solo cuando hace falta atención.', accent: 'rose' },
    { code: '02 · ECONOMÍA', title: 'Consumo y ahorro de caché', body: 'Calcula la velocidad de gasto y el ahorro real del prompt cache.', accent: 'emerald' },
    { code: '03 · CURVA', title: 'Curva de telemetría por modelo', body: 'Compara TPS, TTFT, caché y coste con una curva interactiva.', accent: 'cyan' },
    { code: '04 · TECLADO', title: 'Paleta de comandos ⌘K', body: 'Salta a sesiones, agentes, vistas y temas sin dejar el teclado.', accent: 'cyan' },
    { code: '05 · RENDIMIENTO', title: 'CPU y RAM acotadas', body: 'El escaneo incremental y GOMEMLIMIT mantienen bajo el consumo.', accent: 'amber' },
    { code: '06 · NATIVO', title: 'Binario NSGo sin CGO', body: 'Un binario nativo para tres sistemas sin Chromium ni Node.', accent: 'emerald' },
  ] },
  architecture: { eyebrow: 'FLUJO LOCAL', title: 'Sin nube, sin proxy, telemetría totalmente local.', sub: 'Antigravity Monitor observa el almacenamiento local de Antigravity en modo solo lectura.' },
  download: { eyebrow: 'INSTALAR Y EJECUTAR', title: 'Listo para macOS, Windows y Linux.', sub: 'Descarga paquetes desde GitHub Releases o ejecuta el código fuente con la CLI de NSGo fijada.', latestLabel: 'Última versión', openReleases: 'Ver todos los lanzamientos', sourceTitle: 'O ejecuta desde el código fuente', copyLabel: 'Copiar', copiedLabel: 'Copiado' },
  faq: { eyebrow: 'PREGUNTAS', title: 'Preguntas frecuentes.', items: [
    { q: '¿Envía datos o conversaciones a la red?', a: 'No. Todo el análisis es local y solo se consulta GitHub Releases al pedir una actualización.' },
    { q: '¿Por qué NSGo en vez de Electron o Tauri?', a: 'NSGo usa vistas nativas en Go puro, sin empaquetar Chromium y con memoria acotada.' },
    { q: '¿Funciona con cientos de subagentes?', a: 'Sí. Agrupa roles y lee incrementalmente el historial para mantener ágiles los enjambres grandes.' },
    { q: '¿Puedo probarlo sin sesiones activas?', a: 'Sí. Ejecuta go tool nsgo dev -- -mock para iniciar una simulación determinista.' },
  ] },
  cta: { title: 'Ve cada token, agente y cuello de botella en tiempo real.', sub: 'Código abierto bajo licencia MIT. Creado con NSGo para equipos que ejecutan agentes locales.', primary: 'Descargar última versión', secondary: 'Dar Star en GitHub' },
  footer: { builtWith: 'Creado con NSGo · Go puro, Zero CGO', license: 'Licencia MIT', github: 'GitHub', releases: 'Lanzamientos', nsgo: 'Framework NSGo', switchLang: 'Idioma' },
  notFound: { code: '404 · SEÑAL PERDIDA', title: 'Ruta no encontrada en este panel.', body: 'La ruta de telemetría solicitada no existe. Vuelve al panel principal.', back: 'Volver al inicio' },
})

const frenchDict = mergeLocale(englishDict, {
  meta: {
    title: 'Antigravity Monitor — Cockpit de télémétrie locale et HUD Pulse',
    description: 'Moniteur natif de télémétrie en Go pur, sans CGO, pour les sessions locales multi-agents Antigravity.',
  },
  nav: {
    views: 'Vues', features: 'Fonctionnalités', architecture: 'Architecture', download: 'Télécharger', faq: 'FAQ',
    langLabel: 'Langue', langName: 'Choisir une langue', cta: 'Obtenir l’app',
  },
  hero: {
    titleLead: 'Le centre de contrôle des ', titleAccent: 'essaims Antigravity locaux.',
    sub: 'Suivez en temps réel la pression du contexte, la consommation sur 10 minutes, les économies de cache et le TPS par modèle pour des centaines de sous-agents.',
    primary: 'Télécharger la dernière version', secondary: 'Voir sur GitHub', themeDark: 'Obsidian sombre', themeLight: 'Braun clair',
  },
  views: { eyebrow: 'QUATRE PANNEAUX SPÉCIALISÉS', title: 'Aucune barre latérale superflue. Chaque pixel compte.', sub: 'Une barre de commande supérieure unifiée de 46px libère tout l’espace pour chaque flux de travail.' },
  features: { eyebrow: 'INGÉNIERIE DE PRÉCISION', title: 'Conçu comme un instrument avionique.', sub: 'Chaque métrique répond à une question opérationnelle pendant les longues exécutions multi-agents.' },
  architecture: { eyebrow: 'PIPELINE LOCAL', title: 'Sans cloud, sans proxy, télémétrie purement locale.', sub: 'Antigravity Monitor observe le stockage local Antigravity en lecture seule.' },
  download: { eyebrow: 'INSTALLER ET EXÉCUTER', title: 'Prêt pour macOS, Windows et Linux.', sub: 'Téléchargez les paquets depuis GitHub Releases ou lancez le code source avec la CLI NSGo verrouillée.', latestLabel: 'Dernière version', openReleases: 'Voir toutes les versions', sourceTitle: 'Ou exécuter depuis les sources', copyLabel: 'Copier', copiedLabel: 'Copié' },
  faq: { eyebrow: 'QUESTIONS', title: 'Questions fréquentes.' },
  cta: { title: 'Visualisez chaque token, agent et goulot d’étranglement en temps réel.', sub: 'Open source sous licence MIT. Construit avec NSGo pour les équipes qui exécutent des agents locaux.', primary: 'Télécharger la dernière version', secondary: 'Mettre une Star sur GitHub' },
  footer: { builtWith: 'Construit avec NSGo · Go pur, Zero CGO', license: 'Licence MIT', github: 'GitHub', releases: 'Versions', nsgo: 'Framework NSGo', switchLang: 'Langue' },
  notFound: { code: '404 · SIGNAL PERDU', title: 'Route introuvable sur ce panneau.', body: 'Le chemin de télémétrie demandé n’existe pas. Revenez au cockpit principal.', back: 'Retour à l’accueil' },
})

const germanDict = mergeLocale(englishDict, {
  meta: {
    title: 'Antigravity Monitor — Lokales Telemetrie-Cockpit und Pulse-HUD',
    description: 'Nativer Telemetrie-Monitor in purem Go ohne CGO für lokale Antigravity-Multi-Agent-Sitzungen.',
  },
  nav: {
    views: 'Ansichten', features: 'Funktionen', architecture: 'Architektur', download: 'Download', faq: 'FAQ',
    langLabel: 'Sprache', langName: 'Sprache auswählen', cta: 'App holen',
  },
  hero: {
    titleLead: 'Missionskontrolle für lokale ', titleAccent: 'Antigravity-Schwärme.',
    sub: 'Kontextdruck, 10-Minuten-Verbrauch, Cache-Ersparnis und TPS pro Modell für Hunderte von Subagenten in Echtzeit beobachten.',
    primary: 'Neueste Version laden', secondary: 'Auf GitHub ansehen', themeDark: 'Obsidian dunkel', themeLight: 'Braun hell',
  },
  views: { eyebrow: 'VIER SPEZIALISIERTE DECKS', title: 'Keine überladene Seitenleiste. Jeder Pixel zählt.', sub: 'Eine einheitliche 46px-Befehlsleiste schafft Platz für jeden Arbeitsablauf.' },
  features: { eyebrow: 'PRÄZISIONSENGINEERING', title: 'Wie ein Avionik-Instrument entwickelt.', sub: 'Jede Metrik beantwortet eine operative Frage bei langen Multi-Agent-Läufen.' },
  architecture: { eyebrow: 'LOKALER PIPELINE', title: 'Keine Cloud, kein Proxy, reine lokale Telemetrie.', sub: 'Antigravity Monitor beobachtet den lokalen Antigravity-Speicher schreibgeschützt.' },
  download: { eyebrow: 'INSTALLIEREN UND AUSFÜHREN', title: 'Bereit für macOS, Windows und Linux.', sub: 'Pakete aus GitHub Releases laden oder den Quellcode mit der festgelegten NSGo-CLI ausführen.', latestLabel: 'Neueste Version', openReleases: 'Alle Releases ansehen', sourceTitle: 'Oder direkt aus dem Quellcode ausführen', copyLabel: 'Kopieren', copiedLabel: 'Kopiert' },
  faq: { eyebrow: 'FRAGEN', title: 'Häufige Fragen.' },
  cta: { title: 'Jeden Token, Agenten und Engpass in Echtzeit sehen.', sub: 'Open Source unter MIT-Lizenz. Mit NSGo für Teams entwickelt, die lokale Agenten ausführen.', primary: 'Neueste Version laden', secondary: 'Auf GitHub einen Stern geben' },
  footer: { builtWith: 'Mit NSGo gebaut · Pure Go, Zero CGO', license: 'MIT-Lizenz', github: 'GitHub', releases: 'Releases', nsgo: 'NSGo-Framework', switchLang: 'Sprache' },
  notFound: { code: '404 · SIGNAL VERLOREN', title: 'Route auf diesem Deck nicht gefunden.', body: 'Der angeforderte Telemetriepfad existiert nicht. Kehren Sie zum Hauptdeck zurück.', back: 'Zur Startseite' },
})

export const DICTS: Record<Lang, Dict> = {
  en: englishDict,
  zh: chineseDict,
  ja: japaneseDict,
  es: spanishDict,
  fr: frenchDict,
  de: germanDict,
}
