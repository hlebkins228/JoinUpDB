#!/usr/bin/env bash
set -euo pipefail

shopt -s globstar
files=()
for file in **/*.go; do
    case "$file" in
        vendor/*|*/vendor/*|*.gen.go) continue ;;
    esac
    files+=("$file")
done

unformatted=$(gofmt -l "${files[@]}")
if [[ -n "$unformatted" ]]; then
    printf 'Run gofmt -w on these files:\n%s\n' "$unformatted" >&2
    exit 1
fi

go vet -tags=integration,e2e ./...
go tool gocyclo -over 10 "${files[@]}"
go run ./cmd/halstead "${files[@]}"
