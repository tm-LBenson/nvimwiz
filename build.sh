#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
version="${VERSION:-dev}"
commit="$(git rev-parse --short HEAD 2>/dev/null || echo unknown)"
mkdir -p dist
go build -trimpath -ldflags "-s -w -X nvimwiz/internal/version.Version=$version -X nvimwiz/internal/version.Commit=$commit" -o dist/nvimwiz ./cmd/nvimwiz
printf 'Built dist/nvimwiz\nRun ./dist/nvimwiz to open the wizard.\n'
