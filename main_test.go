package main

import (
	"testing"
)

// TestIconAssetsEmbedded guards the embedded icon assets: the tray icon and the
// window icon are both read from them at runtime.
func TestIconAssetsEmbedded(t *testing.T) {
	for _, asset := range []struct {
		name string
		data []byte
	}{
		{name: "trayicon.svg", data: iconSVG},
		{name: "trayicon.png", data: iconPNG},
		{name: "trayicon.ico", data: iconICO},
	} {
		if len(asset.data) == 0 {
			t.Errorf("%s was not embedded", asset.name)
		}
	}
}
