# Antigravity Monitor

Antigravity Monitor is a native, zero-cgo desktop telemetry cockpit and Pulse system-tray HUD for local Antigravity multi-agent sessions, built with [NSGo](https://github.com/nsgo-dev/nsgo). Read [ARCHITECTURE.md](ARCHITECTURE.md) before changing code.

## Principles

- Keep each app under `apps/`: the Go code, `nsgo.yaml`, and embedded assets live in `apps/monitor`; run Go and NSGo commands there.
- The official website lives in `apps/website`, built with TanStack Start, React 19, Tailwind CSS v4, and Bun. Build web front ends with the TanStack stack, never Astro.
- Keep repository documentation at the repository root (`README.md`, `README.zh-CN.md`, `ARCHITECTURE.md`, `CHANGELOG.md`, `AGENTS.md`).
- Stay pure Go with zero cgo across macOS, Windows, and Linux (`modernc.org/sqlite`, `fsnotify`, and NSGo native backends).
- Keep all user-visible desktop and tray copy localized in `apps/monitor/internal/i18n/i18n.go` (English and Simplified Chinese).
- Report problems in NSGo itself to [nsgo-dev/nsgo](https://github.com/nsgo-dev/nsgo/issues), and link the issue from any workaround here.

## Verification

From `apps/monitor`:

```bash
go vet ./...
GOOS=windows go vet ./...
GOOS=linux go vet ./...
go tool nsgo test ./...
```

On macOS, run native window & visual acceptance checks when touching desktop or tray UI:

```bash
go tool nsgo test -target macos -activate -run 'TestVisualAcceptanceDesktop' .
```

To build packages sequentially (keep `-jobs 1` on tight disks):

```bash
go tool nsgo build -target macos_arm64 -jobs 1
go tool nsgo build -target windows_x64 -jobs 1
go tool nsgo build -target linux_x64 -jobs 1
```

## Website

`apps/website` is a TanStack Start site prerendered to static HTML. Run `bun install`, then `bun run dev` to develop and `bun run build && bun run typecheck` to verify (`bun run build` outputs `dist/client` and fails if any route fails prerendering). Keep all bilingual copy in `src/i18n.ts` and design tokens in `src/styles.css`. Check layouts at 1440px and 390px wide. CI builds on PRs and deploys to GitHub Pages from `main` (`.github/workflows/website.yml`).

## Documentation

- Update a document only when a fact its reader needs changes, and repair what you touch instead of appending to it.
- Record user-visible changes in [CHANGELOG.md](CHANGELOG.md).
- Keep `README.md` and `README.zh-CN.md` equivalent; everything else, including code comments, is English.
