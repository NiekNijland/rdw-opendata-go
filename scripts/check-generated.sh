#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

backup="$(mktemp -d)"
trap 'rm -rf "$backup"' EXIT

cp ./*_gen.go "$backup"/
go run tools/generate/main.go
golangci-lint fmt ./*_gen.go

for file in ./*_gen.go; do
  if ! cmp -s "$file" "$backup/$(basename "$file")"; then
    cp "$backup"/*_gen.go .
    echo "generated file $file is out of date; run go run tools/generate/main.go && golangci-lint fmt" >&2
    exit 1
  fi
done
