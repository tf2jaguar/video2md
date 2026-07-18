#!/usr/bin/env bash
set -euo pipefail

VENV_PATH="${VENV_PATH:-./.video2md_venv}"

python3 -m venv "$VENV_PATH"
"$VENV_PATH/bin/python" -m pip install --upgrade pip -q
"$VENV_PATH/bin/python" -m pip install --pre "yt-dlp[default,curl-cffi]" mlx-qwen3-asr "httpx[socks]" -q

if ! command -v ffmpeg >/dev/null 2>&1; then
  echo "ffmpeg is required. Install it with: brew install ffmpeg" >&2
  exit 1
fi

echo "Environment ready: $VENV_PATH"
