# Antigravity Monitor (NSGo)

Native, zero-cgo desktop telemetry monitor and Pulse system-tray HUD for local Antigravity sessions, refactored onto [NSGo](https://github.com/nsgo-dev/nsgo).

## Features

- **Real-Time Local Telemetry (Zero-CGO)**: Watches local `~/.gemini/antigravity` and `~/.gemini/antigravity-cli` session databases, protobuf records, and JSONL transcripts using pure-Go `modernc.org/sqlite` + `fsnotify`.
- **Obsidian Flight Deck Desktop Telemetry**:
  - Full-bleed **46px Top Command Bar** with session picker, 4-view navigation (`Live` / `Agents` / `Cost` / `History`), `⌘K` Command Palette, Follow Active mode, Compact HUD toggle, and Dark / Light / System theme switcher (Obsidian Dark default + Braun Architectural Light mode).
  - **5-Cell Hero Telemetry Ribbon** (`Active Peak Context` / `Total Spend & Burn Rate` / `Cache Hit & Savings` / `Decode Speed` / `TTFT Latency`) with zero-gap `1px` architectural hairline dividers.
  - **Multi-Model Performance Curve & Live Swarm Fleet** paired with an always-visible right-hand **Live Request Stream** (`All | Alerts` filter, synced cyan selection bar, and active-only Anomaly Radar).
  - Dedicated **Agents & Fleet** view (`Squads` / `List` / `Swimlanes`), **Cost & Models Attribution** view, **Usage History** (`Today` / `7D` / `30D` / `All`), slide-over **Request Inspector**, and Chinese / English localization.
- **Pulse System Tray HUD**:
  - Live menu bar status title (`<ctx>% · <tps> t/s` on macOS) and right-click quick menu.
  - `FitContent` frosted-glass popover (`336pt`) with 3 spring-animated tabs (`Overview`, `Perf`, `Agents`), 34×8 dot-matrix activity visualizer, inline History view, session switcher, and settings popover.

## Development & Packaging

All build, check, and test workflows use the NSGo CLI tool pinned in `go.mod`:

```bash
# Run locally with live local Antigravity data
go tool nsgo dev

# Run locally with deterministic simulated multi-agent traffic
go tool nsgo dev -- -mock

# Vet across macOS, Windows, and Linux desktop targets
go tool nsgo check -target macos_arm64,windows_x64,linux_x64 -jobs 3

# Run headless unit & UI tests
go tool nsgo test ./...

# Run native macOS window tests & visual acceptance screenshots
go tool nsgo test -target macos .
go tool nsgo test -target macos ./internal/ui/desktop
go tool nsgo test -target macos ./internal/ui/tray

# Build packaged macOS arm64 .app bundle and .dmg
go tool nsgo build -target macos_arm64
```

## CLI Flags

- `-mock`: Use simulated real-time multi-agent traffic instead of local files.
- `-mock-interval`: Interval between simulated requests (default `2.6s`).
- `-data-dir`: Override local Antigravity data directory.
- `-config`: Override settings JSON file path.
- `-tray-only`: Start minimized to the system tray without opening the desktop window.

## License

MIT — see [LICENSE](LICENSE).
