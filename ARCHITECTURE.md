# Architecture

Antigravity Monitor is organized as a monorepo with two apps under `apps/`:

- `apps/monitor` — Pure-Go, zero-cgo native desktop application and system-tray HUD built on [NSGo](https://github.com/nsgo-dev/nsgo).
- `apps/website` — Static bilingual product website built on TanStack Start, React 19, Tailwind CSS v4, and Bun, deployed to GitHub Pages.

## Desktop & Tray App (`apps/monitor`)

### 1. Local Data Ingestion (`internal/source`, `internal/history`, `internal/metrics`)

- **Zero-CGO Storage Readers**: Reads local `~/.gemini/antigravity` and `~/.gemini/antigravity-cli` session databases, protobuf metadata, and JSONL conversation transcripts using `modernc.org/sqlite`, `google.golang.org/protobuf`, and `fsnotify`.
- **Bounded Memory & Low-CPU Tail Scanning**: Incremental file-offset readers with byte/record caps and `GOMEMLIMIT` enforcement (`256 MiB`) keep idle and active CPU low even on sessions with 500+ subagents and 40,000+ requests.
- **Pricing & Metrics**: Embedded model pricing table (`assets/pricing.default.json`) drives per-request cost, cache hit savings, trailing 10-minute burn rate, decode TPS, and TTFT calculations.
- **Deterministic Mock Provider (`internal/mock`)**: Drives offline development (`-mock`) and headless UI tests without touching user data.

### 2. Analytics Engine (`internal/ui/desktop/analytics.go`)

Computes a unified `SessionAnalytics` snapshot for every render cycle:

- **Active-Only Context Pressure**: Distinguishes live active agents from completed historical agents so alerts and peak gauges reflect current risk.
- **Role Squad Aggregation**: Normalizes hundreds of worker names (e.g., `Issue #1623 Worker`, `PR #2995 Reviewer`) into role families with per-squad spend and active counts.
- **Model Attribution & Outliers**: Ranks models by spend, cache efficiency, and token volume, and surfaces slow/expensive/high-context outlier requests.

### 3. Obsidian Flight Deck Desktop UI (`internal/ui/desktop`, `internal/ui/theme`)

- **Top Command Bar (`topbar.go`)**: Unified 46px header integrating native traffic lights, session picker, single-agent breadcrumb, 4-view navigation (`Live`, `Agents`, `Cost`, `History`), `⌘K` Command Palette, Follow Active mode, Compact HUD toggle, and settings popover.
- **Live Cockpit (`cockpit.go`)**: Full-bleed `1px` architectural grid with a 5-cell Hero Telemetry Ribbon, interactive multi-model performance curve, 2×2 Live Swarm Fleet bay, and an always-visible right-hand Live Request Stream (`All | Alerts` filter + Anomaly Radar + slide-over Inspector Drawer).
- **Dedicated Analytical Views**: Full-width `Agents & Fleet` (`agents_view.go`: Squads, List, Swimlanes), `Cost & Models` (`cost_view.go`), and `Usage History` (`history_view.go`: Today / 7D / 30D / All).
- **Dual Instrument Themes (`theme/palette.go`)**: Obsidian Flight Deck Dark (default) and Braun Architectural Light, plus System auto-follow.

### 4. Pulse System Tray HUD (`internal/ui/tray`)

- Live macOS menu bar readout (`<ctx>% · <tps> t/s`) and native context menu.
- `FitContent` frosted-glass popover (`336pt`) with animated tabs (`Overview`, `Perf`, `Agents`), 34×8 dot-matrix activity visualizer, inline history, and quick session switching.

## Official Website (`apps/website`)

- File-based routing via TanStack Router (`/`, `/zh/`, and `/$` prerendered as `/404.html`).
- Prerendered to static HTML in `apps/website/dist/client` via TanStack Start (`vite build`).
- Auto-fetches the latest release assets from `nsgo-dev/agy-monitor` via TanStack Query in the browser, with a clean static fallback to GitHub Releases.
