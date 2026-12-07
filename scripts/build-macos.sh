#!/usr/bin/env bash
# Build "Clash Bench.app" (native macOS window, Universal: arm64 + x86_64).
#
# Usage:  scripts/build-macos.sh [version]
# Output: dist/Clash Bench.app  and  dist/clash-bench-macos.dmg
#
# Optional bundled helpers: put `mihomo` / `nexttrace` executables in ./bin/
# (repo root) and they are copied into Contents/Resources/bin. Otherwise the
# app finds mihomo from Clash Verge / Clash Party / Homebrew automatically.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
VERSION="${1:-$(git -C "$ROOT" describe --tags --always 2>/dev/null | sed 's/^v//' || echo 1.0.0)}"
APP_NAME="Clash Bench"
DIST="$ROOT/dist"
APP="$DIST/$APP_NAME.app"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

command -v go >/dev/null || { echo "需要 Go 1.23+（brew install go）" >&2; exit 1; }
xcode-select -p >/dev/null 2>&1 || { echo "需要 Xcode 命令行工具（xcode-select --install）" >&2; exit 1; }

echo "==> 编译 arm64 / x86_64"
cd "$ROOT/go-src"
for arch in arm64 amd64; do
  CGO_ENABLED=1 GOOS=darwin GOARCH="$arch" MACOSX_DEPLOYMENT_TARGET=13.0 \
    CGO_CXXFLAGS="-Wno-deprecated-literal-operator" \
    go build -trimpath -ldflags="-s -w" -o "$WORK/clash-bench-$arch" .
done

echo "==> 组装 $APP_NAME.app"
rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
lipo -create -output "$APP/Contents/MacOS/clash-bench" "$WORK/clash-bench-arm64" "$WORK/clash-bench-amd64"

# App icon: app.ico (largest frame 256px) -> AppIcon.icns
ICONSET="$WORK/AppIcon.iconset"
mkdir -p "$ICONSET"
sips -s format png "$ROOT/go-src/app.ico" --out "$WORK/icon.png" >/dev/null
for s in 16 32 128 256; do
  sips -z "$s" "$s" "$WORK/icon.png" --out "$ICONSET/icon_${s}x${s}.png" >/dev/null
done
for s in 16 32 128; do
  d=$((s * 2))
  sips -z "$d" "$d" "$WORK/icon.png" --out "$ICONSET/icon_${s}x${s}@2x.png" >/dev/null
done
iconutil -c icns "$ICONSET" -o "$APP/Contents/Resources/AppIcon.icns"

cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key><string>$APP_NAME</string>
  <key>CFBundleDisplayName</key><string>$APP_NAME</string>
  <key>CFBundleIdentifier</key><string>io.github.ryantens.clash-bench</string>
  <key>CFBundleExecutable</key><string>clash-bench</string>
  <key>CFBundleIconFile</key><string>AppIcon</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>$VERSION</string>
  <key>CFBundleVersion</key><string>$VERSION</string>
  <key>CFBundleDevelopmentRegion</key><string>zh_CN</string>
  <key>LSMinimumSystemVersion</key><string>13.0</string>
  <key>LSApplicationCategoryType</key><string>public.app-category.utilities</string>
  <key>NSHighResolutionCapable</key><true/>
  <key>NSHumanReadableCopyright</key><string>MIT License</string>
  <key>NSAppTransportSecurity</key>
  <dict><key>NSAllowsLocalNetworking</key><true/></dict>
</dict>
</plist>
PLIST

for tool in mihomo nexttrace; do
  if [ -x "$ROOT/bin/$tool" ]; then
    mkdir -p "$APP/Contents/Resources/bin"
    cp "$ROOT/bin/$tool" "$APP/Contents/Resources/bin/$tool"
    echo "    已内置 $tool"
  fi
done

echo "==> Ad-hoc 签名"
codesign --force --deep --sign - "$APP"
codesign --verify --deep "$APP"

echo "==> 打包 dmg"
DMG="$DIST/clash-bench-macos.dmg"
STAGE="$WORK/dmg"
mkdir -p "$STAGE"
ditto "$APP" "$STAGE/$APP_NAME.app"
ln -s /Applications "$STAGE/Applications"
rm -f "$DMG" "$DIST/clash-bench-macos.zip"
hdiutil create -volname "$APP_NAME" -srcfolder "$STAGE" -fs HFS+ \
  -format UDZO -imagekey zlib-level=9 -ov "$DMG" >/dev/null

echo "完成：$APP"
echo "      $DMG"
