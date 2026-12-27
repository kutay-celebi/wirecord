//go:build !windows

package main

import "errors"

func thisComputer() (computer, error) {
	return nil, errors.New("wirecord works only on Windows")
}
