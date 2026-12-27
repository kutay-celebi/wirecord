package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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
	TargetSID         string   `json:"target_sid"`
	Masking           string   `json:"masking"`
	InstalledWiresock bool     `json:"installed_wiresock"`
	CompletedSteps    []string `json:"completed_steps"`
}

// ReadState returns an error matching fs.ErrNotExist before the first setup.
func (l Layout) ReadState() (State, error) {
	var state State
	data, err := os.ReadFile(l.StatePath())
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

func (l Layout) WriteConfig(data []byte) error { return l.write(l.ConfigPath(), data) }

// write replaces path in one step, so a crash never leaves half a file. The
// temporary file sits in the same folder and inherits its access rules.
func (l Layout) write(path string, data []byte) (err error) {
	if err := l.Prepare(); err != nil {
		return err
	}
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
	return os.Rename(f.Name(), path)
}
