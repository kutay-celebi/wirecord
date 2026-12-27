// Command wirecord sends only Discord through Cloudflare WARP.
package main

import (
	"os"

	"wirecord/internal/i18n"
)

func main() {
	a := app{
		lang:     i18n.Detect(),
		in:       os.Stdin,
		out:      os.Stdout,
		errOut:   os.Stderr,
		commands: defaultCommands(),
	}
	os.Exit(a.run(os.Args[1:]))
}
