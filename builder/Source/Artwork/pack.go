//go:build ignore

// Compile the supplied brushed-gold logo sheet to the engine's BGRA8 DDS.
// The backdrop (#1e292d) is the sheet's colour key, not part of the logo.
// Run from Source with go run Artwork/pack.go.
package main

import (
	"encoding/binary"
	"image"
	"image/png"
	"math"
	"os"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func main() {
	f, e := os.Open("Artwork/Ultimate.png")
	must(e)
	defer f.Close()
	src, e := png.Decode(f)
	must(e)
	if src.Bounds() != image.Rect(0, 0, 2170, 725) {
		panic("unexpected brushed-gold logo sheet")
	}
	const w, h = 2170, 725
	d := make([]byte, 128+w*h*4)
	copy(d, "DDS ")
	for i, v := range map[int]uint32{4: 124, 8: 0x100f, 12: h, 16: w, 20: 4 * w, 76: 32, 80: 65, 88: 32, 92: 0xff0000, 96: 0xff00, 100: 0xff, 104: 0xff000000, 108: 0x1000} {
		binary.LittleEndian.PutUint32(d[i:], v)
	}
	u8 := func(x float64) byte { return byte(math.Round(min(255., max(0., x)))) }
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, b, _ := src.At(x, y).RGBA()
			// Reconstruct fractional coverage on anti-aliased edges from the
			// red channel. Preserve the full colour on solid satin areas.
			a := min(1., (float64(r>>8)-31)/191.)
			if a < .04 {
				continue
			}
			i := 128 + (y*w+x)*4
			for j, v := range []uint32{b, g, r} {
				matte := [3]float64{45, 41, 30}
				d[i+j] = u8((float64(v>>8) - matte[j]*(1-a)) / a)
			}
			d[i+3] = u8(a * 255)
		}
	}
	must(os.WriteFile("Artwork/Insignia.dds", d, 0644))
}
