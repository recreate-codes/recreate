#!/bin/sh
# Starts your server. The tester runs this for every stage.
exec /tmp/redis-server "$@"
