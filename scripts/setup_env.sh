#!/usr/bin/env bash
set -euo pipefail

# ============================================================
# video2md 环境安装脚本
# 支持幂等运行：已完成的步骤自动跳过，可反复执行
# 支持从项目根目录 scripts/setup_env.sh 或
# skills/video2md/scripts/setup_env.sh 两种路径运行
# ============================================================

# ---------- 颜色输出 ----------
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
BOLD='\033[1m'
NC='\033[0m'

info()  { echo -e "${GREEN}[INFO]${NC} $1"; }
warn()  { echo -e "${YELLOW}[WARN]${NC} $1"; }
error() { echo -e "${RED}[ERROR]${NC} $1"; }
input() { echo -e "${CYAN}[?]${NC} $1"; }
skip()  { echo -e "  ${CYAN}⏭${NC} $1"; }
ok()    { echo -e "  ${GREEN}✓${NC} $1"; }
doing() { echo -e "  ${YELLOW}→${NC} $1"; }

# ---------- 参数解析 ----------
NON_INTERACTIVE=false
for arg in "$@"; do
  case "$arg" in
    --non-interactive|-y) NON_INTERACTIVE=true ;;
  esac
done
# 非 TTY 环境（管道、CI）自动进入非交互模式
if [ ! -t 0 ]; then
  NON_INTERACTIVE=true
fi

# ---------- 路径检测 ----------
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
SCRIPT_NAME=$(basename "${BASH_SOURCE[0]}")

# 判断是从项目 scripts/ 还是从 skill 目录运行
case "$SCRIPT_DIR" in
    *skills/video2md/scripts)
        SKILL_DIR=$(CDPATH= cd -- "$SCRIPT_DIR/.." && pwd)
        PROJECT_ROOT=$(CDPATH= cd -- "$SKILL_DIR/../.." && pwd)
        ;;
    *)
        PROJECT_ROOT=$(CDPATH= cd -- "$SCRIPT_DIR/.." && pwd)
        SKILL_DIR="$PROJECT_ROOT/skills/video2md"
        ;;
esac

SKILL_BINARY="$SKILL_DIR/dist/video2md"
SKILL_CONFIG="$SKILL_DIR/assets/config.yaml"
ENV_FILE="$PROJECT_ROOT/.env"
VENV_PATH="${VENV_PATH:-$PROJECT_ROOT/.video2md_venv}"
PYTHON="${PYTHON:-python3}"
HAS_CHANGES=false

# ---------- 状态摘要 ----------
echo ""
echo -e "${BOLD}═══════════════════════════════════════════════${NC}"
echo -e "${BOLD}  video2md 环境检查${NC}"
echo -e "${BOLD}═══════════════════════════════════════════════${NC}"
echo ""

# ---------- 1. 系统依赖 ----------
echo -e "${BOLD}1. 系统依赖${NC}"

# Python
if command -v "$PYTHON" >/dev/null 2>&1; then
    PY_VER=$("$PYTHON" -c 'import sys; print(f"{sys.version_info.major}.{sys.version_info.minor}")' 2>/dev/null || echo "0.0")
    if "$PYTHON" -c "import sys; sys.exit(0 if sys.version_info >= (3,10) else 1)" 2>/dev/null; then
        ok "Python $PY_VER"
    else
        warn "Python $PY_VER 版本过低，需要 3.10+"
        HAS_CHANGES=true
    fi
else
    error "未找到 $PYTHON，请安装 Python 3.10+"
    exit 1
fi

# ffmpeg
if command -v ffmpeg >/dev/null 2>&1; then
    ok "ffmpeg"
else
    warn "ffmpeg 未找到"
    if $NON_INTERACTIVE; then
        warn "非交互模式，跳过 ffmpeg 安装，请手动安装: brew install ffmpeg"
    elif command -v brew >/dev/null 2>&1; then
        input "是否通过 Homebrew 安装 ffmpeg？[Y/n]"
        read -r answer
        if [[ "${answer:-Y}" =~ ^[Yy]$ ]]; then
            doing "安装 ffmpeg..."
            brew install ffmpeg -q
            ok "ffmpeg 安装完成"
            HAS_CHANGES=true
        else
            warn "跳过，请手动安装: brew install ffmpeg"
        fi
    else
        warn "跳过，请安装 ffmpeg: brew install ffmpeg"
    fi
fi

# ---------- 2. 镜像源配置 ----------
echo ""
echo -e "${BOLD}2. 镜像源配置${NC}"

USE_TSINGHUA="${USE_TSINGHUA:-}"
PIP_INDEX=""
HF_ENDPOINT="${HF_ENDPOINT:-}"

# 从 .env 读取已有配置
if [[ -f "$ENV_FILE" ]]; then
    while IFS='=' read -r key value; do
        key=$(echo "$key" | tr -d ' ')
        case "$key" in
            USE_TSINGHUA) USE_TSINGHUA="${USE_TSINGHUA:-$value}" ;;
        esac
    done < <(grep -v '^#' "$ENV_FILE" 2>/dev/null || true)
fi

if [[ "$USE_TSINGHUA" == "true" ]]; then
    ok "已启用清华镜像源"
    PIP_INDEX="-i https://pypi.tuna.tsinghua.edu.cn/simple"
    HF_ENDPOINT="${HF_ENDPOINT:-https://hf-mirror.com}"
elif [[ "$USE_TSINGHUA" == "false" ]]; then
    warn "镜像源已禁用"
else
    # 未设置，需要交互
    if $NON_INTERACTIVE; then
        USE_TSINGHUA="true"
        PIP_INDEX="-i https://pypi.tuna.tsinghua.edu.cn/simple"
        HF_ENDPOINT="${HF_ENDPOINT:-https://hf-mirror.com}"
        ok "非交互模式，默认启用清华镜像源"
    else
        warn "未配置镜像源"
        echo ""
        input "是否使用国内镜像源加速下载？（pip 包 + HuggingFace 模型）[Y/n]"
        read -r answer
        if [[ "${answer:-Y}" =~ ^[Yy]$ ]]; then
            USE_TSINGHUA="true"
            PIP_INDEX="-i https://pypi.tuna.tsinghua.edu.cn/simple"
            HF_ENDPOINT="https://hf-mirror.com"
            if [[ ! -f "$ENV_FILE" ]]; then
                echo "# video2md 环境配置" > "$ENV_FILE"
                chmod 600 "$ENV_FILE"
            fi
            echo "USE_TSINGHUA=true" >> "$ENV_FILE"
            ok "已启用清华镜像源"
        else
            USE_TSINGHUA="false"
            if [[ ! -f "$ENV_FILE" ]]; then
                echo "# video2md 环境配置" > "$ENV_FILE"
                chmod 600 "$ENV_FILE"
            fi
            echo "USE_TSINGHUA=false" >> "$ENV_FILE"
            echo "USE_HF_MIRROR=false" >> "$ENV_FILE"
            warn "跳过镜像源配置"
        fi
    fi
fi

export HF_ENDPOINT="${HF_ENDPOINT:-}"

# ---------- 3. Python 虚拟环境 ----------
echo ""
echo -e "${BOLD}3. Python 虚拟环境${NC}"

if [[ -f "$VENV_PATH/bin/python" ]]; then
    ok "虚拟环境已存在: $VENV_PATH"
else
    doing "创建虚拟环境: $VENV_PATH"
    "$PYTHON" -m venv "$VENV_PATH"
    ok "虚拟环境创建完成"
    HAS_CHANGES=true
fi

# 检查关键 Python 包是否已安装
PYTHON_PKG_INSTALLED=false
if "$VENV_PATH/bin/python" -c "import yt_dlp" 2>/dev/null; then
    ok "yt-dlp 已安装"
    PYTHON_PKG_INSTALLED=true
fi

if ! $PYTHON_PKG_INSTALLED; then
    doing "升级 pip..."
    "$VENV_PATH/bin/python" -m pip install --upgrade pip -q ${PIP_INDEX}
    doing "安装 Python 依赖（yt-dlp、mlx-qwen3-asr...）..."
    if "$VENV_PATH/bin/python" -m pip install --pre "yt-dlp[default,curl-cffi]" mlx-qwen3-asr "httpx[socks]" -q ${PIP_INDEX}; then
        ok "Python 依赖安装完成"
        HAS_CHANGES=true
    else
        warn "部分依赖安装失败，某些功能可能不可用"
    fi
fi

# ---------- 4. 二进制 ----------
echo ""
echo -e "${BOLD}4. video2md 二进制${NC}"

mkdir -p "$SKILL_DIR/dist"

if [[ -x "$SKILL_BINARY" ]]; then
    BIN_SIZE=$(stat -f%z "$SKILL_BINARY" 2>/dev/null | awk '{printf "%.1f MB", $1/1048576}' 2>/dev/null || echo "")
    ok "二进制已就绪${BIN_SIZE:+ ($BIN_SIZE)}"
else
    download_binary() {
        local os arch url
        os=$(uname -s | tr '[:upper:]' '[:lower:]')
        arch=$(uname -m)
        case "$arch" in
            x86_64)  arch="amd64" ;;
            aarch64|arm64) arch="arm64" ;;
        esac
        local version="${VIDEO2MD_VERSION:-v0.1.0}"
        local repo="${VIDEO2MD_REPO:-https://github.com/tf2jaguar/video2md/releases}"
        if [[ -n "$repo" ]]; then
            url="${repo}/download/${version}/video2md_${os}_${arch}"
            doing "从远程下载: $url"
            if curl -fsSL "$url" -o "$SKILL_BINARY" 2>/dev/null; then
                chmod 0755 "$SKILL_BINARY"
                return 0
            fi
            warn "远程下载失败"
        fi
        return 1
    }

    if ! download_binary; then
        if command -v go >/dev/null 2>&1; then
            doing "本地编译 video2md..."
            GOCACHE="${GOCACHE:-$PROJECT_ROOT/.gocache}" \
                go build -trimpath -o "$SKILL_BINARY" "$PROJECT_ROOT/cmd/cli"
            chmod 0755 "$SKILL_BINARY"
        else
            error "无法获取 video2md 二进制"
            error "远程下载失败，请检查网络连接或安装 Go 后重试"
            exit 1
        fi
    fi
    ok "二进制就绪"
    HAS_CHANGES=true
fi

# 同步到项目 dist/
mkdir -p "$PROJECT_ROOT/dist"
cp "$SKILL_BINARY" "$PROJECT_ROOT/dist/video2md" 2>/dev/null || true

# ---------- 5. LLM 配置 ----------
echo ""
echo -e "${BOLD}5. LLM 配置${NC}"

LLM_BASE_URL="${LLM_BASE_URL:-}"
LLM_API_KEY="${LLM_API_KEY:-}"

# 从 .env 读取已有配置
if [[ -f "$ENV_FILE" ]]; then
    while IFS='=' read -r key value; do
        key=$(echo "$key" | tr -d ' ')
        case "$key" in
            LLM_BASE_URL) LLM_BASE_URL="${LLM_BASE_URL:-$value}" ;;
            LLM_API_KEY)  LLM_API_KEY="${LLM_API_KEY:-$value}" ;;
        esac
    done < <(grep -v '^#' "$ENV_FILE" 2>/dev/null || true)
fi

# persist_llm_config writes LLM credentials to .env or shell rc, and syncs to skill config.
persist_llm_config() {
    local persist_choice="${1:-1}"
    case "$persist_choice" in
        2)
            RC_FILE="$HOME/.zshrc"
            { echo ""; echo "# video2md LLM 配置"; echo "export LLM_BASE_URL=\"$LLM_BASE_URL\""; echo "export LLM_API_KEY=\"$LLM_API_KEY\""; } >> "$RC_FILE"
            info "已写入 $RC_FILE，当前会话请执行: source $RC_FILE"
            ;;
        3)
            info "仅当前会话有效。手动设置: export LLM_BASE_URL=\"$LLM_BASE_URL\""
            ;;
        *)
            if [[ ! -f "$ENV_FILE" ]]; then
                echo "# video2md 环境配置" > "$ENV_FILE"
                chmod 600 "$ENV_FILE"
            fi
            echo "LLM_BASE_URL=$LLM_BASE_URL" >> "$ENV_FILE"
            echo "LLM_API_KEY=$LLM_API_KEY" >> "$ENV_FILE"
            info "已写入 $ENV_FILE"
            ;;
    esac

    export LLM_BASE_URL="$LLM_BASE_URL"
    export LLM_API_KEY="$LLM_API_KEY"

    if [[ -f "$SKILL_CONFIG" ]]; then
        sed -i '' "s|api_key: \".*\"|api_key: \"$LLM_API_KEY\"|" "$SKILL_CONFIG"
        sed -i '' "s|base_url: \".*\"|base_url: \"$LLM_BASE_URL\"|" "$SKILL_CONFIG"
        sed -i '' "s|enabled: false|enabled: true|" "$SKILL_CONFIG"
    fi
    HAS_CHANGES=true
    info "LLM 配置完成"
}

if [[ -n "$LLM_BASE_URL" && -n "$LLM_API_KEY" ]]; then
    ok "LLM 已配置（${LLM_BASE_URL}）"
    persist_llm_config
else
    if $NON_INTERACTIVE; then
        LLM_BASE_URL=""
        LLM_API_KEY=""
        persist_llm_config
    else
        warn "LLM 未配置"
        echo ""
        input "LLM 用于优化转写文本为结构化 Markdown，需要 OpenAI 兼容接口。"
        input "如暂不配置，可以留空，稍后通过 .env 文件补充。"
        echo ""
        input "中转 API 地址 (如 https://api.example.com/v1):"
        read -r input_base_url
        input "API Key (输入不可见):"
        read -r -s input_api_key
        echo ""

        LLM_BASE_URL="${input_base_url:-$LLM_BASE_URL}"
        LLM_API_KEY="${input_api_key:-$LLM_API_KEY}"

        if [[ -n "$LLM_BASE_URL" && -n "$LLM_API_KEY" ]]; then
            echo ""
            input "持久化方式："
            input "  1) 写入 .env 文件（推荐，项目级，不提交 Git）"
            input "  2) 写入 ~/.zshrc（全局生效）"
            input "  3) 仅当前会话有效"
            read -r persist_choice
            persist_choice="${persist_choice:-1}"
            persist_llm_config "$persist_choice"
        else
            warn "LLM 配置跳过，后续可通过 .env 文件补充"
        fi
    fi
fi

# ---------- 完成 ----------
echo ""
echo -e "${BOLD}═══════════════════════════════════════════════${NC}"
if $HAS_CHANGES; then
    echo -e "${GREEN}  video2md 环境安装完成！${NC}"
    echo ""
    if [[ ! -f "$ENV_FILE" ]]; then
        echo -e "${YELLOW}  ⚠  .env 文件未创建${NC}"
    else
        echo -e "  ${CYAN}配置文件: $ENV_FILE${NC}"
        echo -e "  ${CYAN}请编辑该文件，填写 LLM 中转地址和 API Key${NC}"
        echo -e "  ${CYAN}  LLM_BASE_URL=https://api.example.com/v1${NC}"
        echo -e "  ${CYAN}  LLM_API_KEY=sk-xxx${NC}"
    fi
else
    echo -e "${CYAN}  所有组件已就绪，无需额外操作${NC}"
fi
echo -e "${BOLD}═══════════════════════════════════════════════${NC}"
echo ""
echo "运行方式:"
echo "  $SKILL_DIR/scripts/run-video2md.sh \"<视频 URL 或本地文件>\""
echo ""
echo "选项:"
echo "  -enable-llm=false    禁用 LLM 优化（仅输出原始转写）"
echo "  -language zh         指定 ASR 语言"