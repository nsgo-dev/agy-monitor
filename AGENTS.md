# Antigravity Monitor

Antigravity Monitor is a native, zero-cgo desktop telemetry cockpit and tray HUD for local Antigravity sessions, built with [NSGo](https://github.com/nsgo-dev/nsgo). Read [ARCHITECTURE.md](ARCHITECTURE.md) before changing code.

## Principles

- Keep each app under `apps/`; run Go and NSGo commands in `apps/monitor`.
- Build web front ends with the TanStack stack in `apps/website`, never Astro.
- Stay pure Go with zero cgo across macOS, Windows and Linux.
- Keep all user-visible desktop and tray copy in `apps/monitor/internal/i18n/i18n.go`, in English and Simplified Chinese.
- Report problems in NSGo itself to [nsgo-dev/nsgo](https://github.com/nsgo-dev/nsgo/issues), and link the issue from any workaround here.

## Working with the user

- A release request names a version; it authorizes bumping `version` in `apps/monitor/nsgo.yaml`, rewriting `CHANGELOG.md`, the release commit, the `v<version>` tag and pushes. Requests to prepare a release or edit documents do not.

## Verification

Run the commands in [README Development](README.md#development). When touching desktop or tray UI on macOS, also run the native visual acceptance check from `apps/monitor`:

```bash
go tool nsgo test -target macos -activate -run 'TestVisualAcceptanceDesktop' .
```

Keep `-jobs 1` on `nsgo build` when disk space is tight. For the website, check layouts at 1440px and 390px wide; keep bilingual copy in `src/i18n.ts` and design tokens in `src/styles.css`.

## Documentation

- Update a document only when a fact its reader needs changes, and repair what you touch instead of appending to it.
- Write only what code and comments cannot show: purpose, boundaries and reasons.
- Avoid labels and descriptions that restate a heading or value.
- Keep each document within its budget: README 16 KiB, ARCHITECTURE.md 12 KiB, AGENTS.md 4 KiB.
- Record user-visible app changes as one-sentence bullets in a kebab-case fragment under `changelog.d/` (see [changelog.d/README.md](changelog.d/README.md)), never directly in `CHANGELOG.md`.
- At release time, rewrite `CHANGELOG.md` from `changelog.d/` as the single latest release section and delete the consumed fragments.
- Track planned work in GitHub Issues; keep no roadmap files.
- Keep `README.md` and `docs/readme/README.zh-CN.md` equivalent; everything else, including code comments, is English.
