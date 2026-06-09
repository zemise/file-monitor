#!/bin/bash
set -e

APP_NAME="文件监控工具"
BUNDLE_NAME="FileMonitor"
VERSION="${1:-$(cat VERSION)}"
BUILD_DIR="build/${BUNDLE_NAME}.app"
ICONSET_DIR="build/${BUNDLE_NAME}.iconset"
SVG_FILE="app.svg"

echo "==> 打包 ${APP_NAME} v${VERSION}"

# Clean
rm -rf "${BUILD_DIR}" "${ICONSET_DIR}"

# --- Convert SVG to ICNS ---
echo "==> 从 app.svg 生成图标"
mkdir "${ICONSET_DIR}"

svg_to_png() {
  local name="$1"
  local size="$2"
  rsvg-convert -w "${size}" -h "${size}" "${SVG_FILE}" -o "${ICONSET_DIR}/${name}"
}

svg_to_png "icon_16x16.png"       16
svg_to_png "icon_16x16@2x.png"    32
svg_to_png "icon_32x32.png"       32
svg_to_png "icon_32x32@2x.png"    64
svg_to_png "icon_128x128.png"    128
svg_to_png "icon_128x128@2x.png" 256
svg_to_png "icon_256x256.png"    256
svg_to_png "icon_256x256@2x.png" 512
svg_to_png "icon_512x512.png"    512
svg_to_png "icon_512x512@2x.png" 1024

iconutil -c icns "${ICONSET_DIR}" -o build/icon.icns
rm -rf "${ICONSET_DIR}"
echo "  icon.icns 已生成"

# --- Bundle ---
mkdir -p "${BUILD_DIR}/Contents/MacOS"
mkdir -p "${BUILD_DIR}/Contents/Resources"

# Binary
cp file-monitor "${BUILD_DIR}/Contents/MacOS/"

# Frontend
cp -r dist "${BUILD_DIR}/Contents/Resources/"

# Icon
cp build/icon.icns "${BUILD_DIR}/Contents/Resources/"

# Info.plist
sed "s/__VERSION__/${VERSION}/g" build/Info.plist > "${BUILD_DIR}/Contents/Info.plist"

echo ""
echo "==> 打包完成: ${BUILD_DIR}"
echo "    可双击运行或拖入 /Applications"
