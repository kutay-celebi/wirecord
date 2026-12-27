package main

import "fmt"

// version is set by GoReleaser.
var version = "dev"

func printVersion(a *app) error {
	fmt.Fprintln(a.out, "wirecord", version)
	return nil
}
