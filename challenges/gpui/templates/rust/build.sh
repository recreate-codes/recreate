#!/bin/sh
# Runs once before the tests: compiles your library and the counter.
set -e
cd "$(dirname "$0")"
cargo build --quiet --offline
