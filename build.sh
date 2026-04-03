#!/usr/bin/env bash
set -euo pipefail

APP="flac2mp3"
VERSION="${1:-$(git describe --tags --always --dirty 2>/dev/null || echo "dev")}"
BUILD_DIR="build"

rm -rf "$BUILD_DIR"
mkdir -p "$BUILD_DIR"

LDFLAGS="-s -w -X main.version=${VERSION}"

targets=(
  "darwin/amd64"
  "darwin/arm64"
  "linux/amd64"
  "linux/arm64"
  "windows/amd64"
  "windows/arm64"
)

for target in "${targets[@]}"; do
  os="${target%/*}"
  arch="${target#*/}"
  output="${BUILD_DIR}/${APP}-${os}-${arch}"
  if [ "$os" = "windows" ]; then
    output="${output}.exe"
  fi
  echo "Building ${os}/${arch}..."
  GOOS="$os" GOARCH="$arch" go build -ldflags "$LDFLAGS" -o "$output" .
done

echo ""
echo "Build complete:"
ls -lh "$BUILD_DIR"/
