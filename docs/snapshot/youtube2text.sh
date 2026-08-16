#!/bin/bash
set -e

# ========== 配置项（可自行修改） ==========
# 模型选择：8G内存M1推荐 0.6B；16G及以上推荐 1.7B
ASR_MODEL="Qwen/Qwen3-ASR-0.6B"
# 转写语言：自动识别填 auto，中文填 zh，英文填 en
ASR_LANGUAGE="auto"
# 转写结果输出目录
OUTPUT_DIR="./youtube_transcripts"
# 音频缓存目录（持久化保存，重复运行自动跳过下载）
CACHE_DIR="./youtube_asr_cache"
# 专用Python虚拟环境路径
VENV_PATH="./.youtube_asr_venv"
# 是否启用 HuggingFace 国内镜像（国内网络建议开启，无需代理也能下载模型）
USE_HF_MIRROR=true

# 是否启用 LLM 语义优化（分段 + 分类标签 + 内容总结）
ENABLE_LLM_PROCESS=true
# LLM API 配置（兼容 OpenAI 接口格式即可）
# DeepSeek 官方：https://api.deepseek.com/v1
# Claude 需使用 OpenAI 兼容中转网关，直接填对应代理地址
LLM_API_KEY="sk-Nzc1MDM="
LLM_BASE_URL="https://api.cn/api/llm/v1"
LLM_MODEL="DeepSeek-V4-Flash"
# 处理后文件后缀（原始转写文件会完整保留）
PROCESSED_SUFFIX="_optimized"
# ========================================

mkdir -p "$OUTPUT_DIR" "$CACHE_DIR"

# 启用国内镜像
if [ "$USE_HF_MIRROR" = true ]; then
  export HF_ENDPOINT="https://hf-mirror.com"
fi

# ------------ 工具函数：提取视频ID ------------
extract_video_id() {
  local url="$1"
  if [[ "$url" =~ watch\?v=([a-zA-Z0-9_-]+) ]]; then
    echo "${BASH_REMATCH[1]}"
  elif [[ "$url" =~ youtu\.be/([a-zA-Z0-9_-]+) ]]; then
    echo "${BASH_REMATCH[1]}"
  else
    echo ""
  fi
}

# ------------ 1. 系统环境检查 ------------
echo "=== 步骤 1/7：检查系统环境 ==="
if [[ "$(uname -m)" != "arm64" ]]; then
  echo "警告：本脚本专为 Apple Silicon (M系列) Mac 优化"
  echo "Intel Mac 可运行但无GPU加速，速度较慢"
fi

if [[ "$(uname -m)" == "arm64" ]]; then
  export PATH="/opt/homebrew/bin:$PATH"
fi

if ! python3 -c "import sys; sys.exit(0 if sys.version_info >= (3, 10) else 1)"; then
  echo "❌ Python 版本过低，需要 3.10 及以上"
  echo "请先执行：brew install python3"
  exit 1
fi
echo "✅ Python 环境符合要求"

# ------------ 2. 安装 Homebrew + ffmpeg ------------
echo -e "\n=== 步骤 2/7：检查系统依赖 ==="

if ! command -v brew &>/dev/null; then
  echo "未检测到 Homebrew，正在自动安装（需要输入开机密码授权）..."
  /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
  eval "$(/opt/homebrew/bin/brew shellenv)"
  echo "✅ Homebrew 安装完成"
else
  echo "✅ Homebrew 已存在"
fi

if ! command -v ffmpeg &>/dev/null; then
  echo "正在安装 ffmpeg..."
  brew install ffmpeg -q
  echo "✅ ffmpeg 安装完成"
else
  echo "✅ ffmpeg 已存在"
fi

# ------------ 3. 创建虚拟环境 + 安装Python依赖 ------------
echo -e "\n=== 步骤 3/7：配置Python隔离环境 ==="

if [ ! -d "$VENV_PATH" ]; then
  echo "正在创建专用Python虚拟环境..."
  python3 -m venv "$VENV_PATH"
  echo "✅ 虚拟环境创建完成"
else
  echo "✅ 虚拟环境已存在"
fi

source "$VENV_PATH/bin/activate"
pip install --upgrade pip -q
echo "正在安装依赖工具包..."
# 内置 httpx[socks]，兼容 SOCKS 代理环境
pip install yt-dlp mlx-qwen3-asr "httpx[socks]" -q
echo "✅ 所有 Python 依赖安装完成"

# ------------ 4. 下载音频（存在则跳过） ------------
echo -e "\n=== 步骤 4/7：下载视频音频 ==="
if [ $# -eq 0 ]; then
  read -p "请粘贴 YouTube 视频链接: " VIDEO_URL
else
  VIDEO_URL="$1"
fi

VIDEO_ID=$(extract_video_id "$VIDEO_URL")
if [ -z "$VIDEO_ID" ]; then
  echo "❌ 无法解析视频链接，请检查格式是否正确"
  exit 1
fi

CACHE_AUDIO="${CACHE_DIR}/${VIDEO_ID}.mp3"
OUTPUT_TXT="${OUTPUT_DIR}/${VIDEO_ID}.txt"
PROCESSED_MD="${OUTPUT_DIR}/${VIDEO_ID}${PROCESSED_SUFFIX}.md"

echo "视频ID: $VIDEO_ID"

if [ -f "$CACHE_AUDIO" ]; then
  echo "✅ 检测到本地缓存音频，跳过下载"
else
  if [ "$ASR_LANGUAGE" = "auto" ]; then
    echo "正在读取视频语言元数据..."
    VIDEO_LANG=$(yt-dlp --print "%(language)s" "$VIDEO_URL" 2>/dev/null || echo "")

    case "$VIDEO_LANG" in
    zh*) ASR_LANGUAGE="zh" ;;
    en*) ASR_LANGUAGE="en" ;;
    ja*) ASR_LANGUAGE="ja" ;;
    ko*) ASR_LANGUAGE="ko" ;;
    fr*) ASR_LANGUAGE="fr" ;;
    de*) ASR_LANGUAGE="de" ;;
    ru*) ASR_LANGUAGE="ru" ;;
    es*) ASR_LANGUAGE="es" ;;
    # 识别不到/返回NA时，默认用中文
    "" | NA | *) ASR_LANGUAGE="zh" ;;
    esac

    echo "✅ 原标注语言：${VIDEO_LANG:-未知}，本次转写使用语言：$ASR_LANGUAGE"
  fi

  echo "正在下载纯音频..."
  yt-dlp -x --audio-format mp3 -o "$CACHE_AUDIO" "$VIDEO_URL" --quiet
  echo "✅ 音频下载完成，已缓存到本地"
fi

# ------------ 5. AI 语音转写 ------------
echo -e "\n=== 步骤 5/7：Qwen3-ASR 语音转写 ==="
echo "模型：$ASR_MODEL | 语言：$ASR_LANGUAGE"
if [ "$USE_HF_MIRROR" = true ]; then
  echo "已启用 HuggingFace 国内镜像加速"
fi

# 新增：本地已存在转写结果且非空，直接跳过转写
if [ -f "$OUTPUT_TXT" ] && [ -s "$OUTPUT_TXT" ]; then
  echo "✅ 检测到本地已存在完整转写结果，跳过语音转写步骤"
else
  python -m mlx_qwen3_asr \
    "$CACHE_AUDIO" \
    --model "$ASR_MODEL" \
    --language "$ASR_LANGUAGE" \
    --output-dir "$CACHE_DIR" \
    --output-format txt \
    --quiet

  # 移动结果文件到输出目录
  mv "${CACHE_DIR}/${VIDEO_ID}.txt" "$OUTPUT_TXT" 2>/dev/null ||
    mv "${CACHE_DIR}/${VIDEO_ID}.mp3.txt" "$OUTPUT_TXT" 2>/dev/null || true
  echo "✅ 语音转写完成"
fi

echo -e "\n=== 步骤 6/7：LLM 语义优化处理（Markdown格式） ==="
if [ -f "$PROCESSED_MD" ] && [ -s "$PROCESSED_MD" ]; then
  echo "✅ 检测到本地已存在LLM优化结果，跳过LLM优化处理"
elif [ "$ENABLE_LLM_PROCESS" = true ]; then
  # 导出环境变量给 Python 子进程
  export LLM_API_KEY="$LLM_API_KEY"
  export LLM_BASE_URL="$LLM_BASE_URL"
  export LLM_MODEL="$LLM_MODEL"
  export INPUT_TXT="$OUTPUT_TXT"
  export PROCESSED_MD="$PROCESSED_MD"

  python <<'PYTHON_EOF'
import os
import httpx
import sys

# 读取环境变量
api_key = os.getenv("LLM_API_KEY", "").strip()
base_url = os.getenv("LLM_BASE_URL", "").strip()
model = os.getenv("LLM_MODEL", "").strip()
input_path = os.getenv("INPUT_TXT", "").strip()
output_path = os.getenv("PROCESSED_MD", "").strip()

# 配置校验
if not all([api_key, base_url, model, input_path]):
    print("⚠️  LLM 配置不完整，跳过后处理")
    sys.exit(0)

# 读取原始转写文本
try:
    with open(input_path, "r", encoding="utf-8") as f:
        raw_text = f.read().strip()
except Exception as e:
    print(f"❌ 读取转写文件失败: {e}")
    sys.exit(0)

if not raw_text:
    print("⚠️  转写文本为空，跳过后处理")
    sys.exit(0)

# Markdown 格式输出 Prompt
prompt = f"""请对下面的语音转写文本进行优化处理，严格遵循以下所有要求：
### 一、内容处理红线（必须严格遵守）
1.  **核心内容零修改**：原文的所有核心观点、关键数据、具体案例、结论判断必须完整保留，不得增删、改写、润色核心信息，不得加入你自己的观点或补充任何外部信息。
2.  **口语精简不丢信息**：可删除纯口语化的冗余铺垫、无意义的过渡语气词，但承载有效信息的口语表述仅需转为书面语，不得删除任何信息点。

### 二、输出格式要求（标准 Markdown）
1.  **开头分类标签**：全文第一行单独放置，格式为：**分类标签：一级分类/二级分类**
    参考一级分类方向（包括但不限于）：科技工具、财经理财、日常生活、成长感悟、知识科普、职场发展、娱乐评论、教育学习、时事资讯；二级分类为对应领域的细分方向。
2.  **正文结构化梳理**：
    - 自动梳理原文逻辑，设置 1 个一级标题（文档核心主题）、多个二级标题划分大章节，内容层级丰富的可补充三级标题。
    - 正文按语义逻辑拆分段落，段落之间空行分隔，提升可读性。
    - 列举类、分点类内容可使用无序列表呈现，不改变原文表述。
3.  **结尾内容总结**：全文最后，以 `## 内容总结` 作为二级标题单独占行，另起段落撰写全文总结，精准概括原文核心观点、关键数据与核心结论，不得引入原文外的信息。
4.  最终只输出纯 Markdown 文本，不要包裹 ```markdown 代码块，不要添加任何额外的解释、说明、前缀后缀。

以下是待处理的转写文本：
---
{raw_text}
---

请直接输出处理后的完整 Markdown 内容，不要添加任何额外解释、说明或前缀后缀。"""

# 调用 OpenAI 兼容接口
payload = {
    "model": model,
    "messages": [
        {"role": "system", "content": "你是专业且严谨的语音转写文本整理助手，核心准则：内容绝对保真，仅做格式优化与识别纠错，绝不篡改、增删原文任何核心信息。"},
        {"role": "user", "content": prompt}
    ],
    "temperature": 0.3,
}

try:
    with httpx.Client(timeout=300) as client:
        resp = client.post(
            f"{base_url.rstrip('/')}/chat/completions",
            headers={"Authorization": f"Bearer {api_key}"},
            json=payload
        )
        resp.raise_for_status()
        result = resp.json()["choices"][0]["message"]["content"].strip()
except Exception as e:
    print(f"❌ LLM 调用失败: {e}")
    sys.exit(0)

# 写入 Markdown 结果
try:
    with open(output_path, "w", encoding="utf-8") as f:
        f.write(result)
    print(f"✅ 优化完成，Markdown 文件已保存")
except Exception as e:
    print(f"❌ 写入处理结果失败: {e}")
PYTHON_EOF

fi

deactivate

# ------------ 完成 ------------
echo -e "\n🎉 全部任务执行完成！"
echo "- 音频缓存目录：$CACHE_DIR"
echo "- 原始转写文件：$OUTPUT_TXT"

if [ "$ENABLE_LLM_PROCESS" = true ] && [ -f "$PROCESSED_MD" ]; then
  echo "- LLM优化后文件：$PROCESSED_MD"
fi

echo "- 下次运行相同视频将自动跳过下载，直接复用缓存"
