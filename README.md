# aint-desktop

Desktop application for Aint.

A small Go application that combines:

* a **macaron** HTTP backend (`gopkg.in/macaron.v1`) listening on
  `127.0.0.1:4321`,
* a **native web view** window (`github.com/webview/webview_go`) that loads the
  backend's hello world page,
* a **system tray** icon (`fyne.io/systray`) to reopen the window or quit.

## Layout

```
.
├── aint/                       application package (previously `cms` in doolox)
│   ├── aint.go                 server + tray wiring, server address
│   ├── macaron.go              macaron setup, routes and handlers
│   ├── hello.html              hello world page served by the backend
│   ├── tray.go                 system tray icon and menu
│   └── window.go               native web view window (browser fallback)
├── assets/                     tray icon (SVG for Linux, PNG for macOS, ICO for Windows)
├── packaging/debian/           Debian package skeleton (.deb)
├── third_party/webview_go/     patched webview_go bindings (WebKitGTK 4.1)
├── tools/rendericons/          rasterizes the SVG icon for the icon theme
├── .github/workflows/          build/release workflow
├── build-deb.sh                builds dist/aint-desktop_<version>_amd64.deb
├── build-dmg.sh                builds dist/Aint-Desktop-<version>.dmg
├── build.ps1                   builds the Windows binary
├── installer.iss               Inno Setup installer for Windows
├── version.iss                 single source of truth for the version
└── main.go                     embeds the icons and starts the app
```

## Prerequisites

The web view links through cgo to the platform web engine, so it cannot be
cross-compiled — build natively on each OS.

* **Linux**: `build-essential`, `libgtk-3-dev`, `libwebkit2gtk-4.1-dev`

  ```sh
  sudo apt-get install build-essential libgtk-3-dev libwebkit2gtk-4.1-dev
  ```

* **macOS**: Xcode Command Line Tools (`xcode-select --install`)
* **Windows**: Go 1.26+, MinGW-w64 (gcc/g++) and the WebView2 runtime

## Development

```sh
go run .            # tray icon + native web view window
go run . --browser  # tray icon + default browser instead of the web view
go test ./...       # tests
```

`make` targets: `build`, `run`, `test`, `vet`, `fmt`, `tidy`, `clean`,
`build-deb`, `build-dmg`, and `help`.

## Icons

The icons live in `assets/`. When the artwork changes, regenerate the derived
files:

```sh
go run ./tools/mkico assets/trayicon.png assets/trayicon.ico   # Windows icon resource
go run ./tools/rendericons assets/trayicon.svg /tmp/icons      # PNG set installed by the .deb
```

`assets/trayicon.ico` must be a real icon resource (it is embedded in the binary
for the Windows tray icon and used by `installer.iss`); a PNG renamed to `.ico`
makes the Inno Setup build fail with `Icon file is invalid`.

## Releases

Bump the version in `version.iss`, then push to the `release` branch (or run the
**Release** workflow manually). The workflow builds:

* `dist/aint-desktop_<version>_amd64.deb`
* `dist/aint-desktop-setup-<version>.exe`
* `dist/Aint-Desktop-<version>.dmg`

and publishes them as a GitHub Release tagged `v<version>`. Pushes to other
branches (including `main`) only run the tests you run locally — no CI builds.

The macOS `.dmg` target is currently disabled in the workflow (the macOS runner
is often queued for a long time); `./build-dmg.sh` still works locally on macOS.
