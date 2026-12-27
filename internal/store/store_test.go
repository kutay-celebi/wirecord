package store

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReadStateBeforeSetup(t *testing.T) {
	_, err := Layout{Root: filepath.Join(t.TempDir(), "wirecord")}.ReadState()
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v, want fs.ErrNotExist", err)
	}
}

func TestReadStateRejectsBrokenFile(t *testing.T) {
	l := Layout{Root: t.TempDir()}
	if err := os.WriteFile(l.StatePath(), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := l.ReadState(); err == nil || !strings.Contains(err.Error(), l.StatePath()) {
		t.Errorf("err = %v, want it to name the file", err)
	}
}

func TestWritesReplaceFilesCompletely(t *testing.T) {
	l := newLayout(t)
	want := State{TargetSID: "S-1-5-21-1", Masking: "plain", InstalledWiresock: true}
	for _, state := range []State{{TargetSID: strings.Repeat("long", 100)}, want} {
		if err := l.WriteState(state); err != nil {
			t.Fatal(err)
		}
	}
	got, err := l.ReadState()
	if err != nil || got != want {
		t.Errorf("state = %+v, %v, want %+v", got, err, want)
	}
	if err := errors.Join(l.WriteAccount([]byte("a")), l.WriteConfig([]byte("c"))); err != nil {
		t.Fatal(err)
	}
	if data, err := l.ReadAccount(); err != nil || string(data) != "a" {
		t.Errorf("account = %q, %v", data, err)
	}
	for dir, want := range map[string]int{l.Root: 2, l.PrivateDir(): 2} {
		if entries, err := os.ReadDir(dir); err != nil || len(entries) != want {
			t.Errorf("%s has %d entries, %v, want %d", dir, len(entries), err, want)
		}
	}
	if data, err := l.ReadConfig(); err != nil || string(data) != "c" {
		t.Errorf("config = %q, %v", data, err)
	}
	if found, err := l.HasConfig(); err != nil || !found {
		t.Errorf("HasConfig = %t, %v, want true", found, err)
	}
	for range 2 {
		if err := l.RemoveFiles(); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Lstat(l.Root); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("the folder is still there: %v", err)
		}
	}
	if found, err := l.HasConfig(); err != nil || found {
		t.Errorf("HasConfig = %t, %v, want false", found, err)
	}
}

func TestCopyProgram(t *testing.T) {
	dir := t.TempDir()
	source, path := filepath.Join(dir, "new.exe"), filepath.Join(dir, "wirecord", "wirecord.exe")
	for _, version := range []string{"first version", "second"} {
		if err := os.WriteFile(source, []byte(version), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := copyProgram(source, path); err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile(path); err != nil || string(got) != version {
			t.Errorf("copy = %q, %v, want %q", got, err, version)
		}
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(copyProgram(source, path), copyProgram(path, path)); err != nil {
		t.Fatal(err)
	}
	if after, err := os.Stat(path); err != nil || !os.SameFile(before, after) {
		t.Errorf("an identical copy was replaced (%v)", err)
	}
	if files, err := os.ReadDir(filepath.Dir(path)); err != nil || len(files) != 1 {
		t.Errorf("files left = %v, %v", files, err)
	}
}

func TestLock(t *testing.T) {
	l := newLayout(t)
	release, err := l.Lock(0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Lock(0); !errors.Is(err, ErrLocked) {
		t.Errorf("second lock: %v, want ErrLocked", err)
	}
	time.AfterFunc(2*lockInterval, release)
	release, err = l.Lock(20 * lockInterval)
	if err != nil {
		t.Fatalf("the lock was not passed on: %v", err)
	}
	release()
	if err := l.RemoveFiles(); err != nil {
		t.Error(err)
	}
}
