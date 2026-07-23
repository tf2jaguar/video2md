#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat >&2 <<'EOF'
Usage: run-video2md.sh <URL, share text, or local media path> [video2md options]

Examples:
  run-video2md.sh 'https://youtu.be/VIDEO_ID'
  run-video2md.sh '3.14 复制打开抖音 https://v.douyin.com/SHORT_LINK' -language zh
  run-video2md.sh '/absolute/path/to/video.mp4' -enable-llm=false
EOF
}

if [[ $# -lt 1 ]]; then
  usage
  exit 2
fi

source_input=$1
shift

script_dir=$(CDPATH= cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
skill_root=$(CDPATH= cd -- "$script_dir/.." && pwd)
binary_path="$skill_root/dist/video2md"
default_config="$skill_root/assets/config.yaml"

if [[ ! -x "$binary_path" ]]; then
  echo "error: prebuilt video2md executable not found at $binary_path" >&2
  echo "Install a complete video2md Skill package built for this OS and CPU." >&2
  exit 1
fi

if [[ ! -f "$default_config" ]]; then
  echo "error: bundled configuration not found at $default_config" >&2
  exit 1
fi

exec "$binary_path" -config "$default_config" -url "$source_input" "$@"
