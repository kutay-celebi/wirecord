//go:build !windows

package main

func (a *app) runForOtherTerminal(string, []string) int { return exitUsage }
