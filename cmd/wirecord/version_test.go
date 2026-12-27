package main

import (
	"testing"

	"wirecord/internal/i18n"
)

func TestVersion(t *testing.T) {
	original := version
	t.Cleanup(func() { version = original })
	for _, v := range []string{"dev", "0.1.0"} {
		version = v
		code, out, errOut := runApp(i18n.Turkish, defaultCommands(), "version")
		if code != exitOK || out != "wirecord "+v+"\n" || errOut != "" {
			t.Errorf("code %d, stdout %q, stderr %q", code, out, errOut)
		}
	}
}
