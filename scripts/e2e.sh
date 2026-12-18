#!/bin/sh
# End-to-end check: for each language, `recreate init` from a local dist/,
# confirm the untouched template fails stage 1, then drop in the reference
# solution and pass all stages with `recreate test`. Needs Docker.
set -eu
root="$(cd "$(dirname "$0")/.." && pwd)"
[ -d "$root/dist" ] || "$root/scripts/package.sh" >/dev/null
arch=$(go env GOARCH)
cli="$root/dist/recreate-$(go env GOOS)-$arch"
export RECREATE_RELEASE_URL="file://$root/dist"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cd "$work"

for lang in ${LANGS:-python go node}; do
  echo "=== $lang"
  "$cli" init kv --language "$lang"
  cd "recreate-kv-$lang"
  if "$cli" test >/dev/null 2>&1; then
    echo "FAIL: the untouched $lang template passed stage 1"; exit 1
  fi
  cp -R "$root/challenges/kv/solutions/$lang/app/." app/
  stages=$(grep -c '"slug"' .recreate/stages.json)
  i=1
  while [ "$i" -le "$stages" ]; do
    "$cli" test >/dev/null 2>&1 || { echo "FAIL: $lang stage $i"; "$cli" test; exit 1; }
    i=$((i + 1))
  done
  grep -q "stage = $stages" recreate.toml
  git log --oneline | grep -q "Start the challenge"
  echo "ok: $lang passed all $stages stages"
  cd ..
done
