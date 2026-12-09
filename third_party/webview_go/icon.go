package webview

import (
	"encoding/binary"
	"errors"
)

// SetIcon sets the icon of the native window. Window managers and taskbars use
// it for the window list entry (the taskbar button on Windows, the window list
// on Linux) and, where the platform draws one, for the window title bar and the
// Alt+Tab switcher.
//
// images holds the icon at several pixel sizes: PNG images with the GTK backend,
// which passes them on as a pixbuf list so each window manager picks the size it
// draws instead of scaling one image, and a single ICO resource with the Win32
// backend, which already contains every size. The assets are embedded by the
// application, see assets/. The Cocoa backend ignores them, because macOS
// windows carry no icon of their own and the Dock icon comes from the
// application bundle.
//
// Like the other setters it must be called from the UI thread.
func (w *webview) SetIcon(images ...[]byte) {
	if len(images) == 0 {
		return
	}
	setIcons(w.Window(), images)
}

// icoImage is one image of an ICO resource.
type icoImage struct {
	// size is the edge length in pixels.
	size int
	// data is the image: a BMP icon resource or a PNG image.
	data []byte
}

// errInvalidICO reports ICO data that cannot be parsed.
var errInvalidICO = errors.New("webview: invalid ICO data")

const (
	// icoHeaderSize is the size of the ICO file header.
	icoHeaderSize = 6
	// icoDirEntrySize is the size of one ICO directory entry.
	icoDirEntrySize = 16
)

// parseICO splits an ICO resource into its images. The Win32 backend hands
// Windows an image of the size it asks for (see iconImageFor) instead of
// leaving it to scale a single one, so the title bar icon stays sharp.
func parseICO(data []byte) ([]icoImage, error) {
	if len(data) < icoHeaderSize {
		return nil, errInvalidICO
	}

	// ICONDIR: reserved (0), type (1 = icon) and the number of images, each a
	// 16-bit little-endian field.
	reserved := binary.LittleEndian.Uint16(data[0:2])
	typ := binary.LittleEndian.Uint16(data[2:4])
	count := int(binary.LittleEndian.Uint16(data[4:6]))
	if reserved != 0 || typ != 1 || count == 0 {
		return nil, errInvalidICO
	}
	if len(data) < icoHeaderSize+count*icoDirEntrySize {
		return nil, errInvalidICO
	}

	images := make([]icoImage, 0, count)
	for i := 0; i < count; i++ {
		// ICONDIRENTRY: width, height, colour count, reserved, colour planes,
		// bits per pixel (one byte and one 16-bit field each), then the size
		// and offset of the image data (32-bit each).
		entry := data[icoHeaderSize+i*icoDirEntrySize:]
		size := int(entry[0])
		if size == 0 {
			// The width and height fields are one byte wide, so 256 is
			// stored as 0.
			size = 256
		}

		length := uint64(binary.LittleEndian.Uint32(entry[8:12]))
		offset := uint64(binary.LittleEndian.Uint32(entry[12:16]))
		if length == 0 || offset+length > uint64(len(data)) {
			return nil, errInvalidICO
		}

		images = append(images, icoImage{size: size, data: data[offset : offset+length]})
	}

	return images, nil
}

// iconImageFor returns the image that comes closest to a size x size pixel
// icon. Windows asks for a small image for the title bar and a larger one for
// the taskbar, and scales the result for high-DPI screens.
func iconImageFor(images []icoImage, size int) (icoImage, bool) {
	var best icoImage
	bestDistance := 0
	matched := false

	for _, image := range images {
		distance := image.size - size
		if distance < 0 {
			distance = -distance
		}
		if !matched || distance < bestDistance {
			best, bestDistance, matched = image, distance, true
		}
	}

	return best, matched
}
