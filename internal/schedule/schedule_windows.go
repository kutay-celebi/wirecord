package schedule

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// Install registers the tasks, or replaces them. guard and program are the two
// copies of wirecord, user is the ID of the user of the tunnel, and dir is a
// folder that only administrators can change; it holds the definitions for a
// moment.
func Install(guard, program, user, dir string) error {
	// Any user can create a task and would stay its owner.
	if err := Remove(); err != nil {
		return err
	}
	for _, task := range allTasks(guard, program, user) {
		if err := task.install(dir); err != nil {
			return fmt.Errorf("create the task %s: %w", task.name, err)
		}
	}
	return nil
}

func (t task) install(dir string) error {
	data, err := t.xml()
	if err != nil {
		return err
	}
	path := filepath.Join(dir, t.name+".xml")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}
	return errors.Join(schtasks("/Create", "/TN", t.name, "/XML", path, "/F"), os.Remove(path))
}

// Remove also succeeds when the tasks do not exist.
func Remove() error { return remove(allTasks("", "", "")) }

func remove(tasks []task) error {
	for _, task := range tasks {
		if schtasks("/Query", "/TN", task.name) != nil {
			continue
		}
		if err := schtasks("/Delete", "/TN", task.name, "/F"); err != nil {
			return fmt.Errorf("delete the task %s: %w", task.name, err)
		}
	}
	return nil
}

// GuardInstalled works without administrator rights.
func GuardInstalled() bool {
	for _, task := range guardTasks("") {
		if schtasks("/Query", "/TN", task.name) != nil {
			return false
		}
	}
	return true
}

// Start starts the task of an action, Tray or TrayLogon. It fails when the task
// does not exist or belongs to another user.
func Start(name string) error { return schtasks("/Run", "/TN", namePrefix+name) }

func schtasks(args ...string) error {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	command := exec.Command(filepath.Join(system, "schtasks.exe"), args...)
	command.SysProcAttr = &windows.SysProcAttr{HideWindow: true}
	return command.Run()
}
