package aint

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"runtime"
	"testing"
)

// TestRenderSVGIcon guards the tray icon rendering. The icon must not come out
// as a solid rectangle: rasterizing the SVG used to ignore the viewBox scale for
// stroke widths, which filled the whole 64x64 canvas with the stroke colour.
func TestRenderSVGIcon(t *testing.T) {
	svg := readIconSVG(t)

	data, err := renderSVGIcon(svg, trayIconSize)
	if err != nil {
		t.Fatalf("render icon: %v", err)
	}

	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode rendered icon: %v", err)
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

// TestWindowIcons guards the window icon the GTK backend receives: every size a
// panel, taskbar or title bar may draw must be present (a single large image made
// Cinnamon's window list scale it down and look blurry), and the artwork must
// keep the same margin as the theme icons it is drawn next to (a full-bleed disc
// looked about 10% bigger than its neighbours).
func TestWindowIcons(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skipf("window icons are rendered from the SVG on Linux only, not on %s", runtime.GOOS)
	}

	images, err := Icon{SVG: readIconSVG(t)}.windowIcons()
	if err != nil {
		t.Fatalf("window icons: %v", err)
	}
	if len(images) != len(windowIconSizes) {
		t.Fatalf("got %d window icons, want %d", len(images), len(windowIconSizes))
	}

	for i, data := range images {
		size := windowIconSizes[i]

		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("decode %dpx window icon: %v", size, err)
		}
		if got, want := img.Bounds(), image.Rect(0, 0, size, size); got != want {
			t.Errorf("%dpx window icon bounds = %v, want %v", size, got, want)
		}

		inset := windowIconInset(size)
		minX, minY, maxX, maxY := opaqueBounds(img)
		if minX < inset || minY < inset || maxX > size-1-inset || maxY > size-1-inset {
			t.Errorf("%dpx window icon ink = (%d,%d)-(%d,%d), want a %dpx margin",
				size, minX, minY, maxX, maxY, inset)
		}
	}

	// The Cinnamon panel draws 24px icons, and Mint-Y fills 22 of those pixels;
	// match it so the window-list entry lines up with the icons next to it.
	if got, want := 24-2*windowIconInset(24), 22; got != want {
		t.Errorf("24px window icon artwork = %dpx, want %dpx", got, want)
	}
}

// readIconSVG returns the icon asset the application embeds.
func readIconSVG(t *testing.T) []byte {
	t.Helper()

	svg, err := os.ReadFile("../assets/trayicon.svg")
	if err != nil {
		t.Fatalf("read icon SVG: %v", err)
	}
	return svg
}

// opaqueBounds returns the bounding box of the pixels that are not transparent,
// reporting an empty box as (-1, -1, -1, -1).
func opaqueBounds(img image.Image) (minX, minY, maxX, maxY int) {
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
