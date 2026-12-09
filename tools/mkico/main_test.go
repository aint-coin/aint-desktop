package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"testing"
)

// testIcon returns a small image with an opaque centre and transparent corners.
func testIcon() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			if (x-32)*(x-32)+(y-32)*(y-32) <= 28*28 {
				img.SetRGBA(x, y, color.RGBA{R: 0xcc, G: 0x20, B: 0x2e, A: 0xff})
			}
		}
	}
	return img
}

func TestEncodeICOHeader(t *testing.T) {
	data, err := encodeICO(testIcon())
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if len(data) < 6 {
		t.Fatalf("ico too short: %d bytes", len(data))
	}
	if got := binary.LittleEndian.Uint16(data[0:]); got != 0 {
		t.Fatalf("reserved = %d, want 0", got)
	}
	if got := binary.LittleEndian.Uint16(data[2:]); got != 1 {
		t.Fatalf("type = %d, want 1 (icon)", got)
	}
	if got := binary.LittleEndian.Uint16(data[4:]); int(got) != len(sizes) {
		t.Fatalf("image count = %d, want %d", got, len(sizes))
	}

	for i, size := range sizes {
		entry := data[6+16*i:]
		want := byte(size)
		if size >= 256 {
			want = 0
		}
		if entry[0] != want || entry[1] != want {
			t.Fatalf("entry %d dimensions = %dx%d, want %dx%d", i, entry[0], entry[1], want, want)
		}
		if got := binary.LittleEndian.Uint16(entry[4:]); got != 1 {
			t.Fatalf("entry %d planes = %d, want 1", i, got)
		}
		if got := binary.LittleEndian.Uint16(entry[6:]); got != 32 {
			t.Fatalf("entry %d bits per pixel = %d, want 32", i, got)
		}

		imgSize := binary.LittleEndian.Uint32(entry[8:])
		imgOffset := binary.LittleEndian.Uint32(entry[12:])
		if int(imgOffset)+int(imgSize) > len(data) {
			t.Fatalf("entry %d points past the end of the file", i)
		}

		img := data[imgOffset:]
		if size >= pngThreshold {
			if !bytes.HasPrefix(img, []byte{0x89, 'P', 'N', 'G'}) {
				t.Fatalf("entry %d is not a PNG entry", i)
			}
		} else if got := binary.LittleEndian.Uint32(img); got != 40 {
			t.Fatalf("entry %d biSize = %d, want 40", i, got)
		}
	}
}

func TestEncodeICOBMPMask(t *testing.T) {
	// The 16px entry is a BMP; its transparency mask must mark the transparent
	// corners so the icon does not render on a black square.
	data, err := encodeICO(testIcon())
	if err != nil {
		t.Fatalf("encode: %v", err)
	}

	entry := data[6:]
	offset := binary.LittleEndian.Uint32(entry[12:])
	size := binary.LittleEndian.Uint32(entry[8:])
	bmp := data[offset : offset+size]

	if got := binary.LittleEndian.Uint32(bmp[8:]); got != uint32(2*16) {
		t.Fatalf("biHeight = %d, want 32 (image + mask)", got)
	}

	xorSize := 16 * 16 * 4
	maskRowSize := ((16 + 31) / 32) * 4
	mask := bmp[40+xorSize:]
	if mask[0]&0x80 == 0 {
		t.Fatal("top-left pixel should be marked transparent in the AND mask")
	}
	if mask[maskRowSize*8+8/8]&(1<<(7-8%8)) != 0 {
		t.Fatal("centre pixel should be marked opaque in the AND mask")
	}
}
