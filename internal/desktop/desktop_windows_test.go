package desktop

import (
	"os"
	"path/filepath"
	"testing"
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
