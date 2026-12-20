#!/bin/sh
# Builds every file a GitHub Release needs into dist/.
#   VERSION   release version (default: dev)
#   REPO      owner/name on GitHub, baked into the CLI (default: $GITHUB_REPOSITORY)
#   SITE_URL  the stage site, baked into the CLI
set -eu
cd "$(dirname "$0")/.."
VERSION="${VERSION:-dev}"
REPO="${REPO:-${GITHUB_REPOSITORY:-OWNER/recreate}}"
SITE_URL="${SITE_URL:-http://localhost:4321}"
rm -rf dist && mkdir -p dist

for challenge_dir in challenges/*/; do
  c=$(basename "$challenge_dir")
  # Testers run inside Docker, so they are always Linux.
  for arch in amd64 arm64; do
    CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath -ldflags "-s -w" \
      -o "dist/tester-$c-linux-$arch" "./challenges/$c/tester"
  done
  go run "./challenges/$c/tester" --list-json > "dist/stages-$c.json"
  langs=""
  for lang_dir in "$challenge_dir"templates/*/; do
    lang=$(basename "$lang_dir")
    tar -czf "dist/template-$c-$lang.tar.gz" -C "$lang_dir" .
    langs="$langs${langs:+,}\"$lang\""
  done
  echo "[$langs]" > "dist/languages-$c.json"
done

LDFLAGS="-s -w -X main.version=$VERSION -X main.repo=$REPO -X main.siteURL=$SITE_URL"
for target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64; do
  os=${target%/*}; arch=${target#*/}
  ext=""; [ "$os" = windows ] && ext=".exe"
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "$LDFLAGS" \
    -o "dist/recreate-$os-$arch$ext" ./cli
done
# recreate update reads this to learn the latest version.
echo "$VERSION" > dist/version.txt
(cd dist && sha256sum * > checksums.txt)
ls dist
