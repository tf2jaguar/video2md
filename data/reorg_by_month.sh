#!/usr/bin/env bash
#
# reorg_by_month.sh — 按文件创建时间重命名 + 按月归档
#   - 前缀：MMDD_（如 0802_）
#   - 文件夹：YYYYMM（如 202608）
#
# 用法：
#   cd <目标目录>
#   bash /tmp/reorg_by_month.sh [目录]
#
# 环境变量：
#   DRY_RUN=1  → 只预览不实际移动

set -euo pipefail
TARGET_DIR="${1:-$(pwd)}"
cd "$TARGET_DIR"

# ---------- 获取创建时间 ----------
get_ctime() {
  local f="$1" raw

  if [[ "$(uname)" == "Darwin" ]]; then
    # macOS：%SB = 创建时间；%Sm = 修改时间（兜底）
    raw=$(stat -f '%SB' -t '%Y%m%d%H%M%S' "$f" 2>/dev/null) ||
      raw=$(stat -f '%Sm' -t '%Y%m%d%H%M%S' "$f")
  else
    # GNU：%w = 创建时间；%y = 修改时间（兜底）
    raw=$(stat -c '%w' "$f" 2>/dev/null) ||
      raw=$(stat -c '%y' "$f")
  fi

  # 期望得到纯 14 位数字
  if [[ "$raw" =~ ^[0-9]{14}$ ]]; then
    echo "$raw"
    return 0
  fi

  echo "无法解析创建时间：$f （$raw）" >&2
  return 1
}

# ---------- 主循环 ----------
shopt -s nullglob
for file in *; do
  [[ -f "$file" ]] || continue

  stamp=$(get_ctime "$file") || continue

  yyyymm="${stamp:0:6}" # 202608
  mmdd="${stamp:4:4}"   # 0802

  # 新文件名：MMDD_原名（原名含扩展名）
  if [[ "$file" =~ ^[0-9]{4}_ ]]; then
    new_name="$file"
  else
    new_name="${mmdd}_${file}"
  fi

  # 创建归档目录（YYYYMM）
  mkdir -p "$yyyymm"

  # 当目标已有同名文件，加时间戳后缀避免覆盖
  if [[ "$new_name" != "$file" && -e "${yyyymm}/${new_name}" ]]; then
    base="${new_name%.*}"
    ext="${new_name##*.}"
    new_name="${base}_$(date +%Y%m%d%H%M%S).${ext}"
  fi

  if [[ "${DRY_RUN:-0}" == "1" ]]; then
    echo "[预览] $file -> ${yyyymm}/${new_name}"
  else
    mv "$file" "${yyyymm}/${new_name}"
  fi
done

echo "✅ 完成。目录：$TARGET_DIR (DRY_RUN=为DRY_RUN)"
