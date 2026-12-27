package store

import (
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"wirecord/internal/i18n"
)

func TestResult(t *testing.T) {
	l := newLayout(t)
	if got := l.ReadResult("up"); got.Run != 0 || got.Done {
		t.Errorf("before the first run: %+v", got)
	}
	want := Result{Run: 3, Done: true, ExitCode: 1, Messages: []Message{{Error: true, Texts: map[i18n.Lang]string{i18n.Turkish: "Çağrı"}}}}
	if err := l.WriteResult("up", want); err != nil {
		t.Fatal(err)
	}
	if got := l.ReadResult("up"); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
	if got := l.ReadResult("down"); got.Run != 0 {
		t.Errorf("another task has the same result: %+v", got)
	}
}

// The tray app reads while commands write. Neither may fail on Windows.
func TestReadingDoesNotStopWriting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := replace(path, []byte("text")); err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{})
	var readers sync.WaitGroup
	for range 3 {
		readers.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
				}
				if data, err := readFile(path); err != nil || string(data) != "text" {
					t.Errorf("read %q, %v", data, err)
					return
				}
			}
		})
	}
	for range 100 {
		if err := replace(path, []byte("text")); err != nil {
			t.Errorf("write: %v", err)
			break
		}
	}
	close(stop)
	readers.Wait()
}
