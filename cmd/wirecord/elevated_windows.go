package main

import (
	"bufio"

	"wirecord/internal/elevate"
)

// runForOtherTerminal runs a privileged command for the process that started
// this one and shows everything in that process's terminal.
func (a *app) runForOtherTerminal(channel string, args []string) int {
	in, out, errOut, err := elevate.Attach(channel)
	if err != nil {
		return a.finish(err)
	}
	a.in, a.out, a.errOut = bufio.NewReader(in), out, errOut
	return a.runPrivileged(args)
}
