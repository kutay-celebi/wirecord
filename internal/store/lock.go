package store

import (
	"errors"
	"os"
	"path/filepath"
	"time"
)

const lockInterval = 200 * time.Millisecond

// ErrLocked means another wirecord process is changing the tunnel.
var ErrLocked = errors.New("another wirecord command is running")

var errHeld = errors.New("the lock is held")

// Lock prepares the folders and lets one process at a time change the tunnel.
// It waits up to limit for the others. Windows frees the lock when a process
// ends without calling release.
func (l Layout) Lock(limit time.Duration) (release func(), err error) {
	if err := l.Prepare(); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(filepath.Join(l.PrivateDir(), "lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	for deadline := time.Now().Add(limit); ; time.Sleep(lockInterval) {
		err := tryLock(file)
		if err == nil {
			return func() { _ = file.Close() }, nil
		}
		if !errors.Is(err, errHeld) || !time.Now().Before(deadline) {
			_ = file.Close()
			if errors.Is(err, errHeld) {
				err = ErrLocked
			}
			return nil, err
		}
	}
}
