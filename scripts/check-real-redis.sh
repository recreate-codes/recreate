#!/bin/sh
# Runs the redis challenge's tester against real Redis, to check that every
# test expects what Redis really does. Needs Go and Docker.
#   REDIS_IMAGE  the Redis image to test against (default: redis:8)
#   ONLY         run just this stage number
set -eu
root="$(cd "$(dirname "$0")/.." && pwd)"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
arch=$(docker info --format '{{.Architecture}}' | sed 's/x86_64/amd64/; s/aarch64/arm64/')
CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -o "$work/tester" "$root/challenges/redis/tester"
mkdir "$work/app"
cat > "$work/app/run.sh" <<'EOF'
#!/bin/sh
cd /app
rm -f dump.rdb
exec redis-server --save '' "$@"
EOF
docker run --rm --network none \
  -e RECREATE_ONLY="${ONLY:-}" \
  -v "$work/app:/app" -v "$work/tester:/tester" \
  "${REDIS_IMAGE:-redis:8}" /tester
