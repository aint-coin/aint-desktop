// Package svgicon rasterizes the SVG assets used for the system tray icon and
// the desktop icon set.
package svgicon

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

// Render rasterizes svg into a size x size RGBA image.
//
// oksvg applies the target transform to the paths but NOT to their stroke
// widths (see oksvg's SvgPath.DrawTransformed, which sets the stroke width in
// canvas pixels). A stroke expressed in viewBox units would therefore be drawn
// far too thick: the tray icon's 70-unit stroke on a 64px canvas covers the
// whole icon and renders as a solid coloured rectangle. Scale the stroke widths
// along with the paths so the icon is drawn as designed.
func Render(svg []byte, size int) (image.Image, error) {
	return RenderInset(svg, size, 0)
}

// RenderInset is Render with the artwork scaled down so that inset pixels on
// every side of the size x size image stay transparent.
//
// Icon themes (and the panels that display them) keep such a margin around app
// icons: Mint-Y's 24px icons fill 22px and its 32px icons fill 30px. A
// full-bleed glyph drawn in the same box as those icons looks oversized, so the
// window icon uses the same margin.
func RenderInset(svg []byte, size, inset int) (image.Image, error) {
	if size <= 0 {
		return nil, errors.New("svgicon: size must be positive")
	}
	if inset < 0 || 2*inset >= size {
		return nil, errors.New("svgicon: inset must leave room for the artwork")
	}

	icon, err := oksvg.ReadIconStream(bytes.NewReader(svg), oksvg.StrictErrorMode)
	if err != nil {
		return nil, err
	}

	// Draw the artwork into the inset rectangle, scaling the stroke widths with
	// it (see Render).
	inner := float64(size - 2*inset)
	icon.SetTarget(float64(inset), float64(inset), inner, inner)
	if icon.ViewBox.W > 0 {
		scale := inner / icon.ViewBox.W
		for i := range icon.SVGPaths {
			icon.SVGPaths[i].LineWidth *= scale
		}
	}

	canvas := image.NewRGBA(image.Rect(0, 0, size, size))
	scanner := rasterx.NewScannerGV(size, size, canvas, canvas.Bounds())
	dasher := rasterx.NewDasher(size, size, scanner)
	icon.Draw(dasher, 1)

	// Antialiasing spreads a fraction of the artwork's outermost pixels outward:
	// the inset is a promise to the caller (and to the icons drawn next to it),
	// so clear the margin instead of leaving a faint fringe in it.
	clearMargin(canvas, inset)

	return canvas, nil
}

// clearMargin makes the outermost inset pixels of img transparent.
func clearMargin(img *image.RGBA, inset int) {
	if inset <= 0 {
		return
	}

	size := img.Bounds().Dx()
	for y := 0; y < inset; y++ {
		for x := 0; x < size; x++ {
			img.SetRGBA(x, y, color.RGBA{})
			img.SetRGBA(x, size-1-y, color.RGBA{})
		}
	}
	for x := 0; x < inset; x++ {
		for y := 0; y < size; y++ {
			img.SetRGBA(x, y, color.RGBA{})
			img.SetRGBA(size-1-x, y, color.RGBA{})
		}
	}
}

// RenderPNG rasterizes svg and encodes the result as a PNG.
func RenderPNG(svg []byte, size int) ([]byte, error) {
	return RenderInsetPNG(svg, size, 0)
}

// RenderInsetPNG is RenderPNG with a transparent margin of inset pixels on every
// side; see RenderInset.
func RenderInsetPNG(svg []byte, size, inset int) ([]byte, error) {
	img, err := RenderInset(svg, size, inset)
	if err != nil {
		return nil, err
	}

	var pngBytes bytes.Buffer
	if err := png.Encode(&pngBytes, img); err != nil {
		return nil, err
	}

	return pngBytes.Bytes(), nil
}
