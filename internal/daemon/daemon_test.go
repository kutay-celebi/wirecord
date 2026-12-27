package daemon

import (
	"context"
	"errors"
	"io"
	"net"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

type said struct {
	text    string
	isError bool
}

func TestCall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, server := net.Pipe()
		go Answer(server, func(command, lang string, show Show) int {
			show(command+" "+lang, false)
			time.Sleep(time.Minute)
			show("çok\nkötü", true)
			return 7
		})
		var got []said
		code, err := Call(client, 5*time.Minute, "up", "tr", func(text string, isError bool) {
			got = append(got, said{text, isError})
			if len(got) == 1 && time.Now().Second() != 0 {
				t.Error("progress is shown late")
			}
		})
		if want := []said{{"up tr", false}, {"çok\nkötü", true}}; code != 7 || err != nil || !slices.Equal(got, want) {
			t.Errorf("code %d, %v, said %v", code, err, got)
		}
	})
}

func TestCallGivesUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, server := net.Pipe()
		finished := false
		go Answer(server, func(string, string, Show) int {
			time.Sleep(time.Hour)
			finished = true
			return 0
		})
		begin := time.Now()
		if _, err := Call(client, time.Minute, "up", "en", nil); !errors.Is(err, ErrSilent) || time.Since(begin) != time.Minute {
			t.Errorf("%v after %s", err, time.Since(begin))
		}
		time.Sleep(2 * time.Hour)
		synctest.Wait()
		if !finished {
			t.Error("the command ended with its client")
		}
	})
}

func TestCallWithoutAnAnswer(t *testing.T) {
	client, server := net.Pipe()
	go func() {
		_, _ = server.Read(make([]byte, maxRequest))
		_ = server.Close()
	}()
	if _, err := Call(client, time.Minute, "up", "en", nil); !errors.Is(err, ErrSilent) {
		t.Error(err)
	}
}

func TestAnswerRejectsOtherRequests(t *testing.T) {
	for name, text := range map[string]string{
		"unknown command": `{"command":"remove","lang":"en"}` + "\n",
		"another field":   `{"command":"up","lang":"en","program":"C:\\x.exe"}` + "\n",
		"no JSON":         "up\n",
		"wrong type":      `{"command":["up"]}` + "\n",
		"empty":           "\n",
		"too long":        `{"command":"up","lang":"` + strings.Repeat("x", maxRequest) + `"}` + "\n",
		"unfinished":      `{"command":"up"`,
		"nothing":         "",
	} {
		synctest.Test(t, func(t *testing.T) {
			client, server := net.Pipe()
			go func() { _, _ = io.WriteString(client, text) }()
			begin := time.Now()
			Answer(server, func(string, string, Show) int {
				t.Errorf("%s: a command ran", name)
				return 0
			})
			if time.Since(begin) > clientLimit {
				t.Errorf("%s: took %s", name, time.Since(begin))
			}
			if _, err := client.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
				t.Errorf("%s: %v", name, err)
			}
		})
	}
}

// A client that does not read must not keep a command from finishing, because
// the command holds wirecord's lock.
func TestAnswerDoesNotWaitForAClient(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, server := net.Pipe()
		go func() { _, _ = io.WriteString(client, `{"command":"up","lang":"en"}`+"\n") }()
		begin := time.Now()
		Answer(server, func(_, _ string, show Show) int {
			for range 3 * maxReplies {
				show("text", false)
			}
			if time.Since(begin) != 0 {
				t.Error("the command waited for its client")
			}
			return 0
		})
		if took := time.Since(begin); took > clientLimit {
			t.Errorf("took %s", took)
		}
	})
}

func TestWatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		changed, begin := make(chan struct{}, 1), time.Now()
		var got []string
		go Watch(ctx, changed, func(networkChanged bool) {
			kind := " timer"
			if networkChanged {
				kind = " network"
			}
			got = append(got, time.Since(begin).String()+kind)
		})
		notify := func() {
			select {
			case changed <- struct{}{}:
			default:
			}
		}
		time.Sleep(130 * time.Second)
		for range 5 { // Several notifications in a row are one change.
			notify()
			time.Sleep(500 * time.Millisecond)
		}
		time.Sleep(2 * time.Minute)
		cancel()
		time.Sleep(time.Hour)
		synctest.Wait()
		if want := []string{"0s timer", "2m0s timer", "2m13s network", "4m0s timer"}; !slices.Equal(got, want) {
			t.Errorf("checks at %q", got)
		}
	})
}
