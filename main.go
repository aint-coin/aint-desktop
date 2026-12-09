package main

import (
	_ "embed"
	"flag"

	"aint-desktop/aint"
)

//go:embed assets/trayicon.svg
var iconSVG []byte

//go:embed assets/trayicon.png
var iconPNG []byte

//go:embed assets/trayicon.ico
var iconICO []byte

//go:embed assets/logo.png
var logoPNG []byte

func main() {
	browser := flag.Bool("browser", false, "open the Aint Desktop interface in the default web browser instead of the native web view")
	flag.Parse()

	aint.Start(aint.Icon{
		SVG: iconSVG,
		PNG: iconPNG,
		ICO: iconICO,
	}, logoPNG, !*browser)
}
