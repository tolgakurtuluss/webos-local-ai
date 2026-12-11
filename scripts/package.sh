#!/usr/bin/env bash
# build-llama.sh ve build-relay.sh calistiktan sonra .ipk uretir. Gereken: npm i -g @webos-tools/cli
# build/ icinde bulunan mimarilerin hepsi pakete girer (llama-server-armv7, llama-server-arm64).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
mkdir -p app/bin && rm -f app/bin/llama-server-* app/bin/relay-*
for a in armv7 arm64; do
  if [ -f "build/llama-server-$a" ] && [ -f "relay/relay-$a" ]; then
    install -m 755 "build/llama-server-$a" "app/bin/llama-server-$a"
    install -m 755 "relay/relay-$a" "app/bin/relay-$a"
    echo "pakete eklendi: $a"
  fi
done
ls app/bin | grep -q armv7 || { echo "En azindan armv7 ikili dosyalari gerekli"; exit 1; }
rm -rf dist && mkdir -p dist
ares-package app service -o dist --no-minify
ls -la dist
