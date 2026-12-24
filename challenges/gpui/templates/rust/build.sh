#!/bin/sh
# Runs once before the tests: compiles your framework.
set -e
cd "$(dirname "$0")"
cargo build --lib --quiet --offline
