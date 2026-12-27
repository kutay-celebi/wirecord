package tray

import "encoding/binary"

// icoImage returns the picture for size out of an .ico file: the smallest one
// that does not have to be enlarged, or the largest one. It returns nil for a
// damaged file.
func icoImage(file []byte, size int) []byte {
	const header, entry = 6, 16
	if len(file) < header {
		return nil
	}
	var best []byte
	bestWidth := 0
	for i := range int(binary.LittleEndian.Uint16(file[4:])) {
		start := header + i*entry
		if len(file) < start+entry {
			return nil
		}
		width := int(file[start])
		if width == 0 {
			width = 256
		}
		length := uint64(binary.LittleEndian.Uint32(file[start+8:]))
		offset := uint64(binary.LittleEndian.Uint32(file[start+12:]))
		if offset+length > uint64(len(file)) {
			return nil
		}
		if bestWidth == 0 || bestWidth < size && width > bestWidth || width >= size && width < bestWidth {
			best, bestWidth = file[offset:offset+length], width
		}
	}
	return best
}
