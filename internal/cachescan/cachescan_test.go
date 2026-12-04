package cachescan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rclone/rclone/vfs/vfscache"
)

const keyA, keyB = "0123456789abcdef", "fedcba9876543210"

func write(t *testing.T, path, data string, mtime time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, mtime, mtime); err != nil {
		t.Fatal(err)
	}
}

// metaJSON is what rclone writes for a cached item, so a renamed Dirty field in a
// new rclone fails here instead of silently disabling the dirty check.
func metaJSON(t *testing.T, dirty bool) string {
	t.Helper()
	b, err := json.Marshal(vfscache.Info{Size: 3, Dirty: dirty})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestListSkipsWhatIsNotACache(t *testing.T) {
	root := t.TempDir()
	old := time.Now().Add(-48 * time.Hour)
	write(t, filepath.Join(root, keyA, "vfs", "remote", "a.txt"), "abc", old)
	write(t, filepath.Join(root, "not-a-cache", "x"), "x", old)
	write(t, filepath.Join(root, keyB), "a file, not a dir", old)
	target := filepath.Join(t.TempDir(), "elsewhere")
	write(t, filepath.Join(target, "precious"), "keep", old)
	if err := os.Symlink(target, filepath.Join(root, "1111111111111111")); err != nil {
		t.Fatal(err)
	}
	dirs, err := List(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) != 1 || dirs[0].Key != keyA || dirs[0].Err != nil || dirs[0].Bytes <= 0 {
		t.Fatalf("dirs = %+v", dirs)
	}
	if dirs, err := List(filepath.Join(root, "missing")); err != nil || len(dirs) != 0 {
		t.Errorf("missing root: %v %v", dirs, err)
	}
}

func TestMeasureLastWriteIsNewestInTree(t *testing.T) {
	root := t.TempDir()
	newest := time.Now().Add(-time.Hour).Truncate(time.Second)
	write(t, filepath.Join(root, keyA, "vfs", "r", "old.txt"), "a", newest.Add(-24*time.Hour))
	write(t, filepath.Join(root, keyA, "vfs", "r", "deep", "new.txt"), "b", newest)
	for _, d := range []string{filepath.Join(root, keyA, "vfs", "r", "deep"), filepath.Join(root, keyA, "vfs", "r"),
		filepath.Join(root, keyA, "vfs"), filepath.Join(root, keyA)} {
		if err := os.Chtimes(d, newest.Add(-48*time.Hour), newest.Add(-48*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	if d, _ := Measure(root, keyA); !d.LastWrite.Equal(newest) {
		t.Errorf("LastWrite = %v, want %v", d.LastWrite, newest)
	}
}

func TestMeasureDirty(t *testing.T) {
	now := time.Now()
	for name, c := range map[string]struct {
		meta  []string
		dirty bool
	}{
		"clean":          {[]string{metaJSON(t, false), metaJSON(t, false)}, false},
		"one dirty":      {[]string{metaJSON(t, false), metaJSON(t, true)}, true},
		"corrupt":        {[]string{"{not json"}, true},
		"no Dirty field": {[]string{`{"Size":3}`}, true},
		"no metadata":    {nil, false},
	} {
		root := t.TempDir()
		write(t, filepath.Join(root, keyA, "vfs", "r", "data"), "abc", now)
		for i, m := range c.meta {
			write(t, filepath.Join(root, keyA, "vfsMeta", "r", string(rune('a'+i))), m, now)
		}
		if d, _ := Measure(root, keyA); d.Dirty != c.dirty || d.Err != nil {
			t.Errorf("%s: dirty = %v err = %v, want %v", name, d.Dirty, d.Err, c.dirty)
		}
	}
}

func TestMeasureUnreadableIsDirty(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads everything")
	}
	root := t.TempDir()
	sub := filepath.Join(root, keyA, "vfs", "locked")
	write(t, filepath.Join(sub, "x"), "x", time.Now())
	if err := os.Chmod(sub, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(sub, 0o750) })
	if d, _ := Measure(root, keyA); d.Err == nil || !d.Dirty {
		t.Errorf("unreadable dir: %+v", d)
	}
}

func TestMeasureDoesNotFollowSymlinks(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	write(t, filepath.Join(root, keyA, "vfs", "r", "a"), "a", now)
	outside := t.TempDir()
	write(t, filepath.Join(outside, "big"), string(make([]byte, 1<<20)), now)
	write(t, filepath.Join(outside, "meta"), metaJSON(t, true), now)
	if err := os.Symlink(outside, filepath.Join(root, keyA, "vfs", "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, keyA, "vfsMeta", "r"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "meta"), filepath.Join(root, keyA, "vfsMeta", "r", "a")); err != nil {
		t.Fatal(err)
	}
	d, ok := Measure(root, keyA)
	if !ok || d.Err != nil || d.Dirty || d.Bytes >= 1<<20 {
		t.Errorf("followed a symlink: %+v", d)
	}
	if _, err := os.Stat(filepath.Join(outside, "big")); err != nil {
		t.Error(err)
	}
}

func TestMeasureMissingDir(t *testing.T) {
	if d, ok := Measure(t.TempDir(), keyA); ok {
		t.Errorf("missing dir measured: %+v", d)
	}
}
