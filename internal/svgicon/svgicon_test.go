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

// TestRenderInset checks that the artwork is scaled into the inset rectangle and
// leaves the margin transparent, which is what keeps the window icon the same
// visual weight as the theme icons drawn next to it.
func TestRenderInset(t *testing.T) {
	svg, err := os.ReadFile(iconSVG)
	if err != nil {
		t.Fatalf("read icon SVG: %v", err)
	}

	for _, test := range []struct{ size, inset int }{
		{size: 24, inset: 1},
		{size: 32, inset: 1},
		{size: 64, inset: 3},
		{size: 256, inset: 12},
	} {
		img, err := RenderInset(svg, test.size, test.inset)
		if err != nil {
			t.Fatalf("%dpx inset %d: %v", test.size, test.inset, err)
		}
		if got, want := img.Bounds(), image.Rect(0, 0, test.size, test.size); got != want {
			t.Fatalf("%dpx inset %d: bounds = %v, want %v", test.size, test.inset, got, want)
		}

		minX, minY, maxX, maxY := inkBounds(img)
		if minX < test.inset || minY < test.inset {
			t.Errorf("%dpx inset %d: ink starts at (%d,%d), want the margin transparent",
				test.size, test.inset, minX, minY)
		}
		if maxX > test.size-1-test.inset || maxY > test.size-1-test.inset {
			t.Errorf("%dpx inset %d: ink ends at (%d,%d), want the margin transparent",
				test.size, test.inset, maxX, maxY)
		}

		// The disc fills the inner rectangle, so the ink must span it.
		if got, want := maxX-minX+1, test.size-2*test.inset; got != want {
			t.Errorf("%dpx inset %d: ink width = %d, want %d", test.size, test.inset, got, want)
		}
	}

	for _, inset := range []int{-1, 8} {
		if _, err := RenderInset(svg, 16, inset); err == nil {
			t.Errorf("expected an error for inset %d on a 16px icon", inset)
		}
	}
}

// TestSupersampleFor pins the oversampling factors. Small icons are drawn several
// times larger and filtered down -- drawing the artwork directly at panel sizes
// leaves its thin strokes with stair-stepped edges -- and the largest render stays
// at 256px so that opening a window stays cheap.
func TestSupersampleFor(t *testing.T) {
	for _, test := range []struct{ size, want int }{
		{size: 16, want: 8},
		{size: 24, want: 8},
		{size: 32, want: 8},
		{size: 48, want: 4},
		{size: 64, want: 4},
		{size: 128, want: 2},
		{size: 256, want: 1},
	} {
		if got := supersampleFor(test.size); got != test.want {
			t.Errorf("supersampleFor(%d) = %d, want %d", test.size, got, test.want)
		}
		if render := test.size * supersampleFor(test.size); render > 256 {
			t.Errorf("%dpx icon renders at %dpx, want at most 256px", test.size, render)
		}
	}
}

// inkBounds returns the bounding box of the pixels that are not transparent. It
// reports an empty box as (-1, -1, -1, -1).
func inkBounds(img image.Image) (minX, minY, maxX, maxY int) {
	b := img.Bounds()
	minX, minY, maxX, maxY = b.Max.X, b.Max.Y, b.Min.X-1, b.Min.Y-1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, alpha := img.At(x, y).RGBA(); alpha == 0 {
				continue
			}
			if x < minX {
				minX = x
			}
			if y < minY {
				minY = y
			}
			if x > maxX {
				maxX = x
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	return minX, minY, maxX, maxY
}
