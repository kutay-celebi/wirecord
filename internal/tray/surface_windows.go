package tray

import (
	"image"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	gdi32 = windows.NewLazySystemDLL("gdi32.dll")

	createCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	createDIBSection   = gdi32.NewProc("CreateDIBSection")
	selectObject       = gdi32.NewProc("SelectObject")
	deleteObject       = gdi32.NewProc("DeleteObject")

	updateLayeredWindow = user32.NewProc("UpdateLayeredWindow")
)

// surface is the memory from which Windows takes the picture of a window.
type surface struct {
	dc, bitmap uintptr
	pixels     []uint8
}

func (s *surface) prepare(width, height int) bool {
	if len(s.pixels) == 4*width*height {
		return true
	}
	if s.dc == 0 {
		s.dc, _, _ = createCompatibleDC.Call(0)
	}
	header := struct {
		size                 uint32
		width, height        int32
		planes, bits         uint16
		compression, bytes   uint32
		perMeterX, perMeterY int32
		colors, neededColors uint32
		_                    uint32
	}{size: 40, width: int32(width), height: -int32(height), planes: 1, bits: 32}
	var pixels unsafe.Pointer
	bitmap, _, _ := createDIBSection.Call(s.dc, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&pixels)), 0, 0)
	if bitmap == 0 {
		return false
	}
	_, _, _ = selectObject.Call(s.dc, bitmap)
	if s.bitmap != 0 {
		_, _, _ = deleteObject.Call(s.bitmap)
	}
	s.bitmap, s.pixels = bitmap, unsafe.Slice((*uint8)(pixels), 4*width*height)
	return true
}

// show draws a picture, for which prepare has made room, over what is behind the
// window. The window stays where it is when corner is nil.
func (s *surface) show(window uintptr, picture *image.RGBA, corner *pixel, opacity uint8) {
	from, to := picture.Pix, s.pixels
	for i := 0; i+3 < len(from); i += 4 {
		// Windows wants blue first.
		to[i], to[i+1], to[i+2], to[i+3] = from[i+2], from[i+1], from[i], from[i+3]
	}
	const useAlpha = 2
	size := picture.Rect.Size()
	extent, source := pixel{int32(size.X), int32(size.Y)}, pixel{}
	blend := [4]uint8{0, 0, opacity, 1} // With the alpha of each pixel.
	_, _, _ = updateLayeredWindow.Call(window, 0, uintptr(unsafe.Pointer(corner)), uintptr(unsafe.Pointer(&extent)),
		s.dc, uintptr(unsafe.Pointer(&source)), 0, uintptr(unsafe.Pointer(&blend)), useAlpha)
}
