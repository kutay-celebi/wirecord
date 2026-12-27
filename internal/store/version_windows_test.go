package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProgramVersion(t *testing.T) {
	// Every Windows has this program with properties.
	if version, err := ProgramVersion(filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")); err != nil || version == "" {
		t.Errorf("cmd.exe: %q, %v", version, err)
	}
	if version, err := ProgramVersion(filepath.Join(t.TempDir(), "missing.exe")); err == nil {
		t.Errorf("a missing file: %q", version)
	}
	plain := filepath.Join(t.TempDir(), "plain.exe")
	if err := os.WriteFile(plain, []byte("no program"), 0o600); err != nil {
		t.Fatal(err)
	}
	if version, err := ProgramVersion(plain); err == nil {
		t.Errorf("a file without properties: %q", version)
	}
	// A build of wirecord, such as from `mise run snapshot`.
	if path := os.Getenv("WIRECORD_PROGRAM"); path != "" {
		if version, err := ProgramVersion(path); err != nil || version != os.Getenv("WIRECORD_VERSION") {
			t.Errorf("%s: %q, %v", path, version, err)
		}
	}
}
