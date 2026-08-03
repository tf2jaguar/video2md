#!/usr/bin/env bash
set -euo pipefail

usage() {
    cat >&2 <<'EOF'
Usage: scripts/build_release.sh <version>

Builds release binaries into dist/<version>/ for:
  darwin/amd64, darwin/arm64, linux/amd64, linux/arm64, windows/amd64

Example:
  scripts/build_release.sh v0.2.0
EOF
}

if [[ $# -ne 1 ]]; then
    usage
    exit 2
fi

VERSION="$1"
if [[ -z "$VERSION" || "$VERSION" == */* || "$VERSION" == .* ]]; then
    echo "error: version must be a simple release tag such as v0.2.0" >&2
    exit 2
fi

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
PROJECT_ROOT=$(CDPATH= cd -- "$SCRIPT_DIR/.." && pwd)
OUTPUT_DIR="$PROJECT_ROOT/dist/$VERSION"
GO_CACHE_DIR="${GOCACHE:-$PROJECT_ROOT/.gocache}"

mkdir -p "$OUTPUT_DIR"

build_target() {
    local goos="$1"
    local goarch="$2"
    local output_name="$3"

    echo "Building ${goos}/${goarch}: ${output_name}"
    GOOS="$goos" GOARCH="$goarch" CGO_ENABLED=0 GOCACHE="$GO_CACHE_DIR" \
        go build -trimpath -o "$OUTPUT_DIR/$output_name" "$PROJECT_ROOT/cmd/cli"
}

build_target darwin amd64 video2md_darwin_amd64
build_target darwin arm64 video2md_darwin_arm64
build_target linux amd64 video2md_linux_amd64
build_target linux arm64 video2md_linux_arm64
build_target windows amd64 video2md_windows_amd64.exe

echo "Release artifacts written to: $OUTPUT_DIR"
