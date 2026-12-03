# Changelog

All notable changes to Antigravity Monitor are documented in this file.

## [Unreleased]

- Added layered Hero motion with grid drift, scanning beam, staggered content entrance, preview lift, telemetry ribbon reveals, and reduced-motion support.
- Restored generous responsive gutters after widening website sections to the full viewport.
- Removed restrictive max-width classes from website content sections so the layout uses the available viewport width.
- Added complete website SEO metadata, JSON-LD software and website schemas, robots.txt, sitemap.xml, and a web app manifest.
- Added Japanese, Spanish, French, and German website locales with dedicated prerendered routes and a language picker.
- Bound the official website to `agy-monitor.nsgo.dev` and updated canonical metadata and release signing links.

## [1.1.5] - 2026-12-03

- Redesigned desktop interface into **Obsidian Flight Deck** (Dark default + Braun Architectural Light theme):
  - Replaced legacy sidebar with a unified 46px Top Command Bar and 4 dedicated views (`Live`, `Agents`, `Cost`, `History`).
  - Added seamless 5-cell `1px` Hero Telemetry Ribbon with active-only peak context, total spend + 10-minute burn rate, cache hit + dollar savings, decode TPS, and TTFT latency.
  - Added multi-model interactive performance curve with model filter chips, 2×2 Live Swarm Fleet bay, and right-hand Live Request Stream (`All | Alerts` filter + Anomaly Radar + slide-over Request Inspector).
  - Upgraded Compact HUD (`⌘M`) and Command Palette (`⌘K`) to Obsidian Flight Deck styling.
- Reduced CPU and memory overhead on large multi-agent histories (500+ subagents, 40,000+ requests) with bounded incremental transcript scanning and `256 MiB` `GOMEMLIMIT`.
- Organized repository into a standard monorepo (`apps/monitor` and `apps/website`) with bilingual official website and signed multi-platform releases (macOS Developer ID + Notarization, Windows Certum Authenticode, Linux packages, and signed Ed25519 self-update appcasts).
