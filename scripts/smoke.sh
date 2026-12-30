#!/usr/bin/env bash
set -euo pipefail

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

go build -o "$TMP_DIR/thinkknit" ./cmd/thinkknit

"$TMP_DIR/thinkknit" version | grep -q "thinkknit v"

"$TMP_DIR/thinkknit" demo > "$TMP_DIR/demo.txt"
grep -q "TH001" "$TMP_DIR/demo.txt"
grep -q "TH002" "$TMP_DIR/demo.txt"
grep -q "100/100 (Grade A)" "$TMP_DIR/demo.txt"

"$TMP_DIR/thinkknit" audit examples/trace.jsonl --html "$TMP_DIR/think.html" --fail-on none > /dev/null
grep -q "<svg" "$TMP_DIR/think.html"

echo "smoke test passed"
