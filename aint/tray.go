package aint

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"

	"fyne.io/systray"

	"aint-desktop/internal/svgicon"
)

// appName is the user-facing name of the application, used by the tray icon and
// the native web view window.
const appName = "Aint Desktop"

// trayIconSize is the edge length, in pixels, of the tray icon rendered on
// Linux; panels scale it down to their own size.
const trayIconSize = 64

// windowIconSizes are the edge lengths handed to the native window. The window
// manager, panel or taskbar picks the size it draws instead of scaling a single
// image, which is what keeps the window-list icon sharp; they match the sizes
// installed into the icon theme.
var windowIconSizes = []int{16, 24, 32, 48, 64, 128, 256}

// windowIconInset is the transparent margin, in pixels, that a size x size
// window icon keeps around the artwork.
//
// Panels draw window icons and theme icons in the same box, and theme icons keep
// a margin: Mint-Y's 24px icons, the ones next to the Aint window on Cinnamon,
// fill 22px. This artwork is a full-bleed disc, so without the same margin the
// window-list entry looks about 10% bigger than its neighbours.
func windowIconInset(size int) int {
	return size / 20
}

// Icon holds the icon assets of the application. The same artwork is used for
// the system tray icon and for the native window icon, which window managers and
// taskbars show in the window list and, where the platform draws one, in the
// window title bar.
type Icon struct {
	// SVG is rasterized for the tray and window icons on Linux.
	SVG []byte
	// PNG is used for the tray icon on macOS and other non-Windows platforms.
	PNG []byte
	// ICO is used for the tray and window icons on Windows.
	ICO []byte
}

// bytes returns the icon bytes that are appropriate for the tray icon of the
// current operating system.
func (i Icon) bytes() ([]byte, error) {
	switch runtime.GOOS {
	case "windows":
		return i.ICO, nil
	case "linux":
		data, err := renderSVGIcon(i.SVG, trayIconSize)
		if err != nil {
			return nil, fmt.Errorf("render Linux tray icon: %w", err)
		}
		return data, nil
	default:
		return i.PNG, nil
	}
}

// windowIcons returns the icon images that the native window of the current
// operating system expects: PNG images at windowIconSizes for the GTK backend,
// the ICO resource for the Win32 backend (it already holds every size) and
// nothing on macOS, which has no per-window icon.
func (i Icon) windowIcons() ([][]byte, error) {
	switch runtime.GOOS {
	case "windows":
		return [][]byte{i.ICO}, nil
	case "linux":
		images := make([][]byte, 0, len(windowIconSizes))
		for _, size := range windowIconSizes {
			data, err := renderWindowIcon(i.SVG, size)
			if err != nil {
				return nil, fmt.Errorf("render %dpx Linux window icon: %w", size, err)
			}
			images = append(images, data)
		}
		return images, nil
	default:
		// macOS keeps its icon in the application bundle; windows have none.
		return nil, nil
	}
}

// runTray shows the Aint Desktop tray icon and blocks until the tray is quit.
// onShutdown is called after the tray icon has been removed so the rest of
// the application can shut down cleanly.
func runTray(icon Icon, useWebView bool, onShutdown func()) {
	iconData, err := icon.bytes()
	if err != nil {
		log.Fatalf("prepare tray icon: %v", err)
	}

	// Quitting from a terminal (Ctrl+C or a SIGTERM) takes the same path as
	// the tray's Quit entry, so the nodes are stopped either way.
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-signals
		systray.Quit()
	}()

	systray.Run(func() {
		systray.SetIcon(iconData)
		systray.SetTitle(appName)
		systray.SetTooltip(appName + " is running")

		systray.SetOnTapped(func() {
			launchWindow(useWebView)
		})

		mOpen := systray.AddMenuItem("Open "+appName, "Open the "+appName+" window")

		go func() {
			for {
				select {
				case <-mOpen.ClickedCh:
					launchWindow(useWebView)
				}
			}
		}()

		quit := systray.AddMenuItem("Quit", "Quit "+appName)

		go func() {
			<-quit.ClickedCh
			systray.Quit()
		}()
	}, func() {
		if onShutdown != nil {
			onShutdown()
		}
	})
}

// renderSVGIcon rasterizes the SVG icon into a size x size PNG.
func renderSVGIcon(svg []byte, size int) ([]byte, error) {
	return svgicon.RenderPNG(svg, size)
}

// renderWindowIcon rasterizes the window icon: the SVG at size x size pixels,
// inset by the margin that keeps it in line with the theme icons drawn next to
// it.
func renderWindowIcon(svg []byte, size int) ([]byte, error) {
	return svgicon.RenderInsetPNG(svg, size, windowIconInset(size))
}

// openBrowser opens the given URL in the system's default web browser.
func openBrowser(url string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}

	// The browser is started without a console window on Windows too.
	runInBackground(cmd)

	return cmd.Start()
}
