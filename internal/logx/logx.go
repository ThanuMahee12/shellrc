// Package logx is shellrc's reusable structured event log. It writes JSONL
// records (one JSON object per line) to ~/.shellrc/logs/event_log.jsonl,
// rotating at a size threshold into a gzip'd, date-partitioned archive tree
// (~/.shellrc/logs/archives/YYYY/YYYYMMDD/event_log-<ts>.jsonl.gz) with
// age-based retention. Package-level helpers let any code just call logx.Info /
// logx.Event without threading a logger through.
//
//	logx.Event("host.save", "alias", "web1", "namespace", "work")
//	// -> {"time":"...","level":"INFO","msg":"host.save","event":"host.save",
//	//     "alias":"web1","namespace":"work"}
package logx

import (
	"io"
	"log/slog"
	"path/filepath"
	"time"
)

// Options configures the rotating JSONL event log. Zero fields take defaults.
type Options struct {
	Dir        string     // active log directory (required), e.g. ~/.shellrc/logs
	ArchiveDir string     // archive root (default: Dir/archives)
	FileName   string     // default "event_log.jsonl"
	MaxSizeMB  int        // rotate once the file exceeds this (default 100 MB)
	MaxAgeDays int        // drop archived files older than this (default 30)
	Level      slog.Level // minimum level (default Info)
}

var (
	// No-op until Init, so callers never need a nil check or ordering guarantee.
	logger  = slog.New(slog.NewJSONHandler(io.Discard, nil))
	current *rotator
)

// Init points the event log at Dir and installs the rotating JSONL handler.
func Init(opts Options) error {
	if opts.FileName == "" {
		opts.FileName = "event_log.jsonl"
	}
	if opts.MaxSizeMB == 0 {
		opts.MaxSizeMB = 100
	}
	if opts.MaxAgeDays == 0 {
		opts.MaxAgeDays = 30
	}
	if opts.ArchiveDir == "" {
		opts.ArchiveDir = filepath.Join(opts.Dir, "archives")
	}

	r, err := newRotator(
		opts.Dir, opts.FileName, opts.ArchiveDir,
		int64(opts.MaxSizeMB)*1024*1024,
		time.Duration(opts.MaxAgeDays)*24*time.Hour,
	)
	if err != nil {
		return err
	}
	current = r
	logger = slog.New(slog.NewJSONHandler(r, &slog.HandlerOptions{Level: opts.Level}))
	return nil
}

// L returns the active logger. Before Init it is a no-op logger.
func L() *slog.Logger { return logger }

// With returns a child logger carrying persistent key/value context.
func With(args ...any) *slog.Logger { return logger.With(args...) }

// Package-level helpers - call from anywhere.
func Debug(msg string, args ...any) { logger.Debug(msg, args...) }
func Info(msg string, args ...any)  { logger.Info(msg, args...) }
func Warn(msg string, args ...any)  { logger.Warn(msg, args...) }
func Error(msg string, args ...any) { logger.Error(msg, args...) }

// Event records a named event with structured fields. The name becomes both the
// message and an "event" field for easy filtering of the JSONL stream.
func Event(name string, args ...any) {
	logger.With("event", name).Info(name, args...)
}

// Close flushes and closes the active log file.
func Close() error {
	if current != nil {
		return current.Close()
	}
	return nil
}
