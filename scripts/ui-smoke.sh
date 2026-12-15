#!/usr/bin/env bash
# Relay'i sahte motorla başlatır ve arayüzü jsdom'da iki dilde dener; kumanda gezinmesini de dener. Gereken: go, node, python3, npm (jsdom).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
WORK="$(mktemp -d)"
trap 'kill $(jobs -p) 2>/dev/null || true; rm -rf "$WORK"' EXIT
mkdir -p "$WORK/data" "$WORK/node"
head -c 100000 /dev/urandom > "$WORK/data/test.gguf"
(cd "$ROOT/relay" && CGO_ENABLED=0 go build -o "$WORK/relay" .)
(cd "$WORK/node" && npm init -y >/dev/null && npm install --silent jsdom >/dev/null)
"$WORK/relay" -listen :18884 -data "$WORK/data" -llama "$ROOT/tests/fake-llama.py" -ui "$ROOT/app/ui" \
  -token-file "$WORK/admin.token" -initd "$WORK/nope" -luna "$ROOT/tests/fake-luna.sh" > "$WORK/relay.log" 2>&1 &
for i in $(seq 1 40); do [ -s "$WORK/admin.token" ] && curl -s localhost:18884/api/version >/dev/null && break; sleep 0.25; done
echo "== tv komutları"
node "$ROOT/tests/tvcmd-test.js"
echo "== kumanda"
NODE_PATH="$WORK/node/node_modules" node "$ROOT/tests/nav-test.js"
for lang in en tr; do
  echo "== $lang"
  NODE_PATH="$WORK/node/node_modules" node "$ROOT/tests/ui-smoke.js" 18884 "$WORK/admin.token" "$lang"
done
