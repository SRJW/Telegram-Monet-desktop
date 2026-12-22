#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

echo "==> Running Go unit tests..."
go test -v ./...

rm -rf dist
mkdir -p dist

echo "==> Building Windows x64 (.exe)..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-H windowsgui -s -w" -o dist/Telegram-Monet-Desktop.exe .
(cd dist && zip -q Telegram-Monet-Desktop-win64.zip Telegram-Monet-Desktop.exe)

build_mac_app() {
  local arch="$1"
  local label="$2"
  local stage="dist/_stage_${arch}"
  local app_dir="${stage}/Telegram Monet Desktop.app"

  echo "==> Building macOS (${label}: darwin/${arch})..."
  mkdir -p "${app_dir}/Contents/MacOS" "${app_dir}/Contents/Resources"
  CGO_ENABLED=0 GOOS=darwin GOARCH="${arch}" go build -ldflags="-s -w" -o "${app_dir}/Contents/MacOS/TelegramMonetDesktop" .
  chmod 0755 "${app_dir}/Contents/MacOS/TelegramMonetDesktop"

  cat > "${app_dir}/Contents/Info.plist" << 'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleDevelopmentRegion</key>
  <string>en</string>
  <key>CFBundleExecutable</key>
  <string>TelegramMonetDesktop</string>
  <key>CFBundleIdentifier</key>
  <string>com.c3r5b8.telegram-monet-desktop</string>
  <key>CFBundleInfoDictionaryVersion</key>
  <string>6.0</string>
  <key>CFBundleName</key>
  <string>Telegram Monet Desktop</string>
  <key>CFBundleDisplayName</key>
  <string>Telegram Monet Desktop</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleShortVersionString</key>
  <string>1.0.0</string>
  <key>CFBundleVersion</key>
  <string>1</string>
  <key>LSMinimumSystemVersion</key>
  <string>11.0</string>
  <key>NSHighResolutionCapable</key>
  <true/>
</dict>
</plist>
PLIST

  (cd "${stage}" && zip -qry "../Telegram-Monet-Desktop-macOS-${arch}.zip" "Telegram Monet Desktop.app")
  rm -rf "${stage}"
}

build_mac_app "arm64" "Apple Silicon"
build_mac_app "amd64" "Intel"

echo "==> Build outputs:"
ls -lh dist/
file dist/Telegram-Monet-Desktop.exe
