package schedule

import (
	"os/exec"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// Any user can take the name of a task before setup and would keep control of
// it. The test needs administrator rights and a computer without wirecord.
func TestInstallReplacesATaskOfTheSameName(t *testing.T) {
	if !windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("needs administrator rights")
	}
	for _, task := range allTasks("", "", "") {
		if schtasks("/Query", "/TN", task.name) == nil {
			t.Skipf("this computer already has the task %s", task.name)
		}
	}
	t.Cleanup(func() {
		if err := Remove(); err != nil {
			t.Error(err)
		}
	})
	const name = namePrefix + "up"
	if err := schtasks("/Create", "/TN", name, "/TR", "foreign.exe", "/SC", "ONCE", "/ST", "00:00"); err != nil {
		t.Fatal(err)
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	if err := Install(`C:\missing\guard.exe`, `C:\missing\program.exe`, user.User.Sid.String(), t.TempDir()); err != nil {
		t.Fatal(err)
	}
	definition, err := exec.Command("schtasks.exe", "/Query", "/TN", name, "/XML").Output()
	if err != nil {
		t.Fatal(err)
	}
	if text := string(definition); strings.Contains(text, "foreign.exe") || !strings.Contains(text, `C:\missing\program.exe`) {
		t.Errorf("definition:\n%s", text)
	}
}
