#!/usr/bin/env bash
set -euo pipefail

script_dir=$(CDPATH= cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
project_root=$(CDPATH= cd -- "$script_dir/.." && pwd)
skill_dir="$project_root/skills/video2md"
dist_dir="$project_root/dist"
project_binary="$dist_dir/video2md"
skill_binary="$skill_dir/dist/video2md"

if [[ ! -f "$skill_dir/SKILL.md" ]]; then
  echo "error: video2md Skill not found at $skill_dir" >&2
  exit 1
fi

mkdir -p "$dist_dir" "$skill_dir/dist"
(
  cd "$project_root"
  GOCACHE="${GOCACHE:-$project_root/.gocache}" \
    go build -trimpath -o "$project_binary" ./cmd/cli
)
chmod 0755 "$project_binary"
cp "$project_binary" "$skill_binary"
chmod 0755 "$skill_binary"

echo "Built video2md executables:"
file "$project_binary" "$skill_binary"
shasum -a 256 "$project_binary" "$skill_binary"
