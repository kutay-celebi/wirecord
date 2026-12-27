package main

import (
	"testing"

	"wirecord/internal/i18n"
)

// setVersion lasts until the end of the test.
func setVersion(t *testing.T, v string) {
	original := version
	t.Cleanup(func() { version = original })
	version = v
}

func TestVersion(t *testing.T) {
	for _, v := range []string{"dev", "0.1.0"} {
		setVersion(t, v)
		code, out, errOut := runApp(i18n.Turkish, defaultCommands(), "version")
		if code != exitOK || out != "wirecord "+v+"\n" || errOut != "" {
			t.Errorf("code %d, stdout %q, stderr %q", code, out, errOut)
		}
	}
}
