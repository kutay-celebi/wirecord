package tray

import "testing"

func TestPlace(t *testing.T) {
	const width, height = windowWidth, windowHeight
	for name, test := range map[string]struct {
		cursor pixel
		free   rectangle
		scale  float64
		corner pixel
		below  bool
	}{
		"taskbar below":        {pixel{1000, 1060}, rectangle{0, 0, 1920, 1040}, 1, pixel{1000 - width/2, 1040 + 16 - height}, false},
		"in the hidden icons":  {pixel{1000, 900}, rectangle{0, 0, 1920, 1040}, 1, pixel{1000 - width/2, 900 + 16 - height}, false},
		"at the right edge":    {pixel{1900, 1060}, rectangle{0, 0, 1920, 1040}, 1, pixel{1920 + 16 - width, 1040 + 16 - height}, false},
		"taskbar above":        {pixel{1000, 10}, rectangle{0, 40, 1920, 1080}, 1, pixel{1000 - width/2, 40 - 16}, true},
		"taskbar on the left":  {pixel{10, 1000}, rectangle{60, 0, 1920, 1080}, 1, pixel{60 - 16, 1000 + 16 - height}, false},
		"second screen at 200": {pixel{-1000, 2110}, rectangle{-3840, 0, 0, 2080}, 2, pixel{-1000 - width, 2080 + 32 - 2*height}, false},
	} {
		corner, icon, below := place(test.cursor, test.free, test.scale)
		if corner != test.corner || below != test.below {
			t.Errorf("%s: %v, %t, want %v, %t", name, corner, below, test.corner, test.below)
		}
		if want := float64(test.cursor.x-corner.x) / test.scale; icon != want {
			t.Errorf("%s: the icon is at %v, want %v", name, icon, want)
		}
	}
}
