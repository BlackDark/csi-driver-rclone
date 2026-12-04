package cachescan

import (
	"errors"
	"testing"
	"time"
)

func TestClassify(t *testing.T) {
	mounted := map[string]bool{"m": true}
	pvs := map[string]bool{"m": true, "i": true}
	for key, want := range map[string]State{"m": Mounted, "i": Idle, "o": Orphan} {
		if got := Classify(key, mounted, pvs); got != want {
			t.Errorf("%s: %s, want %s", key, got, want)
		}
	}
	if got := Classify("o", mounted, nil); got != Unmounted {
		t.Errorf("without PV list: %s", got)
	}
	if got := Classify("o", mounted, map[string]bool{}); got != Orphan {
		t.Errorf("empty PV list: %s", got)
	}
}

func TestRemovable(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	day := 24 * time.Hour
	old := Dir{Key: "k", LastWrite: now.Add(-2 * day)}
	cases := map[string]struct {
		d            Dir
		state        State
		orphanBefore bool
		after        time.Duration
		want         bool
	}{
		"due":              {old, Orphan, true, day, true},
		"first sighting":   {old, Orphan, false, day, false},
		"removal off":      {old, Orphan, true, 0, false},
		"idle":             {old, Idle, true, day, false},
		"unmounted":        {old, Unmounted, true, day, false},
		"recent write":     {Dir{LastWrite: now.Add(-time.Hour)}, Orphan, true, day, false},
		"dirty":            {Dir{LastWrite: old.LastWrite, Dirty: true}, Orphan, true, day, false},
		"not fully read":   {Dir{LastWrite: old.LastWrite, Err: errors.New("eacces")}, Orphan, true, day, false},
		"exactly at limit": {Dir{LastWrite: now.Add(-day)}, Orphan, true, day, true},
	}
	for name, c := range cases {
		if got := Removable(c.d, c.state, c.orphanBefore, now, c.after); got != c.want {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}

func TestSummarize(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	dirs := []Dir{
		{Key: "a", Bytes: 10, LastWrite: now.Add(-time.Hour)},
		{Key: "b", Bytes: 5, LastWrite: now.Add(-3 * time.Hour), Dirty: true},
		{Key: "c", Bytes: 7, LastWrite: now},
	}
	got := Summarize(dirs, map[string]State{"a": Orphan, "b": Orphan, "c": Mounted}, now)
	if len(got) != len(States) {
		t.Fatalf("states: %v", got)
	}
	if o := got[Orphan]; o != (Totals{Dirs: 2, Dirty: 1, Bytes: 15, MaxInactive: 3 * time.Hour}) {
		t.Errorf("orphan: %+v", o)
	}
	if m := got[Mounted]; m.Dirs != 1 || m.Bytes != 7 || got[Idle] != (Totals{}) {
		t.Errorf("mounted %+v idle %+v", m, got[Idle])
	}
}
