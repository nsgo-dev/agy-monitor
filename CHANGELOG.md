# Changelog

All notable changes to Antigravity Monitor are documented in this file.

## Unreleased

- Reorganized repository into a standard monorepo (`apps/monitor` and `apps/website`).
- Added the bilingual official website (`apps/website`) built with TanStack Start, React 19, Tailwind CSS v4, and Bun, with GitHub Pages deployment workflow.
- Added multi-OS CI workflow (`.github/workflows/ci.yml`) for `go vet`, cross-platform vet, and headless `go tool nsgo test ./...`.

## 1.1.5

- Redesigned desktop interface into **Obsidian Flight Deck** (Dark default + Braun Architectural Light theme):
  - Replaced legacy 250px sidebar with a 46px unified Top Command Bar and 4 dedicated views (`Live`, `Agents`, `Cost`, `History`).
  - Added seamless 5-cell `1px` Hero Telemetry Ribbon with active-only peak context, total spend + 10m burn rate, cache hit + dollar savings, decode TPS, and TTFT latency.
  - Added multi-model interactive performance curve with model filter chips, 2×2 Live Swarm Fleet bay, and right-hand Live Request Stream (`All | Alerts` filter + Anomaly Radar + slide-over Request Inspector).
  - Upgraded Compact HUD and Command Palette (`⌘K`) to Obsidian Flight Deck styling.
- Reduced CPU and memory overhead on large multi-agent histories (500+ subagents, 40,000+ requests) with bounded incremental transcript scanning and `256 MiB` `GOMEMLIMIT`.
- Maintained pure-Go zero-cgo builds for `macos_arm64`, `windows_x64`, and `linux_x64`.
