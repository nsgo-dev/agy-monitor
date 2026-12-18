# Changelog fragments

Each pull request with a user-visible change to the desktop or tray app adds a kebab-case Markdown file here, such as `changelog.d/keep-tray-readout-live.md`. A release rewrites [CHANGELOG.md](../CHANGELOG.md) from these files and deletes them.

```markdown
### Fixed

- Keep the tray readout live after waking from sleep. (#12 by @alice)
```

- Use only `###` headings of Keep a Changelog types: `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed` and `Security`.
- Write one short sentence per bullet, starting with a verb, at most 120 characters before the references.
- End each bullet with its issue and pull request numbers and their authors, such as `(#12 by @alice)`.
- State the user-visible outcome only; leave out internals, tests, CI and documentation.
