package node

import (
	"context"
	"os"
	"path/filepath"
	"time"

	corev1 "k8s.io/api/core/v1"

	"github.com/BlackDark/csi-driver-rclone/internal/cachescan"
	"github.com/BlackDark/csi-driver-rclone/internal/driver"
	"github.com/BlackDark/csi-driver-rclone/internal/mountpod"
)

// CacheScanConfig sets the Cache scan of cacheRoot.
type CacheScanConfig struct {
	// Interval between scans; zero or less turns the scan off.
	Interval time.Duration
	// RemoveOrphansAfter removes Orphaned Caches with no write for this long; zero
	// keeps them. It needs Deps.PVCacheKeys.
	RemoveOrphansAfter time.Duration
}

// RunCacheScans scans cacheRoot now and every Interval until ctx is done.
func (s *Server) RunCacheScans(ctx context.Context) {
	if s.cfg.CacheScan.Interval <= 0 {
		return
	}
	for {
		s.ScanCaches(ctx)
		select {
		case <-ctx.Done():
			return
		case <-s.deps.Clock.After(s.cfg.CacheScan.Interval):
		}
	}
}

// ScanCaches measures the Cache dirs, reports them in the metrics and removes the
// Orphaned Caches that are due. Only the RunCacheScans goroutine calls it.
func (s *Server) ScanCaches(ctx context.Context) {
	dirs, err := cachescan.List(s.cfg.Pod.CacheRoot)
	if err != nil {
		s.cacheScanFailed("list cache root", err)
		return
	}
	mounted, err := s.mountedCacheKeys(ctx)
	if err != nil {
		s.cacheScanFailed("list mount pods", err)
		return
	}
	pvKeys := s.pvCacheKeys()
	now := s.deps.Clock.Now()
	states := make(map[string]cachescan.State, len(dirs))
	orphans := map[string]bool{}
	kept := dirs[:0]
	for _, d := range dirs {
		if d.Err != nil {
			s.cacheScanFailed("measure cache "+d.Key, d.Err)
		}
		st := cachescan.Classify(d.Key, mounted, pvKeys)
		if st == cachescan.Orphan && cachescan.Removable(d, st, s.orphansSeen[d.Key], now, s.cfg.CacheScan.RemoveOrphansAfter) {
			var removed bool
			if d, st, removed = s.removeOrphan(ctx, d); removed {
				continue
			}
		}
		if st == cachescan.Orphan {
			if !s.orphansSeen[d.Key] {
				s.deps.Log.Info("orphaned cache", "key", d.Key, "bytes", d.Bytes,
					"inactive", d.Inactive(now).Round(time.Second), "dirty", d.Dirty)
			}
			orphans[d.Key] = true
		}
		states[d.Key] = st
		kept = append(kept, d)
	}
	s.orphansSeen = orphans
	s.deps.Metrics.cacheScanned(cachescan.Summarize(kept, states, now), s.deps.Clock.Now())
}

func (s *Server) cacheScanFailed(what string, err error) {
	s.deps.Log.Warn("cache scan: "+what, "err", err)
	s.deps.Metrics.cacheScanErrors.Inc()
}

// pvCacheKeys is nil when orphan detection is off or the PV list is not synced.
func (s *Server) pvCacheKeys() map[string]bool {
	if s.deps.PVCacheKeys == nil {
		return nil
	}
	keys, ok := s.deps.PVCacheKeys()
	if !ok {
		return nil
	}
	return keys
}

// mountedCacheKeys are the Cache keys of this node's mounts and Mount Pods, including
// ones starting or stopping.
func (s *Server) mountedCacheKeys(ctx context.Context) (map[string]bool, error) {
	out := map[string]bool{}
	s.mu.Lock()
	for _, m := range s.mounts {
		if m.volumeID != "" {
			out[mountpod.CacheKey(m.volumeID)] = true
		}
	}
	s.mu.Unlock()
	pods, err := s.deps.Kube.ListPods(ctx, MountPodSelector(s.cfg.NodeID))
	if err != nil {
		return nil, err
	}
	for _, p := range pods {
		if k := p.Labels[mountpod.LabelVolume]; k != "" {
			out[k] = true
		}
	}
	return out, nil
}

// removeOrphan deletes an Orphaned Cache under the volume lock, which a publish holds
// while it prepares the Cache dir. Under the lock it classifies and measures the dir
// again, since it may have been used since the scan read it; it returns that result,
// or the scan's own when the recheck fails. The mounts are read before the measure: a
// mount stopping after the measure could otherwise have written to the Cache unseen.
func (s *Server) removeOrphan(ctx context.Context, scanned cachescan.Dir) (cachescan.Dir, cachescan.State, bool) {
	key := scanned.Key
	unlock := s.locks.lock(cacheLockKey(key))
	defer unlock()
	mounted, err := s.mountedCacheKeys(ctx)
	if err != nil {
		s.cacheScanFailed("recheck mount pods", err)
		return scanned, cachescan.Orphan, false
	}
	d, ok := cachescan.Measure(s.cfg.Pod.CacheRoot, key)
	if !ok {
		return d, cachescan.Orphan, true
	}
	st := cachescan.Classify(key, mounted, s.pvCacheKeys())
	now := s.deps.Clock.Now()
	if !cachescan.Removable(d, st, true, now, s.cfg.CacheScan.RemoveOrphansAfter) {
		return d, st, false
	}
	dir := filepath.Join(s.cfg.Pod.CacheRoot, key)
	if err := os.RemoveAll(dir); err != nil {
		s.deps.Log.Warn("remove orphaned cache", "dir", dir, "err", err)
		s.deps.Metrics.cacheRemovals.WithLabelValues(removalError).Inc()
		return d, st, false
	}
	s.deps.Log.Info("removed orphaned cache", "dir", dir, "bytes", d.Bytes,
		"inactive", d.Inactive(now).Round(time.Second))
	s.deps.Metrics.cacheRemovals.WithLabelValues(removalRemoved).Inc()
	return d, st, true
}

// PVCacheKeys are the Cache keys of the PVs served by this driver.
func PVCacheKeys(pvs []*corev1.PersistentVolume) map[string]bool {
	out := map[string]bool{}
	for _, pv := range pvs {
		if c := pv.Spec.CSI; c != nil && c.Driver == driver.Name {
			out[mountpod.CacheKey(c.VolumeHandle)] = true
		}
	}
	return out
}
