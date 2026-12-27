package store

import (
	"errors"
	"os"
	"time"

	"golang.org/x/sys/windows"
)

const shareLimit = 2 * time.Second

// readFile and rename wait for each other. The tray app reads files that
// commands replace, and Windows refuses one while the other has the file open.
func readFile(path string) (data []byte, err error) {
	err = whileShared(func() error {
		data, err = os.ReadFile(path)
		return err
	})
	return data, err
}

func rename(from, to string) error {
	return whileShared(func() error { return os.Rename(from, to) })
}

func whileShared(try func() error) error {
	for deadline := time.Now().Add(shareLimit); ; time.Sleep(10 * time.Millisecond) {
		err := try()
		inUse := errors.Is(err, windows.ERROR_ACCESS_DENIED) || errors.Is(err, windows.ERROR_SHARING_VIOLATION)
		if !inUse || time.Now().After(deadline) {
			return err
		}
	}
}
