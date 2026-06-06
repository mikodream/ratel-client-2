#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
FRONTEND_DIR="$ROOT_DIR/vue-client"
OUTPUT_DIR="$ROOT_DIR/build"
GOCACHE_DIR="$ROOT_DIR/.gocache"
APP_NAME="Ratel Workbench"
APP_DIR="$OUTPUT_DIR/$APP_NAME.app"
APP_CONTENTS_DIR="$APP_DIR/Contents"
APP_MACOS_DIR="$APP_CONTENTS_DIR/MacOS"
APP_RESOURCES_DIR="$APP_CONTENTS_DIR/Resources"
BIN_NAME="ratel-workbench"
BIN_PATH="$APP_MACOS_DIR/$BIN_NAME"

mkdir -p "$OUTPUT_DIR" "$GOCACHE_DIR"

pushd "$FRONTEND_DIR" >/dev/null
npm run build
popd >/dev/null

rm -rf "$APP_DIR"
mkdir -p "$APP_MACOS_DIR" "$APP_RESOURCES_DIR"

env \
  CGO_ENABLED=1 \
  GOCACHE="$GOCACHE_DIR" \
  GOOS=darwin \
  GOARCH="$(go env GOARCH)" \
  go build -o "$BIN_PATH" .

cat > "$APP_CONTENTS_DIR/Info.plist" <<'EOF'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleDevelopmentRegion</key>
  <string>zh_CN</string>
  <key>CFBundleDisplayName</key>
  <string>Ratel Workbench</string>
  <key>CFBundleExecutable</key>
  <string>ratel-workbench</string>
  <key>CFBundleIdentifier</key>
  <string>org.miko.ratel-workbench</string>
  <key>CFBundleInfoDictionaryVersion</key>
  <string>6.0</string>
  <key>CFBundleName</key>
  <string>Ratel Workbench</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleShortVersionString</key>
  <string>1.0.0</string>
  <key>CFBundleVersion</key>
  <string>1</string>
  <key>LSMinimumSystemVersion</key>
  <string>11.0</string>
  <key>NSAppTransportSecurity</key>
  <dict>
    <key>NSAllowsArbitraryLoads</key>
    <true/>
    <key>NSAllowsArbitraryLoadsInWebContent</key>
    <true/>
    <key>NSAllowsLocalNetworking</key>
    <true/>
  </dict>
  <key>NSHighResolutionCapable</key>
  <true/>
</dict>
</plist>
EOF

echo "built macOS app bundle: $APP_DIR"
