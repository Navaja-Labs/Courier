#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

VERSION="${VERSION:-0.1.0-dev}"
OUT="$ROOT/dist"
mkdir -p "$OUT"

echo "Resolving Go module dependencies..."
go mod tidy

echo "Building static Linux amd64 binary..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
  -trimpath -ldflags="-s -w -X main.version=$VERSION" \
  -o "$OUT/navaja-courier" ./cmd/courier

echo "Building static Windows amd64 binary..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build \
  -trimpath -ldflags="-s -w -X main.version=$VERSION" \
  -o "$OUT/navaja-courier.exe" ./cmd/courier

echo "Release binaries created in $OUT"
