#!/bin/sh
# Builds avif.wasm, avif.wasm.gz and ../libavif.go in a container.
# Usage: ./build.sh [build flags], e.g. ./build.sh --env OMP_NUM_THREADS=4 to limit make jobs.
set -e

cd "$(dirname "$0")"

engine=${CONTAINER_ENGINE:-podman}

$engine build "$@" --target build -t avif-build -f Containerfile .

id=$($engine create avif-build)
trap '$engine rm -f "$id" >/dev/null' EXIT

$engine cp "$id:/work/lib/avif.wasm" avif.wasm
$engine cp "$id:/work/lib/avif.wasm.gz" avif.wasm.gz
$engine cp "$id:/work/libavif.go" ../libavif.go
