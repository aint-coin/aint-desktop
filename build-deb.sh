#!/bin/sh
# Build a .deb package for Aint Desktop (Debian / Ubuntu / Linux Mint).
#
# Requires: go with cgo plus the GTK 3 and WebKitGTK 4.1 development headers,
# and dpkg-deb:
#   sudo apt-get install build-essential libgtk-3-dev libwebkit2gtk-4.1-dev
# Usage:    ./build-deb.sh
# Output:   dist/aint-desktop_<version>_amd64.deb
set -eu

ROOT="$(cd "$(dirname "$0")" && pwd)"
STAGE="$ROOT/build/deb"
OUT_DIR="$ROOT/dist"

# Version lives in version.iss (single source of truth, shared with installer.iss).
VERSION="$(sed -n 's/^#define MyAppVersion "\([^"]*\)".*/\1/p' "$ROOT/version.iss" | head -n1)"
ARCH="amd64"
PKG="aint-desktop"

if [ -z "$VERSION" ]; then
    echo "error: could not read MyAppVersion from $ROOT/version.iss" >&2
    exit 1
fi

DEB_NAME="${PKG}_${VERSION}_${ARCH}.deb"

# 1. Build the Linux binary (links WebKitGTK via cgo, so the dev headers and a
#    C compiler are needed).
( cd "$ROOT" && make build )

# 2. Assemble the staging directory from the committed packaging files
#    (DEBIAN/ control + maintainer scripts, usr/bin launcher, desktop entry).
rm -rf "$STAGE"
mkdir -p "$STAGE"
cp -R "$ROOT/packaging/debian/." "$STAGE/"

# 3. Application files -> /opt/aint-desktop (the Linux equivalent of Program
#    Files).
mkdir -p "$STAGE/opt/aint-desktop"
install -m 0755 "$ROOT/bin/aint-desktop" "$STAGE/opt/aint-desktop/aint-desktop"
cp -R "$ROOT/assets" "$STAGE/opt/aint-desktop/assets"

# 4. Icons -> hicolor theme + pixmaps fallback (the .desktop uses
#    Icon=aint-desktop). Render PNGs at multiple sizes from the tray icon SVG
#    (reusing the project's Go deps, so no ImageMagick/rsvg is needed), then
#    install them along with a pixmaps copy that desktop menus can find even
#    without an icon-theme cache.
( cd "$ROOT" && go run ./tools/rendericons assets/trayicon.svg "$STAGE/.icons" )

for S in 16 24 32 48 64 128 256; do
    mkdir -p "$STAGE/usr/share/icons/hicolor/${S}x${S}/apps"
    cp "$STAGE/.icons/aint-desktop-${S}.png" "$STAGE/usr/share/icons/hicolor/${S}x${S}/apps/aint-desktop.png"
done
mkdir -p "$STAGE/usr/share/icons/hicolor/scalable/apps"
cp "$ROOT/assets/trayicon.svg" "$STAGE/usr/share/icons/hicolor/scalable/apps/aint-desktop.svg"
mkdir -p "$STAGE/usr/share/pixmaps"
cp "$STAGE/.icons/aint-desktop-256.png" "$STAGE/usr/share/pixmaps/aint-desktop.png"
rm -rf "$STAGE/.icons"

# 5. Make the launcher and maintainer scripts executable.
chmod 0755 "$STAGE/usr/bin/aint-desktop"
chmod 0755 "$STAGE/DEBIAN/postinst" "$STAGE/DEBIAN/postrm"

# 6. Substitute the version placeholder in the control file, then fill in
#    Installed-Size (in KiB) so dpkg-deb doesn't warn.
sed -i "s/@VERSION@/$VERSION/" "$STAGE/DEBIAN/control"
SIZE_KB="$(du -sk "$STAGE" | cut -f1)"
sed -i '/^Installed-Size:/d' "$STAGE/DEBIAN/control"
printf 'Installed-Size: %s\n' "$SIZE_KB" >> "$STAGE/DEBIAN/control"

# 7. Build the package.
mkdir -p "$OUT_DIR"
dpkg-deb --build "$STAGE" "$OUT_DIR/$DEB_NAME"

echo "Built $OUT_DIR/$DEB_NAME"
