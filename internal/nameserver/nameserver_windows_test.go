package nameserver

import (
	"testing"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// The test uses a key of its own, so Windows keeps its DNS rules.
func TestSet(t *testing.T) {
	if !windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("needs an administrator terminal")
	}
	const parent = `SOFTWARE\wirecord-nameserver-test`
	t.Cleanup(func() {
		if err := registry.DeleteKey(registry.LOCAL_MACHINE, parent); err != nil {
			t.Error(err)
		}
	})
	for i, step := range []struct{ on, changed bool }{{false, false}, {true, true}, {true, false}, {false, true}, {false, false}, {true, true}} {
		if changed, err := set(parent, step.on); changed != step.changed || err != nil {
			t.Errorf("step %d: changed %t, %v", i, changed, err)
		}
	}
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, parent+`\`+ruleName, registry.SET_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	err = key.SetStringValue(valueServers, "192.0.2.1")
	_ = key.Close()
	if err != nil {
		t.Fatal(err)
	}
	if changed, err := set(parent, true); !changed || err != nil {
		t.Errorf("a damaged rule stayed, %v", err)
	}
	if _, err := set(parent, false); err != nil {
		t.Error(err)
	}
}
