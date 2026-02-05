#!/data/data/com.termux/files/usr/bin/bash
set -euo pipefail

echo "[stressless] build…"
go test ./... || true
go build -o stressless ./cmd/stressless

echo "[stressless] install → $PREFIX/bin/stressless"
install -D -m 0755 ./stressless "$PREFIX/bin/stressless"

echo "[stressless] done ✅"
echo "Try: stressless doctor"
