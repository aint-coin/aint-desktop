// Package svgicon rasterizes the SVG assets used for the system tray icon and
// the desktop icon set.
package svgicon

import (
	"bytes"
	"errors"
	"image"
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
	if size <= 0 {
		return nil, errors.New("svgicon: size must be positive")
	}

	icon, err := oksvg.ReadIconStream(bytes.NewReader(svg), oksvg.StrictErrorMode)
	if err != nil {
		return nil, err
	}

	icon.SetTarget(0, 0, float64(size), float64(size))
	if icon.ViewBox.W > 0 {
		scale := float64(size) / icon.ViewBox.W
		for i := range icon.SVGPaths {
			icon.SVGPaths[i].LineWidth *= scale
		}
	}

	canvas := image.NewRGBA(image.Rect(0, 0, size, size))
	scanner := rasterx.NewScannerGV(size, size, canvas, canvas.Bounds())
	dasher := rasterx.NewDasher(size, size, scanner)
	icon.Draw(dasher, 1)

	return canvas, nil
}

// RenderPNG rasterizes svg and encodes the result as a PNG.
func RenderPNG(svg []byte, size int) ([]byte, error) {
	img, err := Render(svg, size)
	if err != nil {
		return nil, err
	}

	var pngBytes bytes.Buffer
	if err := png.Encode(&pngBytes, img); err != nil {
		return nil, err
	}

	return pngBytes.Bytes(), nil
}
