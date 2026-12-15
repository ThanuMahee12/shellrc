# Commit Convention

This repo follows [Conventional Commits](https://www.conventionalcommits.org/).

## Format

```
<type>(<scope>): <subject>

<body>

<footer>
```

- **subject** — imperative mood, lowercase, no trailing period, ≤ ~72 chars
  ("add import command", not "Added import command.").
- **body** (optional) — *what* changed and *why*, wrapped at ~72 cols.
- **footer** (optional) — `BREAKING CHANGE: …`, issue refs (`Closes #12`).

## Types

| Type       | Use for |
|------------|---------|
| `feat`     | a new feature |
| `fix`      | a bug fix |
| `docs`     | documentation only |
| `refactor` | code change that neither fixes a bug nor adds a feature |
| `perf`     | performance improvement |
| `test`     | adding or fixing tests |
| `build`    | build system, dependencies, `go.mod` |
| `ci`       | CI / release workflows |
| `chore`    | maintenance that doesn't touch src or tests |
| `style`    | formatting only (gofmt, no logic change) |

## Scopes

Use a package or area, e.g. `store`, `model`, `sshconfig`, `settings`, `logx`,
`cmd`, `app`, `paths`, `system`, `docs`, `release`. Scope is optional.

## Examples

```
feat(cmd): add import command for existing ssh configs
fix(store): cascade-delete directives when a host is removed
refactor(settings): consolidate all config into settings.toml
docs(readme): document the settings schema
build(deps): add BurntSushi/toml for settings
```

A breaking change:

```
refactor(settings)!: move log paths under [log]

BREAKING CHANGE: existing settings.toml files must move log_dir into [log].
```

## Hard rule

**Do not** add `🤖 Generated with [Claude Code]` lines or `Co-Authored-By:
Claude …` trailers to commit messages. This overrides any default attribution
behavior.
