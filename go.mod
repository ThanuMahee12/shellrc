module github.com/ThanuMahee12/shellrc

go 1.23

require (
	// TOML for ~/.shellrc/settings.toml.
	github.com/BurntSushi/toml v1.4.0
	// Robust ssh_config parsing and serialization (quoting, =, Match, Include).
	github.com/kevinburke/ssh_config v1.2.0
	github.com/spf13/cobra v1.8.1
	// Size-based rotation + retention + gzip for the JSONL event log.
	gopkg.in/natefinch/lumberjack.v2 v2.2.1
	// Pure-Go SQLite (no cgo / no gcc) so shellrc stays a single cross-compiled
	// binary on Windows and Linux. Exact versions are pinned by `go mod tidy`.
	modernc.org/sqlite v1.34.4
)
