#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

VERSION="${VERSION:-0.1.0-dev}"
OUT="$ROOT/dist"
mkdir -p "$OUT"

echo "Downloading Go module dependencies..."
go mod tidy

echo "Building Linux amd64..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
  -trimpath -ldflags="-s -w -X main.version=$VERSION" \
  -o "$OUT/courier-linux-amd64" ./cmd/courier

echo "Building Windows amd64..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build \
  -trimpath -ldflags="-s -w -X main.version=$VERSION" \
  -o "$OUT/courier-windows-amd64.exe" ./cmd/courier

echo "Release binaries created in $OUT"
