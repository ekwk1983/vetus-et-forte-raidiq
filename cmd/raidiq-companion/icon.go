package main

import (
	"bytes"
	"encoding/binary"
)

// icon draws a 32x32 tray icon (a ring with a centre dot) as an .ico file.
func icon() []byte {
	const n = 32
	px := make([]byte, 0, n*n*4)
	for y := n - 1; y >= 0; y-- { // bottom-up rows
		for x := 0; x < n; x++ {
			dx, dy := float64(x)-15.5, float64(y)-15.5
			d := dx*dx + dy*dy
			switch {
			case d <= 16: // centre dot
				px = append(px, 0xff, 0xcc, 0x33, 0xff) // BGRA
			case d >= 100 && d <= 196: // ring
				px = append(px, 0xff, 0xcc, 0x33, 0xff)
			case d < 240:
				px = append(px, 0x20, 0x18, 0x10, 0xff)
			default:
				px = append(px, 0, 0, 0, 0)
			}
		}
	}
	mask := make([]byte, n*4)
	var b bytes.Buffer
	w := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	w([]uint16{0, 1, 1})
	w([]uint8{n, n, 0, 0})
	w([]uint16{1, 32})
	w([]uint32{uint32(40 + len(px) + len(mask)), 22})
	w([]uint32{40, n, 2 * n})
	w([]uint16{1, 32})
	w([]uint32{0, uint32(len(px) + len(mask)), 0, 0, 0, 0})
	b.Write(px)
	b.Write(mask)
	return b.Bytes()
}
