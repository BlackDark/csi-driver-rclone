package node

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	k8stesting "k8s.io/client-go/testing"

	"github.com/BlackDark/csi-driver-rclone/internal/driver"
	"github.com/BlackDark/csi-driver-rclone/internal/mountpod"
)

// oldCache creates the Cache dir of volumeID, last written a week ago, and returns it.
func (h *harness) oldCache(t *testing.T, volumeID string, files map[string]string) string {
	t.Helper()
	dir := mountpod.CacheDir(h.srv.cfg.Pod.CacheRoot, volumeID)
	week := h.clk.Now().Add(-7 * 24 * time.Hour)
	for name, data := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	err := filepath.Walk(dir, func(p string, _ os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		return os.Chtimes(p, week, week)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func exists(t *testing.T, p string) bool {
	t.Helper()
	_, err := os.Stat(p)
	return err == nil
}

func cacheDirs(h *harness, state string) float64 {
	return testutil.ToFloat64(h.srv.deps.Metrics.cacheDirs.WithLabelValues(state))
}

func TestCacheScanWithoutPVListOnlyReports(t *testing.T) {
	h := newHarness(t)
	h.clk.SetTime(time.Now())
	h.srv.cfg.CacheScan.RemoveOrphansAfter = time.Hour
	h.publish(t, filepath.Join(h.dir, "t"))
	mounted := h.oldCache(t, "vol-1", map[string]string{"vfs/r/a": "a"})
	gone := h.oldCache(t, "vol-gone", map[string]string{"vfs/r/b": "bb"})

	h.srv.ScanCaches(context.Background())
	h.srv.ScanCaches(context.Background())

	if cacheDirs(h, "mounted") != 1 || cacheDirs(h, "unmounted") != 1 || cacheDirs(h, "orphan") != 0 {
		t.Errorf("mounted=%v unmounted=%v orphan=%v", cacheDirs(h, "mounted"), cacheDirs(h, "unmounted"), cacheDirs(h, "orphan"))
	}
	if !exists(t, mounted) || !exists(t, gone) {
		t.Error("a Cache was removed without the PV list")
	}
	if v := testutil.ToFloat64(h.srv.deps.Metrics.cacheScanTime); v != float64(h.clk.Now().Unix()) {
		t.Errorf("scan timestamp = %v", v)
	}
}

func TestCacheScanRemovesOnlyDueOrphans(t *testing.T) {
	h := newHarness(t)
	h.clk.SetTime(time.Now())
	h.srv.cfg.CacheScan.RemoveOrphansAfter = 24 * time.Hour
	h.srv.deps.PVCacheKeys = func() (map[string]bool, bool) {
		return PVCacheKeys([]*corev1.PersistentVolume{pv(driver.Name, "vol-idle"), pv("other.csi.example", "vol-gone")}), true
	}
	h.publish(t, filepath.Join(h.dir, "t"))
	mounted := h.oldCache(t, "vol-1", map[string]string{"vfs/r/a": "a"})
	idle := h.oldCache(t, "vol-idle", map[string]string{"vfs/r/a": "a"})
	orphan := h.oldCache(t, "vol-gone", map[string]string{"vfs/r/a": "a", "vfsMeta/r/a": `{"Dirty":false}`})
	dirty := h.oldCache(t, "csi-inline", map[string]string{"vfs/r/a": "a", "vfsMeta/r/a": `{"Dirty":true}`})
	stranger := filepath.Join(h.srv.cfg.Pod.CacheRoot, "lost+found")
	if err := os.MkdirAll(stranger, 0o750); err != nil {
		t.Fatal(err)
	}

	h.srv.ScanCaches(context.Background())
	if !exists(t, orphan) {
		t.Fatal("orphan removed on its first sighting")
	}
	if cacheDirs(h, "orphan") != 2 || cacheDirs(h, "idle") != 1 || cacheDirs(h, "mounted") != 1 {
		t.Errorf("orphan=%v idle=%v mounted=%v", cacheDirs(h, "orphan"), cacheDirs(h, "idle"), cacheDirs(h, "mounted"))
	}
	if v := testutil.ToFloat64(h.srv.deps.Metrics.cacheDirty.WithLabelValues("orphan")); v != 1 {
		t.Errorf("dirty orphans = %v", v)
	}

	h.srv.ScanCaches(context.Background())
	if exists(t, orphan) {
		t.Error("due orphan kept")
	}
	for name, p := range map[string]string{"mounted": mounted, "idle": idle, "dirty": dirty, "not a cache": stranger} {
		if !exists(t, p) {
			t.Errorf("%s Cache removed", name)
		}
	}
	if v := testutil.ToFloat64(h.srv.deps.Metrics.cacheRemovals.WithLabelValues(removalRemoved)); v != 1 {
		t.Errorf("removals = %v", v)
	}
	if cacheDirs(h, "orphan") != 1 {
		t.Errorf("removed orphan still reported: orphan=%v", cacheDirs(h, "orphan"))
	}
}

func TestCacheScanRemeasuresBeforeRemoving(t *testing.T) {
	h := newHarness(t)
	h.clk.SetTime(time.Now())
	h.srv.cfg.CacheScan.RemoveOrphansAfter = time.Hour
	dir := h.oldCache(t, "vol-gone", map[string]string{"vfs/r/a": "a"})
	var calls atomic.Int32
	h.srv.deps.PVCacheKeys = func() (map[string]bool, bool) {
		if calls.Add(1) == 2 {
			// The second scan has walked the dir; a write lands before the removal.
			if err := os.WriteFile(filepath.Join(dir, "vfs", "r", "b"), []byte("b"), 0o600); err != nil {
				t.Error(err)
			}
		}
		return map[string]bool{}, true
	}
	h.srv.ScanCaches(context.Background())
	h.srv.ScanCaches(context.Background())
	if !exists(t, dir) {
		t.Error("recently written orphan removed")
	}
}

func TestCacheScanKeepsStateOnListError(t *testing.T) {
	h := newHarness(t)
	h.srv.deps.PVCacheKeys = func() (map[string]bool, bool) { return map[string]bool{}, true }
	h.oldCache(t, "vol-gone", map[string]string{"vfs/r/a": "a"})
	h.srv.ScanCaches(context.Background())
	h.cs.PrependReactor("list", "pods", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, errors.New("apiserver down")
	})
	h.srv.ScanCaches(context.Background())
	if v := testutil.ToFloat64(h.srv.deps.Metrics.cacheScanErrors); v != 1 || !h.srv.orphansSeen[mountpod.CacheKey("vol-gone")] {
		t.Errorf("errors=%v orphansSeen=%v", v, h.srv.orphansSeen)
	}
}

func TestCacheScanRechecksBeforeRemoving(t *testing.T) {
	h := newHarness(t)
	h.clk.SetTime(time.Now())
	h.srv.cfg.CacheScan.RemoveOrphansAfter = time.Hour
	var calls atomic.Int32
	h.srv.deps.PVCacheKeys = func() (map[string]bool, bool) {
		if calls.Add(1) < 3 {
			return map[string]bool{}, true
		}
		// The PV was recreated between the scan and the removal.
		return PVCacheKeys([]*corev1.PersistentVolume{pv(driver.Name, "vol-back")}), true
	}
	dir := h.oldCache(t, "vol-back", map[string]string{"vfs/r/a": "a"})
	h.srv.ScanCaches(context.Background())
	h.srv.ScanCaches(context.Background())
	if !exists(t, dir) || calls.Load() != 3 {
		t.Errorf("exists=%v calls=%d", exists(t, dir), calls.Load())
	}
}

func pv(driverName, handle string) *corev1.PersistentVolume {
	return &corev1.PersistentVolume{Spec: corev1.PersistentVolumeSpec{PersistentVolumeSource: corev1.PersistentVolumeSource{
		CSI: &corev1.CSIPersistentVolumeSource{Driver: driverName, VolumeHandle: handle},
	}}}
}

// failRecheck makes the third pod list, the recheck under the lock in the second
// scan, fail or report a Mount Pod that started for the volume.
func (h *harness) failRecheck(volumeID string, withMountPod bool) {
	var lists atomic.Int32
	h.cs.PrependReactor("list", "pods", func(k8stesting.Action) (bool, runtime.Object, error) {
		if lists.Add(1) != 3 {
			return false, nil, nil
		}
		if !withMountPod {
			return true, nil, errors.New("apiserver down")
		}
		pod := corev1.Pod{}
		pod.Labels = mountpod.Labels("node-a", "id-started")
		pod.Labels[mountpod.LabelVolume] = mountpod.CacheKey(volumeID)
		return true, &corev1.PodList{Items: []corev1.Pod{pod}}, nil
	})
}

func TestCacheScanKeepsCacheWhenMountAppearsAtRecheck(t *testing.T) {
	h := newHarness(t)
	h.clk.SetTime(time.Now())
	h.srv.cfg.CacheScan.RemoveOrphansAfter = time.Hour
	h.srv.deps.PVCacheKeys = func() (map[string]bool, bool) { return map[string]bool{}, true }
	dir := h.oldCache(t, "vol-gone", map[string]string{"vfs/r/a": "a"})
	h.failRecheck("vol-gone", true)
	h.srv.ScanCaches(context.Background())
	h.srv.ScanCaches(context.Background())
	if !exists(t, dir) || cacheDirs(h, "mounted") != 1 || h.srv.orphansSeen[mountpod.CacheKey("vol-gone")] {
		t.Errorf("exists=%v mounted=%v orphansSeen=%v", exists(t, dir), cacheDirs(h, "mounted"), h.srv.orphansSeen)
	}
}

func TestCacheScanKeepsMeasureWhenRecheckFails(t *testing.T) {
	h := newHarness(t)
	h.clk.SetTime(time.Now())
	h.srv.cfg.CacheScan.RemoveOrphansAfter = time.Hour
	h.srv.deps.PVCacheKeys = func() (map[string]bool, bool) { return map[string]bool{}, true }
	dir := h.oldCache(t, "vol-gone", map[string]string{"vfs/r/a": "abc"})
	h.failRecheck("vol-gone", false)
	h.srv.ScanCaches(context.Background())
	h.srv.ScanCaches(context.Background())
	m := h.srv.deps.Metrics
	if !exists(t, dir) || testutil.ToFloat64(m.cacheScanErrors) != 1 || cacheDirs(h, "orphan") != 1 ||
		testutil.ToFloat64(m.cacheBytes.WithLabelValues("orphan")) <= 0 ||
		testutil.ToFloat64(m.cacheInactive.WithLabelValues("orphan")) < float64(6*24*3600) {
		t.Errorf("exists=%v errors=%v bytes=%v inactive=%v", exists(t, dir), testutil.ToFloat64(m.cacheScanErrors),
			testutil.ToFloat64(m.cacheBytes.WithLabelValues("orphan")), testutil.ToFloat64(m.cacheInactive.WithLabelValues("orphan")))
	}
}

// A mount that writes and finishes its teardown just as the recheck lists the mounts
// must still be seen: the measure has to come after the mount lookup.
func TestCacheScanMeasuresAfterMountLookup(t *testing.T) {
	h := newHarness(t)
	h.clk.SetTime(time.Now())
	h.srv.cfg.CacheScan.RemoveOrphansAfter = time.Hour
	h.srv.deps.PVCacheKeys = func() (map[string]bool, bool) { return map[string]bool{}, true }
	dir := h.oldCache(t, "vol-gone", map[string]string{"vfs/r/a": "a"})
	var lists atomic.Int32
	h.cs.PrependReactor("list", "pods", func(k8stesting.Action) (bool, runtime.Object, error) {
		if lists.Add(1) == 3 {
			if err := os.WriteFile(filepath.Join(dir, "vfs", "r", "last-write"), []byte("x"), 0o600); err != nil {
				t.Error(err)
			}
		}
		return false, nil, nil
	})
	h.srv.ScanCaches(context.Background())
	h.srv.ScanCaches(context.Background())
	if !exists(t, dir) {
		t.Error("Cache written during the recheck was removed")
	}
}
