# Antigravity Monitor architecture

Antigravity Monitor is a monorepo of two apps. `apps/monitor` is a pure-Go, zero-cgo [NSGo](https://github.com/nsgo-dev/nsgo) desktop app: a data engine reads Antigravity's local records into immutable snapshots, and a desktop window and a tray HUD render them. `apps/website` is the static product site.

## Code map

| Path | Responsibility |
| --- | --- |
| `apps/monitor/main.go` | Flags, runtime memory tuning, wiring the provider, history, settings, window, tray and updater |
| `apps/monitor/internal/model` | Shared types and the `SnapshotProvider` boundary between the data engine and the UI |
| `apps/monitor/internal/source` | Discovers data roots, reads SQLite, protobuf and JSONL transcripts, watches them and publishes snapshots |
| `apps/monitor/internal/metrics` | Model pricing (`assets/pricing.default.json`) and per-request cost, cache and speed figures |
| `apps/monitor/internal/history` | Usage history across sessions with an incremental on-disk cache |
| `apps/monitor/internal/mock` | Deterministic simulated traffic for `-mock` and UI tests |
| `apps/monitor/internal/config` | `settings.json` loading, normalizing and saving |
| `apps/monitor/internal/i18n` | Every user-visible desktop and tray string, in English and Simplified Chinese |
| `apps/monitor/internal/ui/desktop` | The desktop window: top bar, Live, Agents, Cost and History views, analytics, HUD mode |
| `apps/monitor/internal/ui/tray` | The Pulse tray icon, menu bar readout and popover |
| `apps/monitor/internal/ui/theme`, `internal/ui/anim` | Palettes, shared components and animation helpers |
| `apps/monitor/internal/updater` | Thin wrapper over NSGo's built-in updater |
| `apps/website` | TanStack Start site prerendered to static HTML and deployed to GitHub Pages |
| `tools` | Release scripts: changelog notes extraction and GitHub release publishing |

## Boundaries

- The UI depends only on `model.SnapshotProvider`; `source` and `mock` implement it, so every view works offline under `-mock`.
- Providers never block the UI: `Snapshot` returns the latest immutable snapshot and subscribers get coalesced, latest-wins updates.
- Read Antigravity data strictly read-only: SQLite opens with `mode=ro` and `query_only`, never `immutable=1`, because Antigravity keeps writing through WAL.
- Keep scanning bounded: transcripts are tailed incrementally from saved offsets with byte and record caps, so sessions with hundreds of subagents stay within the 256 MiB soft memory limit set in `main.go`.
- Nothing leaves the machine; the only network use is the updater and the website's release lookup.
- Keep the monitor pure Go with zero cgo on macOS, Windows and Linux.

## Core flows

**Live data.** `source` discovers roots (`~/.gemini/antigravity`, `~/.gemini/antigravity-cli` and T3 Code provider roots, or only `-data-dir`), watches them with `fsnotify`, and rebuilds snapshots on change. The desktop and tray each pin the conversation they show so the provider hydrates and tails its transcript first.

**History.** A background goroutine refreshes the history aggregator when the History view opens and on its own schedule, then invalidates both UIs on the main thread.

**Analytics.** The desktop computes a `SessionAnalytics` value per snapshot: active-only context pressure, role squads normalized from worker names, model attribution and outlier requests.

**Settings.** Desktop and tray edit the same settings; `main.go` normalizes and saves them, then pushes them to the other surface.

## Data and state

| Data | Owner |
| --- | --- |
| Antigravity databases and transcripts | Antigravity; the monitor only reads them |
| `settings.json` in the user config directory (`antigravity-monitor/`) or `-config` | `internal/config` |
| `usage_cache.json` beside `settings.json` | `internal/history`, rebuilt when pricing changes |

## Verification

Headless tests cover the readers, pricing, history, mock provider, settings, i18n and UI views through `nsgotest`. Native window layout and tray rendering need the macOS visual acceptance test and manual checks on Windows and Linux.
