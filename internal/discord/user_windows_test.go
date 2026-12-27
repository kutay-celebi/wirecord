package discord

import (
	"os"
	"strings"
	"testing"
)

func TestUserLookup(t *testing.T) {
	running, err := RunningUser()
	if err != nil {
		t.Fatal(err)
	}
	profile, err := ProfileDir(running.SID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.EqualFold(profile, os.Getenv("USERPROFILE")) {
		t.Errorf("profile = %q, want %q", profile, os.Getenv("USERPROFILE"))
	}
	signedIn, err := SignedInUser()
	if err != nil {
		t.Fatal(err)
	}
	if signedIn != running {
		t.Errorf("signed in %+v, running as %+v", signedIn, running)
	}
	folders, err := Folders(profile)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("installed: %q", Installed(folders, HasMatch))
}

func TestProfileDirRejectsOtherAccounts(t *testing.T) {
	for _, sid := range []string{"", `..\x`, "S-1-5-18", "S-1-5-32-544", "S-1-5-21-1-2-3-4"} {
		if path, err := ProfileDir(sid); err == nil {
			t.Errorf("ProfileDir(%q) = %q, want an error", sid, path)
		}
	}
}
