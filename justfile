# Run `just` to list the recipes. Needs Go 1.27.5+ and Docker.

pro := env("RECREATE_PRO_DIR", justfile_directory() / "../recreate-pro")
cli := justfile_directory() / "dist/recreate-$(go env GOOS)-$(go env GOARCH)"

# On this machine, the CLI downloads from dist/ instead of GitHub Releases.
export RECREATE_RELEASE_URL := "file://" + justfile_directory() / "dist"

_default:
    @just --list --unsorted

# VERSION is the release version, REPO the owner/name on GitHub and SITE_URL
# the stage site. All three are baked into the CLI.

# Build every file a GitHub Release needs into dist/
package:
    #!/bin/sh
    set -eu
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
        # Without these, tar on macOS adds a ._ metadata file next to each file.
        COPYFILE_DISABLE=1 tar --no-xattrs -czf "dist/template-$c-$lang.tar.gz" -C "$lang_dir" .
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

# Start a challenge from your local build, in try/<challenge>-<language>
try challenge language: package
    @mkdir -p try
    @"{{ cli }}" init {{ quote(challenge) }} --language {{ quote(language) }} {{ quote("try" / challenge + "-" + language) }}
    @echo "Here, use 'just recreate' in place of 'recreate':"
    @echo "  cd try/{{ challenge }}-{{ language }} && just recreate test"

# Run your local build of the CLI in the current folder, like `just recreate test`
[no-cd]
[no-exit-message]
[positional-arguments]
@recreate *args:
    "{{ cli }}" "$@"

# For each challenge and each language with a reference solution, `recreate init`
# from dist/, confirm the untouched template fails stage 1, then drop in the
# solution and pass every stage with `recreate test`. The solutions are in the
# private recreate-pro repo, next to this one or at RECREATE_PRO_DIR.

# Run every reference solution through every stage, or only `just e2e kv "go python"`
e2e challenge="" languages="":
    #!/bin/sh
    set -eu
    root=$PWD
    pro={{ quote(pro) }}
    challenges={{ quote(challenge) }}
    languages={{ quote(languages) }}
    if [ ! -d "$pro/solutions" ]; then
      echo "No reference solutions at $pro/solutions. Clone the private recreate-pro repo next to this one, or set RECREATE_PRO_DIR." >&2
      exit 1
    fi
    [ -d dist ] || just package >/dev/null
    cli="{{ cli }}"
    # Never sync these runs to a real account, even if this machine is logged in.
    export RECREATE_NO_SYNC=1
    work=$(mktemp -d)
    trap 'rm -rf "$work"' EXIT
    cd "$work"

    for challenge in ${challenges:-$(ls "$root/challenges")}; do
      [ -d "$pro/solutions/$challenge" ] || { echo "FAIL: no reference solution for $challenge in $pro/solutions"; exit 1; }
      for lang in ${languages:-$(ls "$pro/solutions/$challenge")}; do
        [ -d "$pro/solutions/$challenge/$lang" ] || continue
        echo "=== $challenge / $lang"
        "$cli" init "$challenge" --language "$lang"
        cd "recreate-$challenge-$lang"
        if "$cli" test >/dev/null 2>&1; then
          echo "FAIL: the untouched $lang template passed stage 1"; exit 1
        fi
        solution="$pro/solutions/$challenge/$lang"
        [ -d "$solution/stages" ] || cp -R "$solution/app/." app/
        stages=$(grep -c '"slug"' .recreate/stages.json)
        # Step through the first stages one by one to check each unlocks the
        # next. Long challenges then jump to the last stage, which reruns all.
        i=1
        while [ "$i" -le "$stages" ]; do
          # With code for every stage, each stage is tested with its own.
          # The newest stage's code is in app/.
          if [ -d "$solution/stages" ]; then
            code=$(ls -d "$solution/stages/$(printf %03d "$i")"-* 2>/dev/null || echo "$solution/app")
            rm -rf app && cp -R "$code" app
          fi
          "$cli" test >/dev/null 2>&1 || { echo "FAIL: $challenge $lang stage $i"; "$cli" test; exit 1; }
          i=$((i + 1))
          if [ "$i" -eq 4 ] && [ "$stages" -gt 10 ] && [ ! -d "$solution/stages" ]; then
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

# Checks that every test expects what Redis really does. REDIS_IMAGE is the
# Redis image to test against.

# Run the kv tester against real Redis 8, or only one stage of it
check-real-redis stage="": (_tester "kv")
    #!/bin/sh
    set -eu
    work=$(mktemp -d)
    trap 'rm -rf "$work"' EXIT
    cat > "$work/run.sh" <<'EOF'
    #!/bin/sh
    cd /app
    rm -f dump.rdb
    exec redis-server --save '' "$@"
    EOF
    docker run --rm --network none \
      -e RECREATE_ONLY={{ quote(stage) }} \
      -v "$work:/app" -v "$PWD/.real/kv:/tester" \
      "${REDIS_IMAGE:-redis:8}" /tester

# Checks that every test expects what GPUI really does. Stages that implement
# the platform traits are skipped: the challenge's traits are smaller than
# GPUI's. GPUI_REV is the zed-industries/gpui commit to test against. Needs
# network, and takes a few minutes the first time.

# Run the gpui tester's app-level stages against the real gpui crate, or only one
check-real-gpui stage="": (_tester "gpui")
    #!/bin/sh
    set -eu
    docker build -q -t recreate-real-gpui - <<'EOF' >/dev/null
    FROM rust:1.100-slim
    RUN apt-get update && apt-get install -y --no-install-recommends git build-essential pkg-config \
        libfontconfig-dev libwayland-dev libx11-xcb-dev libxkbcommon-dev libxkbcommon-x11-dev
    EOF
    # The volumes keep downloads and compiled dependencies between runs.
    docker run --rm \
      -e RECREATE_REAL_GPUI="${GPUI_REV:-c267f389bcaee615f712d2dfcd9c6154471852d7}" \
      -e RECREATE_ONLY={{ quote(stage) }} -e CARGO_TARGET_DIR=/cache/target \
      -v recreate-gpui-cache:/cache -v recreate-gpui-cargo:/usr/local/cargo/registry \
      -v "$PWD/.real/gpui:/tester" recreate-real-gpui /tester

# Build one tester for the machine Docker runs on.
_tester challenge:
    #!/bin/sh
    set -eu
    arch=$(docker info --format '{{{{.Architecture}}' | sed 's/x86_64/amd64/; s/aarch64/arm64/')
    CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -o ".real/{{ challenge }}" "./challenges/{{ challenge }}/tester"
