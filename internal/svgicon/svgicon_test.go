package svgicon

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"testing"
)

// iconSVG is the SVG used by the application for the tray and desktop icons.
const iconSVG = "../../assets/trayicon.svg"

func TestRenderScalesStrokes(t *testing.T) {
	svg, err := os.ReadFile(iconSVG)
	if err != nil {
		t.Fatalf("read icon SVG: %v", err)
	}

	for _, size := range []int{16, 32, 64, 256} {
		img, err := Render(svg, size)
		if err != nil {
			t.Fatalf("render %dpx: %v", size, err)
		}
		if got, want := img.Bounds(), image.Rect(0, 0, size, size); got != want {
			t.Fatalf("%dpx bounds = %v, want %v", size, got, want)
		}

		// The artwork is a white disc with a red mark, so the corners must stay
		// transparent. A solid (opaque) canvas means the stroke widths were not
		// scaled along with the viewBox.
		if _, _, _, alpha := img.At(0, 0).RGBA(); alpha != 0 {
			t.Fatalf("%dpx corner alpha = %d, want transparent", size, alpha)
		}

		var white, red, opaque int
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				r, g, b, a := img.At(x, y).RGBA()
				if a == 0 {
					continue
				}
				opaque++
				switch {
				case r > 0xf000 && g > 0xf000 && b > 0xf000:
					white++
				case r > 0x9000 && g < 0x6000 && b < 0x6000:
					red++
				}
			}
		}

		if white == 0 {
			t.Fatalf("%dpx: no white disc pixels rendered", size)
		}
		if red == 0 {
			t.Fatalf("%dpx: no brand-red pixels rendered", size)
		}
		if opaque == size*size {
			t.Fatalf("%dpx: icon is a solid rectangle", size)
		}
	}
}

func TestRenderPNG(t *testing.T) {
	svg, err := os.ReadFile(iconSVG)
	if err != nil {
		t.Fatalf("read icon SVG: %v", err)
	}

	data, err := RenderPNG(svg, 64)
	if err != nil {
		t.Fatalf("render PNG: %v", err)
	}

	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode rendered PNG: %v", err)
	}
	if got, want := img.Bounds(), image.Rect(0, 0, 64, 64); got != want {
		t.Fatalf("bounds = %v, want %v", got, want)
	}
}

func TestRenderInvalidSize(t *testing.T) {
	if _, err := Render([]byte("<svg/>"), 0); err == nil {
		t.Fatal("expected an error for a non-positive size")
	}
}
