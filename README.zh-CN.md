# Antigravity Monitor

[English](README.md) · [简体中文](README.zh-CN.md)

基于 [NSGo](https://github.com/nsgo-dev/nsgo) 构建的零 CGO 原生桌面遥测控制台与 Pulse 状态栏 HUD，用于实时观测本地 Antigravity 多 Agent 会话。

## 仓库结构

```text
.
├── apps/
│   ├── monitor/          # 纯 Go NSGo 桌面端与系统托盘 HUD
│   └── website/          # 中英双语官网（TanStack Start + Bun）
├── .github/workflows/    # 多平台 CI 与 GitHub Pages 官网自动部署
├── AGENTS.md
├── ARCHITECTURE.md
└── CHANGELOG.md
```

## 核心特性

- **Obsidian Flight Deck 桌面遥测台**：
  - 通栏 **46px 顶部指令栏**，集成会话切换、`实时 / 节点 / 成本 / 历史` 四大视图、`⌘K` 命令面板、跟随活跃节点、精简 HUD 与黑曜石深色 / 博朗建筑浅色主题。
  - **5 格无缝 1px 精密遥测丝带**：实时呈现活跃峰值上下文、累计费用与 10 分钟燃速、缓存命中与节省金额、吐字速度（TPS）和首字延迟（TTFT）。
  - **多模型性能曲线与实时蜂群阵列**：支持按模型快速筛选，右侧常驻**实时请求流**（`全部 | 异常` 筛选、仅针对活跃节点的异常雷达与抽屉式请求详情检查器）。
  - 独立宽幅 **Agent 编队视图**（编队 / 列表 / 全高泳道）、**成本与模型归因视图**及 **历史统计视图**（今日 / 7 天 / 30 天 / 全部）。
- **Pulse 系统托盘 HUD**：
  - macOS 菜单栏实时显示上下文水位与吐字速度（`<ctx>% · <tps> t/s`），支持右键快捷菜单。
  - `336pt` 紧凑弹层，内置 `总览 / 性能 / 节点` 三标签、34×8 点阵活跃度图表与内联历史统计。
- **零 CGO 纯本地观测**：
  - 通过 `modernc.org/sqlite` 与 `fsnotify` 直接读取本地 `~/.gemini/antigravity` 与 `~/.gemini/antigravity-cli` 数据库、Protobuf 元数据与 JSONL 转录日志，数据完全留在本地。

## 本地开发

### 桌面端与托盘应用（`apps/monitor`）

```bash
cd apps/monitor

# 读取本机实时 Antigravity 数据运行
go tool nsgo dev

# 使用确定性模拟多 Agent 流量运行
go tool nsgo dev -- -mock

# 跨平台静态检查
go vet ./...
GOOS=windows go vet ./...
GOOS=linux go vet ./...

# 运行无头单元测试与 UI 测试
go tool nsgo test ./...

# 构建桌面安装包
go tool nsgo build -target macos_arm64 -jobs 1
go tool nsgo build -target windows_x64 -jobs 1
go tool nsgo build -target linux_x64 -jobs 1
```

### 官网（`apps/website`）

发布站点位于 [agy-monitor.nsgo.dev](https://agy-monitor.nsgo.dev)。

```bash
cd apps/website
bun install
bun run dev
bun run build && bun run typecheck
```

## 命令行参数

- `-mock`：使用模拟的实时多 Agent 流量而非读取本地文件。
- `-mock-interval`：模拟请求的触发间隔（默认 `2.6s`）。
- `-data-dir`：覆盖本地 Antigravity 数据目录。
- `-config`：覆盖设置 JSON 文件路径。
- `-tray-only`：启动时仅驻留系统托盘，不打开桌面主窗口。

## 许可证

MIT — 详见 [LICENSE](LICENSE)。
