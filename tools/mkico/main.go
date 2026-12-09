// Command mkico converts a PNG image into a multi-resolution Windows .ico
// file.
//
// Windows requires a real icon resource: Inno Setup rejects a plain PNG that
// has been renamed to .ico with "Resource update error: Icon file is invalid",
// and the Windows tray icon needs an icon resource too. Small sizes are stored
// as uncompressed BMP entries (maximum compatibility), larger sizes as PNG
// entries (supported since Windows Vista) to keep the file small.
//
// Usage: go run ./tools/mkico <input.png> <output.ico>
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"os"

	"golang.org/x/image/draw"
)

// sizes are the icon resolutions written to the .ico file.
var sizes = []int{16, 24, 32, 48, 64, 128, 256}

// pngThreshold is the size from which images are stored as PNG entries; smaller
// sizes use BMP entries, which every Windows version understands.
const pngThreshold = 128

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: mkico <input.png> <output.ico>")
		os.Exit(2)
	}

	src, err := loadPNG(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "read png:", err)
		os.Exit(1)
	}

	data, err := encodeICO(src)
	if err != nil {
		fmt.Fprintln(os.Stderr, "encode ico:", err)
		os.Exit(1)
	}

	if err := os.WriteFile(os.Args[2], data, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "write ico:", err)
		os.Exit(1)
	}
	fmt.Println("wrote", os.Args[2])
}

// loadPNG decodes the PNG file at path.
func loadPNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, err := png.Decode(f)
	if err != nil {
		return nil, err
	}
	return img, nil
}

// encodeICO renders src at every size in sizes and packs the images into an
// .ico file.
func encodeICO(src image.Image) ([]byte, error) {
	type entry struct {
		size int
		data []byte
	}

	entries := make([]entry, 0, len(sizes))
	for _, size := range sizes {
		img := scale(src, size)

		var data []byte
		var err error
		if size >= pngThreshold {
			data, err = encodePNG(img)
			if err != nil {
				return nil, err
			}
		} else {
			data = encodeBMP(img)
		}
		entries = append(entries, entry{size: size, data: data})
	}

	// ICONDIR (6 bytes) followed by one ICONDIRENTRY (16 bytes) per image.
	headerSize := 6 + 16*len(entries)
	offset := headerSize
	for _, e := range entries {
		offset += len(e.data)
	}

	buf := make([]byte, 0, offset)
	buf = append(buf,
		0, 0, // reserved
		1, 0, // type: icon
		byte(len(entries)), 0, // image count
	)

	imageOffset := headerSize
	for _, e := range entries {
		dim := byte(e.size)
		if e.size >= 256 {
			dim = 0 // 0 means 256 in the ICO directory
		}
		buf = append(buf,
			dim, dim, // width, height
			0,    // palette colour count
			0,    // reserved
			1, 0, // colour planes
			32, 0, // bits per pixel
		)
		buf = binary.LittleEndian.AppendUint32(buf, uint32(len(e.data)))
		buf = binary.LittleEndian.AppendUint32(buf, uint32(imageOffset))
		imageOffset += len(e.data)
	}

	for _, e := range entries {
		buf = append(buf, e.data...)
	}

	return buf, nil
}

// scale resizes src to size x size using Catmull-Rom interpolation.
func scale(src image.Image, size int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
	return dst
}

// encodePNG encodes img as a PNG entry.
func encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// encodeBMP encodes img as a BMP entry: a BITMAPINFOHEADER, the bottom-up BGRA
// pixel data and the 1bpp transparency mask.
func encodeBMP(img *image.RGBA) []byte {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	xorSize := w * h * 4
	maskRowSize := ((w + 31) / 32) * 4
	maskSize := maskRowSize * h

	buf := make([]byte, 40+xorSize+maskSize)

	le := binary.LittleEndian
	le.PutUint32(buf[0:], 40)                        // biSize
	le.PutUint32(buf[4:], uint32(w))                 // biWidth
	le.PutUint32(buf[8:], uint32(2*h))               // biHeight (image + mask)
	le.PutUint16(buf[12:], 1)                        // biPlanes
	le.PutUint16(buf[14:], 32)                       // biBitCount
	le.PutUint32(buf[20:], uint32(xorSize+maskSize)) // biSizeImage

	// Pixel data, bottom row first, BGRA order.
	off := 40
	for y := h - 1; y >= 0; y-- {
		for x := 0; x < w; x++ {
			r, g, b, a := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			buf[off] = byte(b >> 8)
			buf[off+1] = byte(g >> 8)
			buf[off+2] = byte(r >> 8)
			buf[off+3] = byte(a >> 8)
			off += 4
		}
	}

	// Transparency mask: one bit per pixel, 1 = transparent.
	mask := buf[40+xorSize:]
	for y := h - 1; y >= 0; y-- {
		row := mask[(h-1-y)*maskRowSize:]
		for x := 0; x < w; x++ {
			if _, _, _, a := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA(); a == 0 {
				row[x/8] |= 1 << (7 - uint(x)%8)
			}
		}
	}

	return buf
}
