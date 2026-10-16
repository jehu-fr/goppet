#!/usr/bin/env bash
#
# Build the Goppet player and configuration tool.
#
# The default target is a self-contained Windows/amd64 binary. Thanks to the
# pure-Go Windows audio backend, no C toolchain (and no cgo) is required, so
# this works out of the box from Debian/WSL.
#
# Usage:
#   ./scripts/build.sh                # -> dist/goppet.exe, dist/goppet-config.exe
#   GOOS=linux GOARCH=amd64 ./scripts/build.sh
#   ./scripts/build.sh out
#
set -euo pipefail

cd "$(dirname "$0")/.."

OUT="${1:-dist}"
GOOS="${GOOS:-windows}"
GOARCH="${GOARCH:-amd64}"

SUFFIX=""
if [ "$GOOS" = "windows" ]; then
	SUFFIX=".exe"
fi

mkdir -p "$OUT"

LDFLAGS="-s -w"

echo ">> player       ($GOOS/$GOARCH)"
CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" \
	go build -trimpath -ldflags "$LDFLAGS" -o "$OUT/goppet$SUFFIX" .

echo ">> config tool  ($GOOS/$GOARCH)"
CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" \
	go build -trimpath -ldflags "$LDFLAGS" -o "$OUT/goppet-config$SUFFIX" ./cmd/goppet-config

echo
echo "Done. Output in $OUT/:"
ls -la "$OUT"
