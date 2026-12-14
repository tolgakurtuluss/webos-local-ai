#!/bin/sh
# YEREL arka plan servisini (relay) yonetir. Uygulama bunu Luna servisi uzerinden calistirir.
# Elle: sh /media/developer/apps/usr/palm/applications/com.tk.localai/start.sh [start|stop|status] [port]
APP="$(cd "$(dirname "$0")" && pwd)"
DIR=/home/root/llm
PIDF="$DIR/relay.pid"
PORT="${2:-8884}"
case "$PORT" in ''|*[!0-9]*) PORT=8884 ;; esac
mkdir -p "$DIR"
alive() { [ -f "$PIDF" ] && kill -0 "$(cat "$PIDF")" 2>/dev/null; }
case "$1" in
  stop)
    alive && kill "$(cat "$PIDF")"
    sleep 1
    pkill llama-server 2>/dev/null
    rm -f "$PIDF"
    echo "Durduruldu"; exit 0 ;;
  status)
    if alive; then echo running; else echo stopped; fi; exit 0 ;;
esac
if alive; then echo "Zaten calisiyor"; exit 0; fi
# islemci mimarisine gore ikili dosyalari sec (arm64 yoksa 32-bit ARM'a geri don)
case "$(uname -m)" in
  aarch64|arm64) ARCH=arm64 ;;
  armv7*|armv8l|armhf) ARCH=armv7 ;;
  *) ARCH=armv7 ;;
esac
pick() { if [ -f "$APP/bin/$1-$ARCH" ]; then echo "$APP/bin/$1-$ARCH"; else echo "$APP/bin/$1-armv7"; fi; }
LLAMA="$(pick llama-server)"; RELAY="$(pick relay)"
[ -f "$RELAY" ] && [ -f "$LLAMA" ] || { echo "Bu paket $(uname -m) icin ikili dosya icermiyor"; exit 1; }
# eski surumden kalan surecleri temizle
[ -f "$DIR/pids" ] && kill $(cat "$DIR/pids") 2>/dev/null && rm -f "$DIR/pids"
pkill llama-server 2>/dev/null
chmod +x "$LLAMA" "$RELAY"
if command -v setsid >/dev/null 2>&1; then S=setsid; else S=""; fi
$S nohup "$RELAY" -listen ":$PORT" -llama "$LLAMA" -data "$DIR" -ui "$APP/ui" -token-file "$APP/admin.token" > "$DIR/relay.log" 2>&1 &
echo $! > "$PIDF"
echo "$PORT" > "$DIR/port"
echo "Baslatildi ($ARCH)"
