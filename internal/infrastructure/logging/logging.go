// Package logging is shellrc's reusable structured event log and the adapter
// behind port.Logger. It writes JSONL records (one JSON object per line) to
// ~/.shellrc/logs/event_log.jsonl and relies on lumberjack for size-based
// rotation, retention and gzip: rotated files land beside it as
// event_log-<timestamp>.jsonl.gz.
//
//	logging.Event("host.save", "alias", "web1", "namespace", "work")
//	// -> {"time":"...","level":"INFO","msg":"host.save","event":"host.save",
//	//     "alias":"web1","namespace":"work"}
package logging

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/ThanuMahee12/shellrc/internal/domain/port"

	"gopkg.in/natefinch/lumberjack.v2"
)

// Options configures the rotating JSONL event log. Zero fields take defaults.
type Options struct {
	Dir        string     // active log directory (required), e.g. ~/.shellrc/logs
	FileName   string     // default "event_log.jsonl"
	MaxSizeMB  int        // rotate once the file exceeds this (default 100 MB)
	MaxBackups int        // cap rotated files kept (default 0 = unlimited)
	MaxAgeDays int        // drop rotated files older than this (default 30)
	Compress   bool       // gzip rotated files (.jsonl.gz)
	Level      slog.Level // minimum level (default Info)
}

var (
	// No-op until Init, so callers never need a nil check or ordering guarantee.
	logger  = slog.New(slog.NewJSONHandler(io.Discard, nil))
	current *lumberjack.Logger
)

// Init points the event log at Dir and installs the rotating JSONL handler.
// Rotated files are always gzip'd (.jsonl.gz).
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

// Port returns the port.Logger adapter the application core depends on.
func Port() port.Logger { return adapter{} }

// adapter bridges the package-level logger to port.Logger.
type adapter struct{}

func (adapter) Event(name string, args ...any) { Event(name, args...) }
func (adapter) Info(msg string, args ...any)   { Info(msg, args...) }
func (adapter) Warn(msg string, args ...any)   { Warn(msg, args...) }
func (adapter) Error(msg string, args ...any)  { Error(msg, args...) }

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
