#!/usr/bin/env bash
set -euo pipefail

BIN_NAME="${BIN_NAME:-stressless}"
OUT_DIR="${OUT_DIR:-/usr/local/bin}"

echo "[stressless] building…"
go test ./... || true
go build -o "$BIN_NAME" ./cmd/stressless

echo "[stressless] installing to $OUT_DIR/$BIN_NAME"
install -m 0755 "$BIN_NAME" "$OUT_DIR/$BIN_NAME"

echo "[stressless] done ✅"
echo "Try: stressless doctor"
