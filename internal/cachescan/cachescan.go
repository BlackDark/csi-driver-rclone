// Package cachescan measures the hostPath Caches under cacheRoot and decides which
// Orphaned Caches may be removed (docs/operations.md#cache-scan-and-orphaned-caches).
package cachescan

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

// metaDir is where rclone's VFS keeps one JSON file per cached item.
const metaDir = "vfsMeta"

// keyPattern matches mountpod.CacheKey; nothing else under cacheRoot is touched.
var keyPattern = regexp.MustCompile(`^[0-9a-f]{16}$`)

// Dir is one Cache dir: its Cache key, disk usage, last write and pending uploads.
type Dir struct {
	Key       string
	Bytes     int64
	LastWrite time.Time
	// Dirty: an item holds data rclone has not uploaded, or its metadata is unreadable.
	Dirty bool
	// Err is set when the dir could not be fully read; Bytes and LastWrite are partial.
	Err error
}

// List measures every Cache dir directly under root. Symlinks, names that are not a
// Cache key and dirs removed meanwhile are skipped. A missing root is empty.
func List(root string) ([]Dir, error) {
	entries, err := os.ReadDir(root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read cache root: %w", err)
	}
	var out []Dir
	for _, e := range entries {
		if !e.IsDir() || !keyPattern.MatchString(e.Name()) {
			continue
		}
		if d, ok := Measure(root, e.Name()); ok {
			out = append(out, d)
		}
	}
	return out, nil
}

var errGone = errors.New("cache dir gone")

// Measure walks one Cache dir without following symlinks; ok is false when the dir
// does not exist. Entries removed during the walk, as rclone's cleaner does in a live
// Cache, are skipped.
func Measure(root, key string) (d Dir, ok bool) {
	d = Dir{Key: key}
	dir := filepath.Join(root, key)
	d.Err = filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if err == nil {
			var info fs.FileInfo
			info, err = e.Info()
			if err == nil {
				d.add(dir, path, e, info)
				return nil
			}
		}
		switch {
		case !errors.Is(err, fs.ErrNotExist):
			return err
		case path == dir:
			return errGone
		}
		return nil
	})
	if errors.Is(d.Err, errGone) {
		return d, false
	}
	if d.Err != nil {
		d.Dirty = true
	}
	return d, true
}

func (d *Dir) add(dir, path string, e fs.DirEntry, info fs.FileInfo) {
	d.Bytes += diskUsage(info)
	if info.ModTime().After(d.LastWrite) {
		d.LastWrite = info.ModTime()
	}
	if e.Type().IsRegular() && !d.Dirty && inMeta(dir, path) {
		d.Dirty = itemDirty(path)
	}
}

func diskUsage(info fs.FileInfo) int64 {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return st.Blocks * 512
	}
	return info.Size()
}

func inMeta(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && strings.HasPrefix(rel, metaDir+string(filepath.Separator))
}

// itemDirty reads rclone's vfscache.Info JSON. A missing Dirty field means the format
// changed, so it counts as dirty, like unreadable metadata. An item removed meanwhile
// has nothing left to upload.
func itemDirty(path string) bool {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false
	}
	if err != nil {
		return true
	}
	var info struct{ Dirty *bool }
	if err := json.Unmarshal(b, &info); err != nil || info.Dirty == nil {
		return true
	}
	return *info.Dirty
}
