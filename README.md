# Antigravity Monitor

[English](README.md) · [简体中文](README.zh-CN.md)

Native, zero-cgo desktop telemetry cockpit and Pulse system-tray HUD for local Antigravity multi-agent sessions, built with [NSGo](https://github.com/nsgo-dev/nsgo).

## Repository Structure

```text
.
├── apps/
│   ├── monitor/          # Pure-Go NSGo desktop app & Pulse system-tray HUD
│   └── website/          # Official bilingual website (TanStack Start + Bun)
├── .github/workflows/    # Multi-OS CI and GitHub Pages deployment
├── AGENTS.md
├── ARCHITECTURE.md
└── CHANGELOG.md
```

## Highlights

- **Obsidian Flight Deck Desktop Telemetry**:
  - Full-bleed **46px Top Command Bar** with session switcher, 4-view navigation (`Live` / `Agents` / `Cost` / `History`), `⌘K` Command Palette, Follow Active mode, Compact HUD, and Obsidian Dark / Braun Light themes.
  - **5-Cell Hero Telemetry Ribbon** (`Active Peak Context` · `Total Spend & Burn Rate` · `Cache Hit & Savings` · `Decode Speed` · `TTFT Latency`) separated by crisp `1px` architectural hairlines.
  - **Multi-Model Curve & Live Swarm Fleet** paired with an always-visible right-hand **Live Request Stream** (`All | Alerts` toggle, active-only Anomaly Radar, and slide-over Request Inspector).
  - Dedicated **Agents & Fleet** (`Squads` / `List` / `Swimlanes`), **Cost & Models Attribution**, and **Usage History** (`Today` / `7D` / `30D` / `All`) views.
- **Pulse System Tray HUD**:
  - Live menu bar readout (`<ctx>% · <tps> t/s` on macOS) and right-click quick menu.
  - Compact `336pt` popover with `Overview` / `Perf` / `Agents` tabs, 34×8 dot-matrix activity visualizer, and inline history.
- **Zero-CGO Local Ingestion**:
  - Directly watches `~/.gemini/antigravity` and `~/.gemini/antigravity-cli` SQLite databases, protobuf records, and JSONL transcripts with `modernc.org/sqlite` + `fsnotify` — 100% local, zero cloud upload.

## Development

### Desktop & Tray App (`apps/monitor`)

```bash
cd apps/monitor

# Run locally with live local Antigravity data
go tool nsgo dev

# Run locally with deterministic simulated multi-agent traffic
go tool nsgo dev -- -mock

# Vet across macOS, Windows, and Linux
go vet ./...
GOOS=windows go vet ./...
GOOS=linux go vet ./...

# Run headless unit & UI tests
go tool nsgo test ./...

# Build desktop packages
go tool nsgo build -target macos_arm64 -jobs 1
go tool nsgo build -target windows_x64 -jobs 1
go tool nsgo build -target linux_x64 -jobs 1
```

### Official Website (`apps/website`)

The published site is available at [agy-monitor.nsgo.dev](https://agy-monitor.nsgo.dev).

```bash
cd apps/website
bun install
bun run dev
bun run build && bun run typecheck
```

## CLI Flags

- `-mock`: Use simulated real-time multi-agent traffic instead of local files.
- `-mock-interval`: Interval between simulated requests (default `2.6s`).
- `-data-dir`: Override local Antigravity data directory.
- `-config`: Override settings JSON file path.
- `-tray-only`: Start minimized to the system tray without opening the desktop window.

## License

MIT — see [LICENSE](LICENSE).
