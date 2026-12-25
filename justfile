# Run `just` to list the recipes. Needs Go 1.27.5+ and Docker.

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

# Checks that every test expects what GPUI really does. GPUI_REV is the
# zed-industries/gpui commit to test against. GPUI draws with Mesa's software
# GPU. Needs network, and takes a few minutes the first time.

# Run the gpui tester against the real gpui crate, or only one stage of it
check-real-gpui stage="": (_tester "gpui")
    #!/bin/sh
    set -eu
    docker build -q -t recreate-real-gpui - <<'EOF' >/dev/null
    FROM rust:1.100-slim
    RUN apt-get update && apt-get install -y --no-install-recommends git build-essential pkg-config \
        libfontconfig-dev libwayland-dev libx11-xcb-dev libxkbcommon-dev libxkbcommon-x11-dev \
        xvfb mesa-vulkan-drivers
    # There's no cursor theme here, so GPUI has to use the cursors of the X server.
    RUN echo 'Xcursor.theme: core' > /root/.Xdefaults
    EOF
    # The volumes keep downloads and compiled dependencies between runs.
    docker run --rm \
      -e RECREATE_REAL_GPUI="${GPUI_REV:-c267f389bcaee615f712d2dfcd9c6154471852d7}" \
      -e RECREATE_ONLY={{ quote(stage) }} -e CARGO_TARGET_DIR=/cache/target \
      -v recreate-gpui-cache:/cache -v recreate-gpui-cargo:/usr/local/cargo/registry \
      -v "$PWD/challenges/gpui/templates/rust/fonts:/usr/share/fonts/plex:ro" \
      -v "$PWD/.real/gpui:/tester" recreate-real-gpui /tester

# Build one tester for the machine Docker runs on.
_tester challenge:
    #!/bin/sh
    set -eu
    arch=$(docker info --format '{{{{.Architecture}}' | sed 's/x86_64/amd64/; s/aarch64/arm64/')
    CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -o ".real/{{ challenge }}" "./challenges/{{ challenge }}/tester"
