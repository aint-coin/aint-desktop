package webview

import (
	"bytes"
	"encoding/binary"
	"os"
	"testing"
)

// testICOImage is one image of a synthetic ICO resource.
type testICOImage struct {
	size int
	data []byte
}

// buildICO assembles an ICO resource from images, so the parser can be tested
// on every platform (the parser only runs in the Win32 backend).
func buildICO(images []testICOImage) []byte {
	header := make([]byte, icoHeaderSize+icoDirEntrySize*len(images))
	binary.LittleEndian.PutUint16(header[2:4], 1) // type: icon
	binary.LittleEndian.PutUint16(header[4:6], uint16(len(images)))

	offset := len(header)
	var body []byte
	for i, image := range images {
		entry := header[icoHeaderSize+i*icoDirEntrySize:]

		dimension := byte(image.size)
		if image.size >= 256 {
			dimension = 0 // 0 stores 256
		}
		entry[0] = dimension                                                  // width
		entry[1] = dimension                                                  // height
		binary.LittleEndian.PutUint16(entry[4:6], 1)                          // colour planes
		binary.LittleEndian.PutUint16(entry[6:8], 32)                         // bits per pixel
		binary.LittleEndian.PutUint32(entry[8:12], uint32(len(image.data)))   // bytes
		binary.LittleEndian.PutUint32(entry[12:16], uint32(offset+len(body))) // offset

		body = append(body, image.data...)
	}

	return append(header, body...)
}

// TestParseICO checks that the Win32 backend can split the embedded icon into
// per-size images.
func TestParseICO(t *testing.T) {
	small := []byte("16px icon resource")
	large := []byte("256px icon resource")

	images, err := parseICO(buildICO([]testICOImage{{size: 16, data: small}, {size: 256, data: large}}))
	if err != nil {
		t.Fatalf("parseICO: %v", err)
	}
	if len(images) != 2 {
		t.Fatalf("got %d images, want 2", len(images))
	}
	if images[0].size != 16 || !bytes.Equal(images[0].data, small) {
		t.Fatalf("first image = %d bytes at %dpx, want %d bytes at 16px",
			len(images[0].data), images[0].size, len(small))
	}
	if images[1].size != 256 || !bytes.Equal(images[1].data, large) {
		t.Fatalf("second image = %d bytes at %dpx, want %d bytes at 256px",
			len(images[1].data), images[1].size, len(large))
	}
}

// TestParseICOInvalid checks that malformed data is rejected instead of
// producing out-of-range slices.
func TestParseICOInvalid(t *testing.T) {
	valid := buildICO([]testICOImage{{size: 16, data: []byte("x")}})

	wrongType := append([]byte(nil), valid...)
	binary.LittleEndian.PutUint16(wrongType[2:4], 2) // type: cursor

	reserved := append([]byte(nil), valid...)
	binary.LittleEndian.PutUint16(reserved[0:2], 1)

	// Point the image data past the end of the file.
	beyond := append([]byte(nil), valid...)
	binary.LittleEndian.PutUint32(beyond[icoHeaderSize+12:], 4096)

	tests := map[string][]byte{
		"no data":           nil,
		"short header":      valid[:icoHeaderSize-1],
		"not an icon":       wrongType,
		"non-zero reserved": reserved,
		"no images":         buildICO(nil),
		"truncated entries": valid[:icoHeaderSize+icoDirEntrySize-1],
		"image beyond data": beyond,
	}

	for name, data := range tests {
		if _, err := parseICO(data); err == nil {
			t.Errorf("%s: parseICO returned no error", name)
		}
	}
}

// TestParseAssetICO parses the icon the application embeds, so a regenerated
// asset cannot silently lose the images the Win32 backend asks for.
func TestParseAssetICO(t *testing.T) {
	data, err := os.ReadFile("../../assets/trayicon.ico")
	if err != nil {
		t.Skipf("icon asset not available: %v", err)
	}

	images, err := parseICO(data)
	if err != nil {
		t.Fatalf("parseICO: %v", err)
	}
	if len(images) == 0 {
		t.Fatal("parsed no images")
	}

	for _, size := range []int{16, 32} {
		image, ok := iconImageFor(images, size)
		if !ok {
			t.Fatalf("no image for %dpx", size)
		}
		if image.size != size {
			t.Errorf("image for %dpx is %dpx, want an exact match", size, image.size)
		}
	}
}

// TestIconImageFor checks the image the Win32 backend picks for the title bar
// (small) and the taskbar (big) icons.
func TestIconImageFor(t *testing.T) {
	images := []icoImage{
		{size: 16, data: []byte("16")},
		{size: 32, data: []byte("32")},
		{size: 256, data: []byte("256")},
	}

	for _, test := range []struct{ size, want int }{
		{size: 16, want: 16},
		{size: 20, want: 16},
		{size: 32, want: 32},
		{size: 40, want: 32},
		{size: 48, want: 32},
		{size: 256, want: 256},
		{size: 512, want: 256},
	} {
		image, ok := iconImageFor(images, test.size)
		if !ok {
			t.Fatalf("iconImageFor(%d) found no image", test.size)
		}
		if image.size != test.want {
			t.Errorf("iconImageFor(%d) = %dpx, want %dpx", test.size, image.size, test.want)
		}
	}

	if _, ok := iconImageFor(nil, 16); ok {
		t.Error("iconImageFor(nil) reported a match")
	}
}
