#!/bin/sh
# Builds a self-contained santa-walk binary for each platform into dist/.
set -e
cd "$(dirname "$0")"
mkdir -p dist
for target in linux/amd64 linux/arm64 windows/amd64 darwin/amd64 darwin/arm64; do
  os=${target%/*}; arch=${target#*/}
  ext=""; [ "$os" = windows ] && ext=".exe"
  echo "building $os/$arch"
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags="-s -w" -o "dist/santa-walk-$os-$arch$ext" .
done
