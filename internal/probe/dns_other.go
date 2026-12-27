//go:build !windows

package probe

// lookupOnNetwork exists on other systems only so that the shared code can be
// tested.
var lookupOnNetwork = lookupLikePrograms
