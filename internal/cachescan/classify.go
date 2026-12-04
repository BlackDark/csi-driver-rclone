package cachescan

import "time"

// State is what a Cache dir is to the node: in use, kept for its volume, or orphaned.
type State string

// States reported in csi_rclone_cache_* series.
const (
	// Mounted: a Mount Pod on this node uses the Cache.
	Mounted State = "mounted"
	// Unmounted: no Mount Pod uses it; without the PV list it may be Idle or Orphan.
	Unmounted State = "unmounted"
	// Idle: no Mount Pod uses it, but a PV of this driver still has its volume handle.
	Idle State = "idle"
	// Orphan: no Mount Pod and no PV; only an Inline Volume or a deleted PV left it.
	Orphan State = "orphan"
)

// States lists every State, for metrics that report zero for absent ones.
var States = []State{Mounted, Unmounted, Idle, Orphan}

// Classify places a Cache key; a nil pvKeys means the PV list is not known.
func Classify(key string, mounted, pvKeys map[string]bool) State {
	switch {
	case mounted[key]:
		return Mounted
	case pvKeys == nil:
		return Unmounted
	case pvKeys[key]:
		return Idle
	}
	return Orphan
}

// Removable reports an Orphan on this and the previous scan, fully read, with no
// pending uploads, and no write for at least removeAfter.
func Removable(d Dir, state State, orphanBefore bool, now time.Time, removeAfter time.Duration) bool {
	return removeAfter > 0 && state == Orphan && orphanBefore && d.Err == nil && !d.Dirty &&
		d.Inactive(now) >= removeAfter
}

// Inactive is the time since the last write; zero when nothing could be read.
func (d Dir) Inactive(now time.Time) time.Duration {
	if d.LastWrite.IsZero() {
		return 0
	}
	return now.Sub(d.LastWrite)
}

// Totals sum the Cache dirs of one State.
type Totals struct {
	Dirs, Dirty int
	Bytes       int64
	// MaxInactive is the longest time since the last write of any dir.
	MaxInactive time.Duration
}

// Summarize totals dirs by state; every State is present.
func Summarize(dirs []Dir, states map[string]State, now time.Time) map[State]Totals {
	out := make(map[State]Totals, len(States))
	for _, s := range States {
		out[s] = Totals{}
	}
	for _, d := range dirs {
		st := states[d.Key]
		t := out[st]
		t.Dirs++
		t.Bytes += d.Bytes
		if d.Dirty {
			t.Dirty++
		}
		t.MaxInactive = max(t.MaxInactive, d.Inactive(now))
		out[st] = t
	}
	return out
}
