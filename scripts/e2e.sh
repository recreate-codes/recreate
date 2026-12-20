#!/bin/sh
# End-to-end check: for each challenge and each language with a reference
# solution, `recreate init` from a local dist/, confirm the untouched template
# fails stage 1, then drop in the reference solution and pass every stage with
# `recreate test`. Needs Docker.
#   CHALLENGES  challenges to check (default: all)
#   LANGS       languages to check (default: every language with a solution)
#   RECREATE_PRO_DIR  the private recreate-pro repo, which holds the reference
#               solutions at solutions/<challenge>/<language> (default: ../recreate-pro)
set -eu
root="$(cd "$(dirname "$0")/.." && pwd)"
pro="${RECREATE_PRO_DIR:-$root/../recreate-pro}"
if [ ! -d "$pro/solutions" ]; then
  echo "No reference solutions at $pro/solutions. Clone the private recreate-pro repo next to this one, or set RECREATE_PRO_DIR." >&2
  exit 1
fi
[ -d "$root/dist" ] || "$root/scripts/package.sh" >/dev/null
arch=$(go env GOARCH)
cli="$root/dist/recreate-$(go env GOOS)-$arch"
export RECREATE_RELEASE_URL="file://$root/dist"
# Never sync these runs to a real account, even if this machine is logged in.
export RECREATE_NO_SYNC=1
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cd "$work"

for challenge in ${CHALLENGES:-$(ls "$root/challenges")}; do
  [ -d "$pro/solutions/$challenge" ] || { echo "FAIL: no reference solution for $challenge in $pro/solutions"; exit 1; }
  for lang in ${LANGS:-$(ls "$pro/solutions/$challenge")}; do
    [ -d "$pro/solutions/$challenge/$lang" ] || continue
    echo "=== $challenge / $lang"
    "$cli" init "$challenge" --language "$lang"
    cd "recreate-$challenge-$lang"
    if "$cli" test >/dev/null 2>&1; then
      echo "FAIL: the untouched $lang template passed stage 1"; exit 1
    fi
    cp -R "$pro/solutions/$challenge/$lang/app/." app/
    stages=$(grep -c '"slug"' .recreate/stages.json)
    # Step through the first stages one by one to check each unlocks the
    # next. Long challenges then jump to the last stage, which reruns all.
    i=1
    while [ "$i" -le "$stages" ]; do
      "$cli" test >/dev/null 2>&1 || { echo "FAIL: $challenge $lang stage $i"; "$cli" test; exit 1; }
      i=$((i + 1))
      if [ "$i" -eq 4 ] && [ "$stages" -gt 10 ]; then
        sed -i.bak "s/^stage = .*/stage = $stages/" recreate.toml && rm -f recreate.toml.bak
        i=$stages
      fi
    done
    grep -q "stage = $stages" recreate.toml
    git log --oneline | grep -q "Start the challenge"
    echo "ok: $challenge $lang passed all $stages stages"
    cd ..
  done
done
