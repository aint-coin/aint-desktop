# aint-desktop

Desktop application for Aint.

A small Go application that combines:

* a **macaron** HTTP backend (`gopkg.in/macaron.v1`) listening on
  `127.0.0.1:4321`,
* a **native web view** window (`github.com/webview/webview_go`) that shows the
  backend's page — the Aint logo and the node download, built with Bootstrap,
* a **system tray** icon (`fyne.io/systray`) to reopen the window or quit.

Aint Desktop needs the **Aint node** and a **Java runtime** (21 or newer).
Neither is bundled. The Debian package depends on `aint` and `default-jre`; the
Windows installer downloads and installs the Eclipse Temurin JRE when no Java
runtime is present. The node is downloaded from the window: when the node files
are missing it shows a *Download Aint Node* button and the download progress;
once they are there, the button is replaced by the three node rows with their
Start/Stop buttons.

Everything the node needs lives in the **folder Aint Desktop was started from**
(the same folder as the `node1`, `node2` and `node3` directories): `aint-all.jar`
and `aint.conf` are written there, so that folder has to be writable. The Windows
installer therefore grants the built-in Users group write access to its
installation folder (`C:\Program Files\Aint Desktop` is read-only for standard
users otherwise); if the application still cannot write there — an old install,
or a folder it has no rights on — the window says so instead of failing silently.

From then on the window lists three nodes, each with a status dot and a
Start/Stop button. Every node runs in its own directory next to the application
— `node1`, `node2`, `node3` in the directory Aint Desktop was started from —
created on the node's first start with:

* `seedN.txt` and `aintN.conf`: a 15 word BIP39 seed (160 random bits plus the
  BIP39 checksum, all words from the standard English wordlist) and a copy of the
  downloaded `aint.conf` with the base58 form of that seed in its wallet section
  (which is how the node stores seeds), its own data directory, its own peer port
  (7331, 7332, 7333) and, on nodes 2 and 3, the REST API switched off — only
  node 1 serves it;
* `addressN.txt`: the address of the node's account, in the form the node shows
  for it. It is derived from the seed in the node's configuration in the same way
  the node derives it (an ML-DSA-87 key pair from the seed, then the account hash
  of its public key, so the derivation stays offline and nodes 2 and 3 need no
  REST API to report it). The window derives it again every time it asks, so the
  file is only a copy for the user: a file left behind by an older version, or one
  written before the seed was changed, is replaced and never shown;
* `nodeN.log`, the node's output, and the node's own data.

Nodes are started with `java -XX:+ExitOnOutOfMemoryError
--add-opens=java.base/java.util.concurrent.atomic=ALL-UNNAMED
--add-opens=java.base/sun.nio.ch=ALL-UNNAMED -jar aint-all.jar nodeN/aintN.conf`
(the JVM options are the ones the node's own `docker/entrypoint.sh` uses; without
them its RocksDB layer fails with `module java.base does not export sun.nio.ch`)
and stopped with SIGTERM, so they can close their database. `java` is looked up
through `JAVA_HOME`, the usual JRE installation folders (Eclipse Adoptium,
Oracle, Microsoft, Zulu) and only then `PATH`, so the JRE the installer puts in
place is found even by an application that still has the environment it was
started with. A node that has not exited a minute after being asked to stop is
killed. Quitting Aint Desktop — from the tray, or with Ctrl+C/a SIGTERM — stops
every running node first, so nothing is left behind. On Windows the nodes are
started without a console window (`CREATE_NO_WINDOW`), so nothing pops up over
the window. The running state is kept in memory: after restarting Aint Desktop
the window shows the nodes as stopped.

## Layout

```
.
├── aint/                       application package (previously `cms` in doolox)
│   ├── aint.go                 server + tray wiring, server address
│   ├── macaron.go              macaron setup, routes and handlers
│   ├── index.html              page the window shows (Bootstrap, logo, node download)
│   ├── node.go                 downloads the Aint node from the GitHub releases
│   ├── nodes.go                runs the three nodes (node1, node2, node3)
│   ├── base58.go               encodes seeds the way the node does
│   ├── static/                 Bootstrap and the page's script, embedded
│   ├── tray.go                 system tray icon and menu
│   └── window.go               native web view window (browser fallback)
├── assets/                     app icon (SVG/PNG/ICO) and the logo shown in the window
├── docs/release-notes/         the notes each release carries (v1.0.1.md, ...)
├── packaging/debian/           Debian package skeleton (.deb)
├── third_party/webview_go/     patched webview_go bindings (WebKitGTK 4.1, SetIcon)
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

The icons live in `assets/` and are shared by everything the application puts on
screen:

* the **system tray** icon,
* the **native window icon**, which window managers and taskbars show in the
  window list (the taskbar button on Windows, the window list on Linux) and,
  where the platform draws one, in the window title bar.
* the icon the Linux launcher and the `.deb` install for desktop menus.

`aint/window.go` hands the icon to every window it opens through
`webview.SetIcon` (added by the patch in `third_party/webview_go/`). On Linux it
passes the SVG rasterized at the sizes of the icon theme (16-256px), which GTK
exports as `_NET_WM_ICON` so that panels, taskbars and title bars draw the exact
size they need instead of scaling a single image — with only a large image, the
Cinnamon window list scaled it down and looked blurry. Those images also keep a
margin of 5% per side, because the artwork is a full-bleed disc while theme icons
are padded (Mint-Y fills 30 of its 32px); without it the window-list entry looked
about 10% bigger than the icons next to it. Every size is rasterized oversampled
(up to 8x, filtered back down in `internal/svgicon`), since drawing this artwork
directly at 16-32px leaves its thin strokes with stair-stepped edges.

On Windows the ICO resource is used, whose images are applied with `WM_SETICON`
(small = title bar, big = taskbar and Alt+Tab); the Windows binary is built
without an icon resource of its own, so setting the icon at runtime is what gives
the window its icon when it is started from a terminal. macOS draws no
per-window icon: the Dock and menu-bar icon comes from the application bundle
built by `build-dmg.sh`.

When the artwork changes, regenerate the derived files:

```sh
go run ./tools/mkico assets/trayicon.png assets/trayicon.ico   # Windows icon resource
go run ./tools/rendericons assets/trayicon.svg /tmp/icons      # PNG set installed by the .deb
```

`assets/trayicon.ico` must be a real icon resource (it is embedded in the binary
for the Windows tray and window icons and used by `installer.iss`); a PNG renamed
to `.ico` makes the Inno Setup build fail with `Icon file is invalid`.

## Releases

Bump the version in `version.iss`, then push to the `release` branch (or run the
**Release** workflow manually). The workflow builds:

* `dist/aint-desktop_<version>_amd64.deb`
* `dist/aint-desktop-setup-<version>.exe`
* `dist/Aint-Desktop-<version>.dmg`

and publishes them as a GitHub Release tagged `v<version>`. Pushes to other
branches (including `main`) only run the tests you run locally — no CI builds.

The release notes come from `docs/release-notes/v<version>.md` when that file
exists — write one for every version that brings something worth explaining —
and from the commits themselves (`--generate-notes`) when it does not.

The macOS `.dmg` target is currently disabled in the workflow (the macOS runner
is often queued for a long time); `./build-dmg.sh` still works locally on macOS.
