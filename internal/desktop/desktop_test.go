package desktop

import "testing"

func TestOpenedOutsideTerminal(t *testing.T) {
	const old, current = 19045, 26300
	tests := map[string]struct {
		processes  int
		redirected bool
		build      uint32
		want       bool
	}{
		"double click":              {0, false, current, true},
		"double click, old Windows": {1, false, old, true},
		"terminal":                  {2, false, current, false},
		"terminal, old Windows":     {2, false, old, false},
		"WSL":                       {1, false, current, false},
		"WSL, output is read":       {1, true, old, false},
		"pipe":                      {3, true, current, false},
		"script without a console":  {0, true, current, false},
	}
	for name, test := range tests {
		if got := openedOutsideTerminal(test.processes, test.redirected, test.build); got != test.want {
			t.Errorf("%s: %t", name, got)
		}
	}
}
