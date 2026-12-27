//go:build !windows

package store

import "os"

func readFile(path string) ([]byte, error) { return os.ReadFile(path) }

func rename(from, to string) error { return os.Rename(from, to) }
