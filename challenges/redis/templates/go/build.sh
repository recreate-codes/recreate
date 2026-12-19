#!/bin/sh
# Runs once before the tests: compiles your server.
set -e
cd /app
go build -o /tmp/redis-server ./app
