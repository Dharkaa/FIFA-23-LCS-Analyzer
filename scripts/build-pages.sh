#!/usr/bin/env bash
# Membangun versi statis website ke docs/ untuk GitHub Pages.
# Jalankan ulang setiap kali kode Go, template, atau static/ berubah.
set -euo pipefail
cd "$(dirname "$0")/.."
rm -rf docs
mkdir -p docs/static
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o docs/static/lcs.wasm ./cmd/wasm
go run ./cmd/staticgen -out docs
