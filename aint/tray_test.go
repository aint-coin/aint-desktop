package aint

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"testing"
)

// TestRenderSVGIcon guards the tray and window icon rendering. The icon must not
// come out as a solid rectangle: rasterizing the SVG used to ignore the viewBox
// scale for stroke widths, which filled the whole canvas with the stroke colour.
func TestRenderSVGIcon(t *testing.T) {
	svg, err := os.ReadFile("../assets/trayicon.svg")
	if err != nil {
		t.Fatalf("read tray icon SVG: %v", err)
	}

	for _, test := range []struct {
		name string
		size int
	}{
		{name: "tray", size: trayIconSize},
		{name: "window", size: windowIconSize},
	} {
		t.Run(test.name, func(t *testing.T) {
			data, err := renderSVGIcon(svg, test.size)
			if err != nil {
				t.Fatalf("render icon: %v", err)
			}

			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("decode rendered icon: %v", err)
			}
			if got, want := img.Bounds(), image.Rect(0, 0, test.size, test.size); got != want {
				t.Fatalf("rendered bounds = %v, want %v", got, want)
			}
			if _, _, _, alpha := img.At(0, 0).RGBA(); alpha != 0 {
				t.Fatalf("corner alpha = %d, want transparent", alpha)
			}

			var white, red int
			for y := 0; y < test.size; y++ {
				for x := 0; x < test.size; x++ {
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
		})
	}
}
