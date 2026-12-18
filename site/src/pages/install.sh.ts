// Serves /install.sh: downloads the right recreate binary from GitHub Releases.
const repo = import.meta.env.PUBLIC_REPO ?? "OWNER/recreate";

export function GET() {
  const script = `#!/bin/sh
set -eu
os=$(uname -s | tr '[:upper:]' '[:lower:]')
arch=$(uname -m)
case "$arch" in x86_64|amd64) arch=amd64 ;; arm64|aarch64) arch=arm64 ;; *) echo "Unsupported CPU: $arch"; exit 1 ;; esac
case "$os" in darwin|linux) ;; *) echo "Unsupported OS: $os. On Windows, see the install page."; exit 1 ;; esac
url="https://github.com/${repo}/releases/latest/download/recreate-$os-$arch"
dir="\${RECREATE_INSTALL_DIR:-$HOME/.local/bin}"
mkdir -p "$dir"
echo "Downloading $url"
curl -fsSL "$url" -o "$dir/recreate"
chmod +x "$dir/recreate"
echo "Installed recreate to $dir/recreate"
case ":$PATH:" in *":$dir:"*) ;; *) echo "Add $dir to your PATH to run it from anywhere." ;; esac
command -v docker >/dev/null 2>&1 || echo "Next: install Docker from https://docs.docker.com/get-started/get-docker/"
`;
  return new Response(script, { headers: { "Content-Type": "text/plain; charset=utf-8" } });
}
