#!/bin/sh
# Install the MetaEngine Protobuf -> Go (net/http) generator (self-contained; no .NET required).
#
#   curl -fsSL https://raw.githubusercontent.com/meta-engine/metaengine-protobuf-go-nethttp/main/install.sh | sh
#
# Environment overrides:
#   VERSION   release to install (default: latest), e.g. VERSION=0.0.2
#   BINDIR    install directory (default: $HOME/.local/bin)
#   BASE_URL  override the release base URL (for mirrors / testing; supports file://)
set -eu

REPO="meta-engine/metaengine-protobuf-go-nethttp"
BIN="metaengine-protobuf-go-nethttp"
VERSION="${VERSION:-latest}"
BINDIR="${BINDIR:-$HOME/.local/bin}"

err() { echo "install: $*" >&2; exit 1; }

os=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$os" in
  darwin) os=darwin ;;
  linux)  os=linux ;;
  *) err "unsupported OS '$os' — download the Windows zip from the Releases page" ;;
esac

arch=$(uname -m)
case "$arch" in
  x86_64 | amd64) arch=amd64 ;;
  arm64 | aarch64) arch=arm64 ;;
  *) err "unsupported architecture '$arch'" ;;
esac

asset="${BIN}_${os}_${arch}.tar.gz"

if [ -n "${BASE_URL:-}" ]; then
  base="${BASE_URL%/}"
elif [ "$VERSION" = "latest" ]; then
  base="https://github.com/${REPO}/releases/latest/download"
else
  base="https://github.com/${REPO}/releases/download/v${VERSION#v}"
fi

if command -v curl >/dev/null 2>&1; then
  dl() { curl -fsSL "$1" -o "$2"; }
elif command -v wget >/dev/null 2>&1; then
  dl() { wget -qO "$2" "$1"; }
else
  err "need curl or wget"
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "Downloading ${asset} (${VERSION})..."
dl "${base}/${asset}" "${tmp}/${asset}" || err "download failed: ${base}/${asset}"
dl "${base}/checksums.txt" "${tmp}/checksums.txt" || err "download failed: ${base}/checksums.txt"

want=$(awk -v a="$asset" '$2 == a {print $1}' "${tmp}/checksums.txt" | head -n1)
[ -n "$want" ] || err "no checksum entry for ${asset}"
if command -v sha256sum >/dev/null 2>&1; then
  got=$(sha256sum "${tmp}/${asset}" | awk '{print $1}')
elif command -v shasum >/dev/null 2>&1; then
  got=$(shasum -a 256 "${tmp}/${asset}" | awk '{print $1}')
else
  err "need sha256sum or shasum to verify the download"
fi
[ "$got" = "$want" ] || err "checksum mismatch (got $got, want $want)"

tar -xzf "${tmp}/${asset}" -C "${tmp}"
[ -f "${tmp}/${BIN}" ] || err "binary ${BIN} not found in archive"

mkdir -p "$BINDIR"
if command -v install >/dev/null 2>&1; then
  install -m 0755 "${tmp}/${BIN}" "${BINDIR}/${BIN}"
else
  cp "${tmp}/${BIN}" "${BINDIR}/${BIN}" && chmod 0755 "${BINDIR}/${BIN}"
fi

echo "Installed ${BIN} -> ${BINDIR}/${BIN}"
case ":$PATH:" in
  *":$BINDIR:"*) ;;
  *) echo "Note: ${BINDIR} is not on your PATH — add: export PATH=\"${BINDIR}:\$PATH\"" ;;
esac
