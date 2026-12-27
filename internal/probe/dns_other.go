//go:build !windows

package probe

import "os/exec"

// lookupOnNetwork exists on other systems only so that the shared code can be
// tested.
var lookupOnNetwork = lookupLikePrograms

func hideWindow(*exec.Cmd) {}
