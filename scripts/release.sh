#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
version="${1:?Pass a version such as v0.1.0}"
if [[ ! "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  printf 'Use a version such as v0.1.0\n' >&2
  exit 1
fi
commit="$(git rev-parse --short HEAD 2>/dev/null || echo unknown)"
mkdir -p dist
for platform in linux darwin; do
  for arch in amd64 arm64; do
    name="nvimwiz_${platform}_${arch}"
    mkdir -p "dist/$name"
    CGO_ENABLED=0 GOOS="$platform" GOARCH="$arch" go build -trimpath -ldflags "-s -w -X nvimwiz/internal/version.Version=$version -X nvimwiz/internal/version.Commit=$commit" -o "dist/$name/nvimwiz" ./cmd/nvimwiz
    tar -czf "dist/$name.tar.gz" -C dist "$name"
    rm -r "dist/$name"
  done
done
(
  cd dist
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum nvimwiz_*.tar.gz > checksums.txt
  else
    shasum -a 256 nvimwiz_*.tar.gz > checksums.txt
  fi
)
