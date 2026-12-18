<h1 align="center">Antigravity Monitor</h1>

<p align="center">
  <strong>English</strong> |
  <a href="docs/readme/README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <a href="https://github.com/nsgo-dev/agy-monitor/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/nsgo-dev/agy-monitor"></a>
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-MIT-blue"></a>
</p>

<p align="center">
  <a href="https://nsgo.dev"><img alt="Website" src="https://img.shields.io/badge/Website-nsgo.dev-0969da"></a>
  <a href="https://nsgo.dev/sponsors/"><img alt="Sponsors" src="https://img.shields.io/badge/Sponsors-nsgo.dev-ea4aaa?logo=githubsponsors&logoColor=white"></a>
</p>

<p align="center">
  A native desktop cockpit and system-tray HUD that shows what your local Antigravity agents are doing, what they cost and how fast they run.
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="apps/website/public/shots/cockpit-dark.png">
    <img src="apps/website/public/shots/cockpit-light.png" alt="Antigravity Monitor">
  </picture>
</p>

## Features

- Live cockpit with context pressure, spend and burn rate, cache savings, decode speed and time to first token.
- Live request stream with an anomaly radar and a per-request inspector.
- Agents, Cost and History views that group workers into squads and attribute spend to models.
- Pulse tray HUD with a menu bar readout on macOS and a compact popover.
- Reads Antigravity's local records directly; nothing leaves your machine.
- Dark and light themes, English and Simplified Chinese, and signed self-updates.

## Install

Download the installer for macOS, Windows or Linux from [GitHub Releases](https://github.com/nsgo-dev/agy-monitor/releases/latest), or install with one line.

```bash
# macOS and Linux
curl -fsSL https://github.com/nsgo-dev/agy-monitor/releases/latest/download/install.sh | sh
```

```powershell
# Windows PowerShell
irm https://github.com/nsgo-dev/agy-monitor/releases/latest/download/install.ps1 | iex
```

## Getting started

1. Run Antigravity sessions as usual, then open Antigravity Monitor. It finds the local Antigravity, Antigravity CLI and T3 Code data on its own.
2. Pick a session in the top bar and switch between the Live, Agents, Cost and History views; press `⌘K` for the command palette.
3. Click the tray icon for the Pulse HUD, or start with `-tray-only` to stay in the tray.
4. Pass `-data-dir <path>` to read one data directory only, or `-config <file>` to use another settings file.

## Development

Requires Go (the version in `apps/monitor/go.mod`) and, for the website, Bun. Read [ARCHITECTURE.md](ARCHITECTURE.md) before changing code and [AGENTS.md](AGENTS.md) for how we work.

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

The website at [agy-monitor.nsgo.dev](https://agy-monitor.nsgo.dev) lives in `apps/website`:

```bash
cd apps/website
bun install
bun run dev
bun run build && bun run typecheck
```

## License

MIT — see [LICENSE](LICENSE).
