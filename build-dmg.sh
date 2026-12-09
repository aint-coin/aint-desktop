#!/bin/sh
# Build a macOS .app bundle and a .dmg disk image for AINT Desktop.
#
# Requires: an AINT Desktop binary at bin/aint-desktop (native or universal)
# and macOS (hdiutil).
#
# Usage:    ./build-dmg.sh
# Output:   dist/AINT-Desktop-<version>.dmg (contains AINT Desktop.app and an
#           /Applications link)
set -eu

ROOT="$(cd "$(dirname "$0")" && pwd)"
APP_NAME="AINT Desktop"
VERSION="$(sed -n 's/^#define MyAppVersion "\([^"]*\)".*/\1/p' "$ROOT/version.iss" | head -n1)"

if [ -z "$VERSION" ]; then
    echo "error: could not read MyAppVersion from $ROOT/version.iss" >&2
    exit 1
fi

BINARY="$ROOT/bin/aint-desktop"
if [ ! -f "$BINARY" ]; then
    echo "error: $BINARY not found — build the macOS binary first (make build)" >&2
    exit 1
fi

STAGE="$ROOT/build/macos"
APP_DIR="$STAGE/$APP_NAME.app"
CONTENTS="$APP_DIR/Contents"
MACOS_DIR="$CONTENTS/MacOS"
RESOURCES="$CONTENTS/Resources"
OUT_DIR="$ROOT/dist"
DMG="$OUT_DIR/AINT-Desktop-${VERSION}.dmg"

rm -rf "$STAGE"
mkdir -p "$MACOS_DIR" "$RESOURCES"

# 1. The executable and the tray icon assets.
install -m 0755 "$BINARY" "$MACOS_DIR/aint-desktop"
cp -R "$ROOT/assets" "$RESOURCES/assets"

# 2. Info.plist — LSUIElement hides the Dock icon (AINT Desktop is a menu-bar
#    app that opens a web view window on demand).
cat > "$CONTENTS/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>CFBundleName</key>
    <string>$APP_NAME</string>
    <key>CFBundleDisplayName</key>
    <string>$APP_NAME</string>
    <key>CFBundleIdentifier</key>
    <string>com.aint.desktop</string>
    <key>CFBundleVersion</key>
    <string>$VERSION</string>
    <key>CFBundleShortVersionString</key>
    <string>$VERSION</string>
    <key>CFBundleExecutable</key>
    <string>aint-desktop</string>
    <key>CFBundlePackageType</key>
    <string>APPL</string>
    <key>LSMinimumSystemVersion</key>
    <string>10.15</string>
    <key>NSHighResolutionCapable</key>
    <true/>
    <key>LSUIElement</key>
    <true/>
</dict>
</plist>
EOF

# 3. Assemble the disk image with the .app and a /Applications symlink.
STAGING="$STAGE/dmg"
mkdir -p "$STAGING"
cp -R "$APP_DIR" "$STAGING/"
ln -s /Applications "$STAGING/Applications"

mkdir -p "$OUT_DIR"
rm -f "$DMG"
hdiutil create -volname "$APP_NAME" -srcfolder "$STAGING" -ov -format UDZO "$DMG"

echo "Built $DMG"
