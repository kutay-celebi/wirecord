// Command wirecord sends only Discord through Cloudflare WARP.
package main

import (
	"bufio"
	"os"

	"wirecord/internal/elevate"
	"wirecord/internal/i18n"
)

func main() {
	a := app{
		lang:     i18n.Detect(),
		in:       bufio.NewReader(os.Stdin),
		out:      os.Stdout,
		errOut:   os.Stderr,
		commands: defaultCommands(),
	}
	computer, err := thisComputer()
	if err != nil {
		os.Exit(a.finish(err))
	}
	a.computer = computer
	if len(os.Args) > 2 && os.Args[1] == elevate.Command {
		os.Exit(a.runForOtherTerminal(os.Args[2], os.Args[3:]))
	}
	os.Exit(a.run(os.Args[1:]))
}
