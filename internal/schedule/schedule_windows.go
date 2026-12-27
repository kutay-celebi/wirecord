package schedule

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// Install registers the tasks, or replaces them. dir is a folder that only
// administrators can change; it holds the definitions for a moment.
func Install(program, dir string) error {
	for _, task := range tasks(program) {
		data, err := task.xml()
		if err != nil {
			return err
		}
		path := filepath.Join(dir, task.name+".xml")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			return err
		}
		err = schtasks("/Create", "/TN", task.name, "/XML", path, "/F")
		if err = errors.Join(err, os.Remove(path)); err != nil {
			return fmt.Errorf("create the task %s: %w", task.name, err)
		}
	}
	return nil
}

// Remove also succeeds when the tasks do not exist.
func Remove() error {
	for _, task := range tasks("") {
		if schtasks("/Query", "/TN", task.name) != nil {
			continue
		}
		if err := schtasks("/Delete", "/TN", task.name, "/F"); err != nil {
			return fmt.Errorf("delete the task %s: %w", task.name, err)
		}
	}
	return nil
}

// Installed works without administrator rights.
func Installed() bool {
	for _, task := range tasks("") {
		if schtasks("/Query", "/TN", task.name) != nil {
			return false
		}
	}
	return true
}

func schtasks(args ...string) error {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	command := exec.Command(filepath.Join(system, "schtasks.exe"), args...)
	command.SysProcAttr = &windows.SysProcAttr{HideWindow: true}
	return command.Run()
}
