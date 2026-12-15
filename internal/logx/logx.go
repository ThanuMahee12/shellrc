// Package logx is shellrc's reusable structured event log. It writes JSONL
// records (one JSON object per line) to ~/.shellrc/logs/event_log.log with
// size-based rotation and retention, and exposes package-level helpers so any
// code can just call logx.Info / logx.Event without threading a logger through.
//
//	logx.Event("host.save", "alias", "web1", "namespace", "work")
//	// -> {"time":"...","level":"INFO","msg":"host.save","event":"host.save",
//	//     "alias":"web1","namespace":"work"}
package logx

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"gopkg.in/natefinch/lumberjack.v2"
)

// Options configures the rotating JSONL event log. Zero fields take defaults.
type Options struct {
	Dir        string     // directory for the log file (required)
	FileName   string     // default "event_log.log"
	MaxSizeMB  int        // rotate once the file exceeds this (default 5 MB)
	MaxBackups int        // retain at most this many rotated files (default 5)
	MaxAgeDays int        // also drop rotated files older than this (default 30)
	Compress   bool       // gzip rotated files (default false)
	Level      slog.Level // minimum level (default Info)
}

var (
	// No-op until Init, so callers never need a nil check or ordering guarantee.
	logger  = slog.New(slog.NewJSONHandler(io.Discard, nil))
	current *lumberjack.Logger
)

// Init points the event log at Dir and installs the rotating JSONL handler.
func Init(opts Options) error {
	if opts.FileName == "" {
		opts.FileName = "event_log.log"
	}
	if opts.MaxSizeMB == 0 {
		opts.MaxSizeMB = 5
	}
	if opts.MaxBackups == 0 {
		opts.MaxBackups = 5
	}
	if opts.MaxAgeDays == 0 {
		opts.MaxAgeDays = 30
	}
	if err := os.MkdirAll(opts.Dir, 0o700); err != nil {
		return err
	}

	current = &lumberjack.Logger{
		Filename:   filepath.Join(opts.Dir, opts.FileName),
		MaxSize:    opts.MaxSizeMB,
		MaxBackups: opts.MaxBackups,
		MaxAge:     opts.MaxAgeDays,
		Compress:   opts.Compress,
	}
	logger = slog.New(slog.NewJSONHandler(current, &slog.HandlerOptions{Level: opts.Level}))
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

// Close flushes and closes the underlying rotating file.
func Close() error {
	if current != nil {
		return current.Close()
	}
	return nil
}
