#!/usr/bin/env bash
# Builds the Linux CLIs into dist/. Same commit and Go version give the same bytes. usage: build-release.sh <version>
set -euo pipefail
v=${1:?usage: build-release.sh <version>}
cd "$(dirname "$0")/.."
rm -rf dist && mkdir dist
for arch in amd64 arm64; do
  CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath -buildvcs=false -ldflags "-s -w -X main.version=$v" -o "dist/embra-pack-$arch" ./cmd/cli
  tar -C dist --owner=0 --group=0 --mtime=@0 --transform "s/embra-pack-$arch/embra-pack/" -cf - "embra-pack-$arch" | gzip -n > "dist/embra-pack-v$v-linux-$arch.tar.gz"
done
(cd dist && sha256sum ./*.tar.gz | sed 's# \./# #' > SHA256SUMS)
cat dist/SHA256SUMS
