package store

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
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
	want := State{TargetSID: "S-1-5-21-1", Masking: "plain", InstalledWiresock: true, CompletedSteps: []string{"wiresock"}}
	for _, state := range []State{{TargetSID: strings.Repeat("long", 100)}, want} {
		if err := l.WriteState(state); err != nil {
			t.Fatal(err)
		}
	}
	got, err := l.ReadState()
	if err != nil || !reflect.DeepEqual(got, want) {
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
}
