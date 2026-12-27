package tray

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestIcoImage(t *testing.T) {
	files, err := filepath.Glob("icons/*.ico")
	if err != nil || len(files) != 5 {
		t.Fatalf("icons %v, %v", files, err)
	}
	for _, path := range files {
		file, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for size, want := range map[int]int{16: 16, 17: 20, 20: 20, 24: 24, 32: 32} {
			picture, err := png.DecodeConfig(bytes.NewReader(icoImage(file, size)))
			if err != nil || picture.Width != want {
				t.Errorf("%s for %d: %d, %v", path, size, picture.Width, err)
			}
		}
		largest, err := png.DecodeConfig(bytes.NewReader(icoImage(file, 1000)))
		if err != nil || largest.Width < 32 {
			t.Errorf("%s: the largest is %d, %v", path, largest.Width, err)
		}
		for _, length := range []int{0, 5, 6, 20, 100} {
			if icoImage(file[:length], 16) != nil {
				t.Errorf("%s: a picture out of %d bytes", path, length)
			}
		}
	}
}
