//go:build !windows

package store

import "os"

// Prepare exists on other systems only so that the shared code can be tested.
func (l Layout) Prepare() error {
	return os.MkdirAll(l.PrivateDir(), 0o700)
}
