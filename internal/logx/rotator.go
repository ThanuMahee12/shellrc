package logx

import (
	"compress/gzip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// rotator is an io.Writer that keeps an active log file and, when it would
// exceed maxBytes, gzips it into a dated archive tree:
//
//	<dir>/<name>                                         active
//	<archive>/<YYYY>/<YYYYMMDD>/<base>-<ts><ext>.gz      rotated (gzip)
//
// Archives older than maxAge are pruned, and emptied dated directories removed.
// It is safe for concurrent writes (slog emits one Write per record).
type rotator struct {
	mu       sync.Mutex
	dir      string        // active log directory
	name     string        // active file name, e.g. "event_log.jsonl"
	archive  string        // archive root, e.g. ".../logs/archives"
	maxBytes int64         // rotate threshold
	maxAge   time.Duration // archive retention (<=0 disables pruning)

	f    *os.File
	size int64
}

func newRotator(dir, name, archive string, maxBytes int64, maxAge time.Duration) (*rotator, error) {
	r := &rotator{dir: dir, name: name, archive: archive, maxBytes: maxBytes, maxAge: maxAge}
	if err := r.open(); err != nil {
		return nil, err
	}
	return r, nil
}

// Write appends p, rotating first if it would push the file past maxBytes.
func (r *rotator) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.f == nil {
		if err := r.open(); err != nil {
			return 0, err
		}
	}
	if r.size > 0 && r.size+int64(len(p)) > r.maxBytes {
		if err := r.rotate(); err != nil {
			return 0, err
		}
	}
	n, err := r.f.Write(p)
	r.size += int64(n)
	return n, err
}

// open opens (creating) the active file for appending and records its size.
func (r *rotator) open() error {
	if err := os.MkdirAll(r.dir, 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(r.dir, r.name), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	r.f = f
	r.size = info.Size()
	return nil
}

// rotate closes the active file, gzips it under archives/YYYY/YYYYMMDD with a
// timestamped name, reopens a fresh active file, and prunes old archives.
func (r *rotator) rotate() error {
	if r.f != nil {
		r.f.Close()
		r.f = nil
	}
	src := filepath.Join(r.dir, r.name)
	if _, err := os.Stat(src); err != nil {
		if os.IsNotExist(err) {
			return r.open()
		}
		return err
	}

	now := time.Now()
	destDir := filepath.Join(r.archive, now.Format("2006"), now.Format("20060102"))
	if err := os.MkdirAll(destDir, 0o700); err != nil {
		return err
	}
	ext := filepath.Ext(r.name)
	base := strings.TrimSuffix(r.name, ext)
	dest := filepath.Join(destDir, fmt.Sprintf("%s-%s%s.gz", base, now.Format("20060102-150405"), ext))

	if err := gzipFile(src, dest); err != nil {
		return err
	}
	if err := os.Remove(src); err != nil {
		return err
	}
	if err := r.open(); err != nil {
		return err
	}
	r.prune()
	return nil
}

// gzipFile writes a gzip-compressed copy of src to dest.
func gzipFile(src, dest string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer out.Close()

	gz := gzip.NewWriter(out)
	if _, err := io.Copy(gz, in); err != nil {
		gz.Close()
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	return out.Sync()
}

// prune deletes archived files older than maxAge and removes emptied dirs.
func (r *rotator) prune() {
	if r.maxAge <= 0 {
		return
	}
	cutoff := time.Now().Add(-r.maxAge)
	filepath.WalkDir(r.archive, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, e := d.Info(); e == nil && info.ModTime().Before(cutoff) {
			os.Remove(path)
		}
		return nil
	})
	removeEmptyDirs(r.archive)
}

// Close closes the active file.
func (r *rotator) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.f != nil {
		err := r.f.Close()
		r.f = nil
		return err
	}
	return nil
}

// removeEmptyDirs removes empty directories under root (deepest first). root
// itself is kept. Non-empty dirs fail os.Remove and are left untouched.
func removeEmptyDirs(root string) {
	var dirs []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			dirs = append(dirs, p)
		}
		return nil
	})
	for i := len(dirs) - 1; i >= 0; i-- {
		if dirs[i] != root {
			os.Remove(dirs[i])
		}
	}
}
