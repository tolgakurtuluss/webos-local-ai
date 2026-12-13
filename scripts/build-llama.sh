#!/usr/bin/env bash
# llama-server'i LG webOS icin statik derler. ARCH=armv7 (varsayilan, NEON, softfp) veya ARCH=arm64.
# Gereken: armv7 icin gcc/g++-arm-linux-gnueabi, arm64 icin gcc/g++-aarch64-linux-gnu, ayrica cmake make git
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(dirname "$HERE")"
ARCH="${ARCH:-armv7}"
LLAMA_REF="${LLAMA_REF:-a956a852c9c8bc1fb07206364838ddef299178c0}"
OUT="${OUT:-$ROOT/build}"
case "$ARCH" in
  armv7) TRIPLE=arm-linux-gnueabi; PROC=arm; F="-O3 -march=armv7-a -mfpu=neon-vfpv4 -mfloat-abi=softfp"; STUB=1 ;;
  arm64) TRIPLE=aarch64-linux-gnu; PROC=aarch64; F="-O3 -march=armv8-a"; STUB=0 ;;
  *) echo "ARCH=armv7|arm64"; exit 1 ;;
esac
mkdir -p "$OUT"
cd "$OUT"
[ -d llama.cpp ] || git clone https://github.com/ggml-org/llama.cpp
cd llama.cpp
git fetch --depth 1 origin "$LLAMA_REF" && git checkout -q FETCH_HEAD
LDF="-static"
if [ "$STUB" = 1 ]; then
  # Ubuntu'nun cross libstdc++ paketinde eksik olan iki futex sembolu icin kucuk yedek
  "$TRIPLE-g++" ${F/-O3/-O2} -std=c++17 -c "$HERE/futex_stub.cpp" -o "$OUT/futex_stub-$ARCH.o"
  LDF="-static $OUT/futex_stub-$ARCH.o"
fi
cmake -B "build-$ARCH" \
  -DCMAKE_SYSTEM_NAME=Linux -DCMAKE_SYSTEM_PROCESSOR=$PROC \
  -DCMAKE_C_COMPILER=$TRIPLE-gcc -DCMAKE_CXX_COMPILER=$TRIPLE-g++ \
  -DCMAKE_C_FLAGS="$F" -DCMAKE_CXX_FLAGS="$F" -DCMAKE_EXE_LINKER_FLAGS="$LDF" \
  -DGGML_NATIVE=OFF -DGGML_OPENMP=OFF -DGGML_LLAMAFILE=OFF -DBUILD_SHARED_LIBS=OFF \
  -DLLAMA_CURL=OFF -DLLAMA_OPENSSL=OFF -DLLAMA_BUILD_TESTS=OFF -DLLAMA_BUILD_EXAMPLES=OFF \
  -DLLAMA_USE_PREBUILT_UI=OFF \
  -DLLAMA_BUILD_SERVER=ON -DCMAKE_BUILD_TYPE=Release
cmake --build "build-$ARCH" -j"$(nproc)" --target llama-server
"$TRIPLE-strip" -o "$OUT/llama-server-$ARCH" "build-$ARCH/bin/llama-server"
echo "OK: $OUT/llama-server-$ARCH"
