// Package daemon is wirecord's own Windows service. It protects the internet
// of other programs when WARP cannot be reached, and starts and stops the
// tunnel for one user without administrator rights.
package daemon

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"time"
)

const (
	// Command is the hidden wirecord command that the service runs.
	Command = "service"

	checkInterval = 2 * time.Minute
	// settleTime lets a new network become usable, and turns several changes
	// in a row into one check.
	settleTime = 3 * time.Second

	// The service runs as SYSTEM and must not wait for a client that sends
	// nothing, sends too much or does not read.
	maxRequest  = 256
	clientLimit = 5 * time.Second
	maxReplies  = 64
)

// Commands are the privileged commands that the user of the tunnel may start.
// The service runs nothing else.
var Commands = []string{"up", "down", "autostart-on", "autostart-off"}

// ErrSilent means the service took a command but did not say how it went.
var ErrSilent = errors.New("the wirecord service did not answer")

// Service is what the Windows service does.
type Service struct {
	// User returns the ID of the user who may send commands.
	User func() (string, error)
	// Handle answers one client and closes the connection.
	Handle func(io.ReadWriteCloser)
	// Watch runs until ctx ends. changed says that a network was connected.
	Watch func(ctx context.Context, changed <-chan struct{})
}

type request struct {
	Command string `json:"command"`
	Lang    string `json:"lang"`
}

type reply struct {
	Text     string `json:"text,omitempty"`
	Error    bool   `json:"error,omitempty"`
	Done     bool   `json:"done,omitempty"`
	ExitCode int    `json:"exit_code,omitempty"`
}

// Show shows a text of a command to the user.
type Show func(text string, isError bool)

// Call sends one command to the service and shows what it says. It closes conn.
func Call(conn io.ReadWriteCloser, limit time.Duration, command, lang string, show Show) (exitCode int, err error) {
	defer closeAfter(conn, limit)()
	if err := json.NewEncoder(conn).Encode(request{command, lang}); err != nil {
		return 0, errors.Join(ErrSilent, err)
	}
	for replies := json.NewDecoder(conn); ; {
		var r reply
		if err := replies.Decode(&r); err != nil {
			return 0, errors.Join(ErrSilent, err)
		}
		if r.Done {
			return r.ExitCode, nil
		}
		show(r.Text, r.Error)
	}
}

// Answer is the other side of Call. It runs a valid command to its end, also
// when the client goes away.
func Answer(conn io.ReadWriteCloser, run func(command, lang string, show Show) (exitCode int)) {
	r, err := readRequest(conn)
	if err != nil {
		_ = conn.Close()
		return
	}
	replies, written := make(chan reply, maxReplies), make(chan struct{})
	go func() {
		defer close(written)
		out := json.NewEncoder(conn)
		for r := range replies {
			if out.Encode(r) != nil {
				return
			}
		}
	}()
	code := run(r.Command, r.Lang, func(text string, isError bool) {
		select {
		case replies <- reply{Text: text, Error: isError}:
		default: // The client does not read.
		}
	})
	defer closeAfter(conn, clientLimit)()
	select {
	case replies <- reply{Done: true, ExitCode: code}:
	default:
		return
	}
	close(replies)
	<-written
	_, _ = io.Copy(io.Discard, conn) // The client closes when it has read everything.
}

func readRequest(conn io.ReadWriteCloser) (request, error) {
	timer := time.AfterFunc(clientLimit, func() { _ = conn.Close() })
	defer timer.Stop()
	var r request
	line, err := bufio.NewReader(io.LimitReader(conn, maxRequest)).ReadBytes('\n')
	if err != nil {
		return r, err
	}
	decoder := json.NewDecoder(bytes.NewReader(line))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&r); err != nil {
		return r, err
	}
	if !slices.Contains(Commands, r.Command) {
		return r, errors.New("unknown command")
	}
	return r, nil
}

// closeAfter closes conn when limit has passed, or at once when the returned
// function is called. Closing ends every read and write that still waits.
func closeAfter(conn io.Closer, limit time.Duration) (closeNow func()) {
	timer := time.AfterFunc(limit, func() { _ = conn.Close() })
	return func() {
		timer.Stop()
		_ = conn.Close()
	}
}

// Watch calls check at once, every two minutes, and when a network was
// connected, until ctx ends.
func Watch(ctx context.Context, changed <-chan struct{}, check func(networkChanged bool)) {
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()
	check(false)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			check(false)
		case <-changed:
			select {
			case <-ctx.Done():
				return
			case <-time.After(settleTime):
			}
			select {
			case <-changed:
			default:
			}
			check(true)
		}
	}
}
