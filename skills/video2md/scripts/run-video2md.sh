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
  echo "error: video2md 可执行文件未找到: $binary_path" >&2
  echo "请先运行安装脚本: cd $(CDPATH= cd -- "$skill_root/../.." && pwd) && bash scripts/setup_env.sh" >&2
  exit 1
fi

if [[ ! -f "$default_config" ]]; then
  echo "error: 配置文件未找到: $default_config" >&2
  exit 1
fi

# Load .env file if present (for LLM_API_KEY, LLM_BASE_URL, etc.)
env_file=$(CDPATH= cd -- "$skill_root/.." && pwd)/.env
if [[ -f "$env_file" ]]; then
  set -a
  source "$env_file"
  set +a
fi

exec "$binary_path" -config "$default_config" -url "$source_input" "$@"