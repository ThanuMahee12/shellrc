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

require (
	github.com/dustin/go-humanize v1.0.1 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/hashicorp/golang-lru/v2 v2.0.7 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/ncruces/go-strftime v0.1.9 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/spf13/pflag v1.0.5 // indirect
	golang.org/x/sys v0.22.0 // indirect
	modernc.org/gc/v3 v3.0.0-20240107210532-573471604cb6 // indirect
	modernc.org/libc v1.55.3 // indirect
	modernc.org/mathutil v1.6.0 // indirect
	modernc.org/memory v1.8.0 // indirect
	modernc.org/strutil v1.2.0 // indirect
	modernc.org/token v1.1.0 // indirect
)
