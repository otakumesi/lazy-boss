#!/bin/sh
set -e
cd "$(dirname "$0")/src"
go vet ./...
go test ./...
for target in darwin/arm64 darwin/amd64 linux/arm64 linux/amd64; do
  CGO_ENABLED=0 GOOS=${target%/*} GOARCH=${target#*/} go build -trimpath -ldflags="-s -w" \
    -o "../dist/lazy-boss-${target%/*}-${target#*/}" .
done
