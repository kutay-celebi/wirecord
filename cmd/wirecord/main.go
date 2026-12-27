// Command wirecord sends only Discord through Cloudflare WARP.
package main

import (
	"os"

	"wirecord/internal/elevate"
	"wirecord/internal/i18n"
)

func main() {
	a := newApp(i18n.Detect(), os.Stdin, os.Stdout, os.Stderr, nil)
	doubleClicked := useDesktop(a)
	computer, err := thisComputer()
	if err != nil {
		os.Exit(a.finish(err))
	}
	a.computer = computer
	if len(os.Args) > 2 && os.Args[1] == elevate.Command {
		os.Exit(a.runForOtherTerminal(os.Args[2], os.Args[3:]))
	}
	if doubleClicked {
		os.Exit(a.finish(open(a)))
	}
	os.Exit(a.run(os.Args[1:]))
}
