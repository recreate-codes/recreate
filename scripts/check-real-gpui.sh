#!/bin/sh
# Runs the gpui challenge's app-level stages against the real gpui crate, to
# check that every test expects what GPUI really does. Stages that implement
# the platform traits are skipped: the challenge's traits are smaller than
# GPUI's. Needs Go, Docker and network. Takes a few minutes the first time.
#   GPUI_REV  the zed-industries/gpui commit to test against
#   ONLY      run just this stage number
set -eu
root="$(cd "$(dirname "$0")/.." && pwd)"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
arch=$(docker info --format '{{.Architecture}}' | sed 's/x86_64/amd64/; s/aarch64/arm64/')
CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -o "$work/tester" "$root/challenges/gpui/tester"
docker build -q -t recreate-real-gpui - <<'EOF' >/dev/null
FROM rust:1.100-slim
RUN apt-get update && apt-get install -y --no-install-recommends git build-essential pkg-config \
    libfontconfig-dev libwayland-dev libx11-xcb-dev libxkbcommon-dev libxkbcommon-x11-dev
EOF
# The volumes keep downloads and compiled dependencies between runs.
docker run --rm \
  -e RECREATE_REAL_GPUI="${GPUI_REV:-c267f389bcaee615f712d2dfcd9c6154471852d7}" \
  -e RECREATE_ONLY="${ONLY:-}" -e CARGO_TARGET_DIR=/cache/target \
  -v recreate-gpui-cache:/cache -v recreate-gpui-cargo:/usr/local/cargo/registry \
  -v "$work/tester:/tester" recreate-real-gpui /tester
