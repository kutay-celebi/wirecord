package desktop

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestCreateShortcut(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Çağrı.lnk")
	for range 2 { // The second one replaces the first.
		if err := createShortcut(path, `C:\Windows\System32\cmd.exe`); err != nil {
			t.Fatal(err)
		}
	}
	if info, err := os.Stat(path); err != nil || info.Size() == 0 {
		t.Errorf("shortcut %v, %v", info, err)
	}
}

func TestNotifiedVersion(t *testing.T) {
	original := notifiedKey
	notifiedKey = `SOFTWARE\wirecord-test`
	defer func() { notifiedKey = original }()
	if err := ForgetNotifiedVersion(); err != nil || NotifiedVersion() != "" {
		t.Fatalf("without a version: %q, %v", NotifiedVersion(), err)
	}
	for _, version := range []string{"0.2.0", "0.3.0"} {
		if err := SetNotifiedVersion(version); err != nil || NotifiedVersion() != version {
			t.Errorf("%q, %v, want %q", NotifiedVersion(), err, version)
		}
	}
	if err := ForgetNotifiedVersion(); err != nil || NotifiedVersion() != "" {
		t.Errorf("after forgetting: %q, %v", NotifiedVersion(), err)
	}
}

// TestNotice shows a real notification and closes it after WIRECORD_SHOW_NOTICE,
// for example 30s. The shortcut gets the icon of WIRECORD_PROGRAM.
func TestNotice(t *testing.T) {
	duration, err := time.ParseDuration(os.Getenv("WIRECORD_SHOW_NOTICE"))
	if err != nil {
		t.Skip("WIRECORD_SHOW_NOTICE is not set")
	}
	original := appID
	appID = "wirecord-test"
	defer func() { appID = original }()
	notice := Notice{Title: "wirecord 0.2.0 (test)", Text: "This is a test and can be ignored.", Open: "Open", Close: "Close", Page: "https://example.com/"}

	programs, err := windows.KnownFolderPath(windows.FOLDERID_Programs, 0)
	if err != nil {
		t.Fatal(err)
	}
	shortcut := filepath.Join(programs, "wirecord-test.lnk")
	defer func() { _ = os.Remove(shortcut) }()
	if err := createShortcut(shortcut, os.Getenv("WIRECORD_PROGRAM")); err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Second) // Windows needs a moment to find a new shortcut.
	if err := notice.Show(); err != nil {
		t.Fatal(err)
	}
	t.Log("shown")
	time.Sleep(duration)
	CloseNotice()
	t.Log("closed")
	time.Sleep(3 * time.Second)
}
