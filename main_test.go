package main

import (
	"testing"
)

// TestIconAssetsEmbedded guards the embedded image assets: the tray icon, the
// window icon and the logo the page displays are all read from them at runtime.
func TestIconAssetsEmbedded(t *testing.T) {
	for _, asset := range []struct {
		name string
		data []byte
	}{
		{name: "trayicon.svg", data: iconSVG},
		{name: "trayicon.png", data: iconPNG},
		{name: "trayicon.ico", data: iconICO},
		{name: "logo.png", data: logoPNG},
	} {
		if len(asset.data) == 0 {
			t.Errorf("%s was not embedded", asset.name)
		}
	}
}
