# Changelog

All notable changes to shellrc are documented here.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project aims to follow [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Changed

- **Reset to a clean slate.** The project was cleared to `go.mod` + `go.sum`
  only, to be rebuilt from scratch. The previous implementation (a full
  onion-architecture SSH-config manager) remains available in git history on
  `staging` at commit `0090a26`.

### Added

- Fresh project docs: `README.md`, `CLAUDE.md`, `.gitignore`, `CONTRIBUTING.md`,
  `CODE_OF_CONDUCT.md`, this changelog, and the `.github/` PR + issue templates.

### To do (Phase 1 — SSH config management)

- `init`, `status`, `generate`
- host CRUD: `add`, `list`, `show`, `set`, `unset`, `mv`, `cp`, `rm`
- `import` from an existing ssh config
- SQLite store, settings.toml, generated `~/.ssh/.shellrc/*.config`

---

<!--
Release template — copy per version:

## [0.1.0] - YYYY-MM-DD
### Added
### Changed
### Fixed
### Removed
-->
