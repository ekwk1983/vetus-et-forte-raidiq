// Command mkicon draws the RaidIQ application icon and writes it as a
// multi-size .ico file: go run ./tools/mkicon assets/raidiq.ico
//
// The design is RaidIQ's own: a dark disc, a gold ring, and a gold arrow
// pointing up (an upgrade).
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// coverage of the unit-square design at point (u, v) in [0,1): returns the color, premultiplied alpha.
func design(u, v float64) (r, g, b, a float64) {
	dx, dy := u-0.5, v-0.5
	d := math.Hypot(dx, dy)
	if d > 0.485 {
		return 0, 0, 0, 0
	}
	gold := [3]float64{1.0, 0.80, 0.22}
	// Disc: dark blue, a little lighter toward the top.
	t := v
	r, g, b, a = 0.07+0.05*(1-t), 0.10+0.07*(1-t), 0.17+0.12*(1-t), 1
	if d > 0.40 && d <= 0.455 { // ring
		return gold[0], gold[1], gold[2], 1
	}
	// Arrow: a triangle head on a stem.
	inHead := v >= 0.20 && v <= 0.50 && math.Abs(dx) <= (v-0.20)*0.73
	inStem := v > 0.50 && v <= 0.76 && math.Abs(dx) <= 0.075
	if inHead || inStem {
		return gold[0], gold[1], gold[2], 1
	}
	return
}

func render(n int) *image.NRGBA {
	const ss = 6 // samples per axis
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			var sr, sg, sb, sa float64
			for j := 0; j < ss; j++ {
				for i := 0; i < ss; i++ {
					r, g, b, a := design((float64(x)+(float64(i)+0.5)/ss)/float64(n), (float64(y)+(float64(j)+0.5)/ss)/float64(n))
					sr, sg, sb, sa = sr+r*a, sg+g*a, sb+b*a, sa+a
				}
			}
			if sa == 0 {
				continue
			}
			img.SetNRGBA(x, y, color.NRGBA{uint8(sr/sa*255 + 0.5), uint8(sg/sa*255 + 0.5), uint8(sb/sa*255 + 0.5), uint8(sa/(ss*ss)*255 + 0.5)})
		}
	}
	return img
}

// bmpEntry is the classic icon image: a 32-bit bottom-up bitmap plus an empty mask.
func bmpEntry(img *image.NRGBA) []byte {
	n := img.Bounds().Dx()
	var b bytes.Buffer
	w := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	maskRow := ((n + 31) / 32) * 4
	w([]uint32{40, uint32(n), uint32(2 * n)})
	w([]uint16{1, 32})
	w([]uint32{0, uint32(n*n*4 + maskRow*n), 0, 0, 0, 0})
	for y := n - 1; y >= 0; y-- {
		for x := 0; x < n; x++ {
			c := img.NRGBAAt(x, y)
			b.Write([]byte{c.B, c.G, c.R, c.A})
		}
	}
	b.Write(make([]byte, maskRow*n))
	return b.Bytes()
}

func main() {
	sizes := []int{16, 20, 24, 32, 40, 48, 64, 256}
	var entries [][]byte
	for _, n := range sizes {
		img := render(n)
		if n == 256 {
			var p bytes.Buffer
			if err := png.Encode(&p, img); err != nil {
				panic(err)
			}
			entries = append(entries, p.Bytes())
		} else {
			entries = append(entries, bmpEntry(img))
		}
	}
	var b bytes.Buffer
	w := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	w([]uint16{0, 1, uint16(len(sizes))})
	off := 6 + 16*len(sizes)
	for i, n := range sizes {
		w([]uint8{uint8(n % 256), uint8(n % 256), 0, 0})
		w([]uint16{1, 32})
		w([]uint32{uint32(len(entries[i])), uint32(off)})
		off += len(entries[i])
	}
	for _, e := range entries {
		b.Write(e)
	}
	if err := os.WriteFile(os.Args[1], b.Bytes(), 0o644); err != nil {
		panic(err)
	}
	if len(os.Args) > 2 { // a PNG preview
		var p bytes.Buffer
		_ = png.Encode(&p, render(256))
		_ = os.WriteFile(os.Args[2], p.Bytes(), 0o644)
	}
	if len(os.Args) > 3 { // a texture for the game addon: 128x128 uncompressed 32-bit TGA, rows bottom-up
		const n = 128
		img := render(n)
		t := make([]byte, 18, 18+n*n*4)
		t[2], t[12], t[13], t[14], t[15], t[16], t[17] = 2, n&0xff, n>>8, n&0xff, n>>8, 32, 8
		for y := n - 1; y >= 0; y-- {
			for x := 0; x < n; x++ {
				c := img.NRGBAAt(x, y)
				t = append(t, c.B, c.G, c.R, c.A)
			}
		}
		_ = os.WriteFile(os.Args[3], t, 0o644)
	}
}
