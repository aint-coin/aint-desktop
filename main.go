package main

import (
	_ "embed"
	"flag"

	"aint-desktop/aint"
)

//go:embed assets/trayicon.svg
var trayIconSVG []byte

//go:embed assets/trayicon.png
var trayIconPNG []byte

//go:embed assets/trayicon.ico
var trayIconICO []byte

func main() {
	browser := flag.Bool("browser", false, "open the AINT Desktop interface in the default web browser instead of the native web view")
	flag.Parse()

	aint.Start(aint.TrayIcon{
		SVG: trayIconSVG,
		PNG: trayIconPNG,
		ICO: trayIconICO,
	}, !*browser)
}
