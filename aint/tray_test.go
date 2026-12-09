package aint

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"testing"
)

// TestRenderSVGIcon guards the tray icon rendering. The icon must not come out
// as a solid rectangle: rasterizing the SVG used to ignore the viewBox scale
// for stroke widths, which filled the whole 64x64 canvas with the stroke colour.
func TestRenderSVGIcon(t *testing.T) {
	svg, err := os.ReadFile("../assets/trayicon.svg")
	if err != nil {
		t.Fatalf("read tray icon SVG: %v", err)
	}

	data, err := renderSVGIcon(svg)
	if err != nil {
		t.Fatalf("render tray icon: %v", err)
	}

	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode rendered tray icon: %v", err)
	}
	if got, want := img.Bounds(), image.Rect(0, 0, trayIconSize, trayIconSize); got != want {
		t.Fatalf("rendered bounds = %v, want %v", got, want)
	}
	if _, _, _, alpha := img.At(0, 0).RGBA(); alpha != 0 {
		t.Fatalf("corner alpha = %d, want transparent", alpha)
	}

	var white, red int
	for y := 0; y < trayIconSize; y++ {
		for x := 0; x < trayIconSize; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			switch {
			case a == 0:
			case r > 0xf000 && g > 0xf000 && b > 0xf000:
				white++
			case r > 0x9000 && g < 0x6000 && b < 0x6000:
				red++
			}
		}
	}
	if white == 0 {
		t.Fatal("no white disc pixels rendered")
	}
	if red == 0 {
		t.Fatal("no brand-red pixels rendered")
	}
}
