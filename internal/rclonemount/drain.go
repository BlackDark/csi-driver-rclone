package rclonemount

import (
	"context"
	"time"

	"github.com/rclone/rclone/fs/rc"
)

// pendingUploads reads the VFS cache upload counters from vfs.Stats(). No disk cache
// (cache mode off) means writes were synchronous and nothing is pending.
func pendingUploads(stats rc.Params) int {
	s := parseVFSStats(stats)
	return s.uploading + s.queued
}

// drain polls stats until no uploads are pending; false means the timeout hit first.
func drain(ctx context.Context, stats func() rc.Params, timeout, poll time.Duration) bool {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	t := time.NewTicker(poll)
	defer t.Stop()
	for {
		if pendingUploads(stats()) == 0 {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-t.C:
		}
	}
}
