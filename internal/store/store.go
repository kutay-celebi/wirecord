package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Layout names every file wirecord keeps under one root folder.
type Layout struct {
	Root string
}

func (l Layout) PrivateDir() string  { return filepath.Join(l.Root, "private") }
func (l Layout) ConfigPath() string  { return filepath.Join(l.PrivateDir(), "wirecord.conf") }
func (l Layout) AccountPath() string { return filepath.Join(l.PrivateDir(), "account.json") }
func (l Layout) StatePath() string   { return filepath.Join(l.Root, "state.json") }

// UntrustedFolderError means a folder already existed and someone other than
// an administrator could have put files in it.
type UntrustedFolderError struct {
	Path   string
	Reason string
}

func (e *UntrustedFolderError) Error() string {
	return fmt.Sprintf("%s cannot be trusted: %s", e.Path, e.Reason)
}

// State holds what status and doctor need without administrator rights, so it
// must never contain secrets.
type State struct {
	TargetSID         string `json:"target_sid"`
	Masking           string `json:"masking"`
	InstalledWiresock bool   `json:"installed_wiresock"`
	// PausedAt is when the guard last stopped or tried the tunnel because WARP
	// could not be reached. It is zero when the tunnel is not paused.
	PausedAt time.Time `json:"paused_at,omitzero"`
	// ManualStart is set when the user does not want wirecord to start with
	// the computer.
	ManualStart bool `json:"manual_start,omitempty"`
}

// ReadState returns an error matching fs.ErrNotExist before the first setup.
func (l Layout) ReadState() (State, error) {
	var state State
	data, err := readFile(l.StatePath())
	if err != nil {
		return state, err
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return State{}, fmt.Errorf("read %s: %w", l.StatePath(), err)
	}
	return state, nil
}

func (l Layout) WriteState(state State) error {
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return l.write(l.StatePath(), append(data, '\n'))
}

// ReadAccount returns an error matching fs.ErrNotExist when there is no account.
func (l Layout) ReadAccount() ([]byte, error) { return os.ReadFile(l.AccountPath()) }

func (l Layout) WriteAccount(data []byte) error { return l.write(l.AccountPath(), data) }

func (l Layout) ReadConfig() ([]byte, error) { return os.ReadFile(l.ConfigPath()) }

func (l Layout) WriteConfig(data []byte) error { return l.write(l.ConfigPath(), data) }

// HasConfig also works for users who may not read the configuration.
func (l Layout) HasConfig() (bool, error) {
	_, err := os.Stat(l.ConfigPath())
	switch {
	case err == nil, errors.Is(err, fs.ErrPermission):
		return true, nil
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	}
	return false, err
}

// RemoveFiles deletes everything under the root folder. It checks the folder
// first, because an administrator must not delete what another user put there.
func (l Layout) RemoveFiles() error {
	if _, err := os.Lstat(l.Root); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err := l.Prepare(); err != nil {
		return err
	}
	return os.RemoveAll(l.Root)
}

func (l Layout) write(path string, data []byte) error {
	if err := l.Prepare(); err != nil {
		return err
	}
	return replace(path, data)
}

// InstallProgram copies the running program to path. The tunnel's list names
// that copy, so path must be a place only administrators can change.
func InstallProgram(path string) error {
	source, err := os.Executable()
	if err != nil {
		return err
	}
	return copyProgram(source, path)
}

// IsThisProgram reports whether path is a copy of the running program. The
// error matches fs.ErrNotExist when there is no file.
func IsThisProgram(path string) (bool, error) {
	source, err := os.Executable()
	if err != nil {
		return false, err
	}
	return sameFile(source, path)
}

func sameFile(a, b string) (bool, error) {
	first, err := os.ReadFile(a)
	if err != nil {
		return false, err
	}
	second, err := os.ReadFile(b)
	return err == nil && bytes.Equal(first, second), err
}

func copyProgram(source, path string) error {
	program, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	// Windows cannot replace a program while it runs, for example when setup
	// was started from the copy itself.
	if current, err := os.ReadFile(path); err == nil && bytes.Equal(current, program) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return replace(path, program)
}

// replace swaps the file in one step, so a crash never leaves half a file. The
// temporary file sits in the same folder and inherits its access rules.
func replace(path string, data []byte) (err error) {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(f.Name()))
		}
	}()
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	return rename(f.Name(), path)
}
