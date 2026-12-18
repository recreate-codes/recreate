#!/bin/sh
# Starts your server. The tester runs this for every stage.
exec python3 -u /app/app/main.py "$@"
