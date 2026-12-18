<h1 align="center">Antigravity Monitor</h1>

<p align="center">
  <a href="../../README.md">English</a> |
  <strong>简体中文</strong>
</p>

<p align="center">
  <a href="https://github.com/nsgo-dev/agy-monitor/releases/latest"><img alt="版本" src="https://img.shields.io/github/v/release/nsgo-dev/agy-monitor"></a>
  <a href="../../LICENSE"><img alt="许可证" src="https://img.shields.io/badge/license-MIT-blue"></a>
</p>

<p align="center">
  <a href="https://nsgo.dev"><img alt="官网" src="https://img.shields.io/badge/%E5%AE%98%E7%BD%91-nsgo.dev-0969da"></a>
  <a href="https://nsgo.dev/sponsors/"><img alt="赞助" src="https://img.shields.io/badge/%E8%B5%9E%E5%8A%A9-nsgo.dev-ea4aaa?logo=githubsponsors&logoColor=white"></a>
</p>

<p align="center">
  原生桌面遥测台与系统托盘 HUD，实时呈现本地 Antigravity Agent 在做什么、花了多少、跑得多快。
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../apps/website/public/shots/cockpit-dark.png">
    <img src="../../apps/website/public/shots/cockpit-light.png" alt="Antigravity Monitor">
  </picture>
</p>

## 功能

- 实时遥测台：上下文水位、费用与燃速、缓存节省、吐字速度和首字延迟。
- 实时请求流，附异常雷达和逐条请求详情。
- 节点、成本和历史视图：把 Worker 归入编队，并按模型归因费用。
- Pulse 托盘 HUD：macOS 菜单栏实时读数和紧凑弹层。
- 直接读取 Antigravity 的本地记录，数据不离开本机。
- 深色与浅色主题、英文与简体中文，以及签名的自动更新。

## 安装

从 [GitHub Releases](https://github.com/nsgo-dev/agy-monitor/releases/latest) 下载 macOS、Windows 或 Linux 安装包，或用一行命令安装。

```bash
# macOS and Linux
curl -fsSL https://github.com/nsgo-dev/agy-monitor/releases/latest/download/install.sh | sh
```

```powershell
# Windows PowerShell
irm https://github.com/nsgo-dev/agy-monitor/releases/latest/download/install.ps1 | iex
```

## 快速上手

1. 照常运行 Antigravity 会话，然后打开 Antigravity Monitor，它会自动找到本机的 Antigravity、Antigravity CLI 和 T3 Code 数据。
2. 在顶部栏选择会话，在实时、节点、成本和历史视图之间切换；按 `⌘K` 打开命令面板。
3. 点击托盘图标打开 Pulse HUD，或以 `-tray-only` 启动，只驻留托盘。
4. 用 `-data-dir <路径>` 只读取一个数据目录，或用 `-config <文件>` 换用其他设置文件。

## 开发

需要 Go（版本见 `apps/monitor/go.mod`），官网另需 Bun。改代码前先读 [ARCHITECTURE.md](../../ARCHITECTURE.md)，协作方式见 [AGENTS.md](../../AGENTS.md)。

```bash
cd apps/monitor
go tool nsgo dev                 # run with your local Antigravity data
go tool nsgo dev -- -mock        # run with simulated multi-agent traffic
go vet ./...
GOOS=windows go vet ./...
GOOS=linux go vet ./...
go tool nsgo test ./...
go tool nsgo build -target macos_arm64 -jobs 1
```

官网 [agy-monitor.nsgo.dev](https://agy-monitor.nsgo.dev) 位于 `apps/website`：

```bash
cd apps/website
bun install
bun run dev
bun run build && bun run typecheck
```

## 许可证

MIT — 详见 [LICENSE](../../LICENSE)。
