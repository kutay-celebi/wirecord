package probe

import (
	"context"
	"encoding/json"
	"os/exec"
	"time"
)

const (
	// Command is the hidden wirecord command that prints a Result.
	Command = "probe-tunnel"

	runTimeout = 30 * time.Second

	waitInterval = 500 * time.Millisecond
)

// RunError means the copy could not make the check.
type RunError struct {
	Path string
	Err  error
}

func (e *RunError) Error() string { return "check the tunnel with " + e.Path + ": " + e.Err.Error() }
func (e *RunError) Unwrap() error { return e.Err }

// Run starts the wirecord copy that is in the tunnel's list and returns what
// it found. The calling program is not in the list, so it cannot check itself.
func Run(path string) (Result, error) {
	ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
	defer cancel()
	command := exec.CommandContext(ctx, path, Command)
	hideWindow(command)
	out, err := command.Output()
	if err != nil {
		return Result{}, &RunError{path, err}
	}
	var result Result
	if err := json.Unmarshal(out, &result); err != nil {
		return Result{}, &RunError{path, err}
	}
	return result, nil
}

// Wait repeats check until WARP is on or limit has passed, because a tunnel
// needs a few seconds to connect. It returns the last result.
func Wait(limit time.Duration, check func() (Result, error)) (Result, error) {
	deadline := time.Now().Add(limit)
	for {
		result, err := check()
		if err != nil || result.Warp == WarpOn || !time.Now().Before(deadline) {
			return result, err
		}
		time.Sleep(waitInterval)
	}
}
