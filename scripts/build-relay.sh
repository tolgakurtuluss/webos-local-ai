#!/usr/bin/env bash
# Go ile yazilmis relay sunucusunu statik derler (Go 1.22+): armv7 ve arm64.
set -euo pipefail
cd "$(dirname "$0")/../relay"
go vet ./...
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -ldflags="-s -w" -o relay-armv7 .
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o relay-arm64 .
echo "OK: relay/relay-armv7 relay/relay-arm64"
