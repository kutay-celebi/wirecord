//go:build !windows

package store

import (
	"path/filepath"
	"testing"
)

func newLayout(t *testing.T) Layout {
	return Layout{Root: filepath.Join(t.TempDir(), "wirecord")}
}
