# video2md

基于 Eino Graph 的多平台视频转写工作流。使用 yt-dlp 统一完成远程视频链接解析、元数据获取和媒体下载，再通过 Qwen3-ASR 生成原始转写，并可选调用 OpenAI 兼容接口进行 Markdown 优化。

---

## 快速开始（Skill 方式）

Skill 是自包含的安装包，适合直接给 Claude、Codex 等 AI 工具使用。

### 1. 安装环境

```bash
cd skills/video2md && bash scripts/setup_env.sh
```

安装脚本会：

1. 检查 Python 3.10+ 和 ffmpeg
2. 询问是否使用国内镜像源加速下载（清华源 pip + HuggingFace 镜像）
3. 创建 Python 虚拟环境，安装 yt-dlp、mlx-qwen3-asr
4. 下载预编译 video2md 二进制（失败则本地编译）
5. 引导填写 LLM 中转地址和 API Key，持久化到 `.env` 文件

**幂等安全**：脚本可反复执行，已完成的步骤自动跳过。

### 2. 转换视频

```bash
bash scripts/run-video2md.sh "<视频 URL 或分享文案或本地文件>"
```

示例：

```bash
# YouTube
bash scripts/run-video2md.sh "https://www.youtube.com/watch?v=VIDEO_ID"

# 抖音（含分享文案）
bash scripts/run-video2md.sh "3.14 复制打开抖音 https://v.douyin.com/SHORT_LINK"

# 本地文件
bash scripts/run-video2md.sh "/path/to/audio.mp3"

# 禁用 LLM 优化（仅输出原始转写）
bash scripts/run-video2md.sh "https://youtu.be/VIDEO_ID" -enable-llm=false
```

### 3. 输出产物

```
data/transcripts/
├── dy_<resourceID>.txt               # 原始转写
├── dy_<resourceID>_<标题>.md         # LLM 优化 Markdown
└── ytb_<resourceID>_<标题>.md        # YouTube 示例
```

AI 工具读取 `SKILL.md` 后自动执行上述流程，无需手动操作。

---

## 项目方式（开发/调试）

### 环境要求

- Go 1.24+
- Python 3.10+
- ffmpeg + ffprobe
- Apple Silicon macOS（Qwen3-ASR MLX 支持最佳）

### 安装

```bash
# 从项目根目录运行
bash scripts/setup_env.sh
```

### 编译

```bash
go build -trimpath -o dist/video2md ./cmd/cli
```

### 运行

```bash
# 直接运行
go run ./cmd/cli "https://www.youtube.com/watch?v=VIDEO_ID"

# 或使用编译后的二进制
./dist/video2md -url "https://youtu.be/VIDEO_ID"
```

### 常用参数

```text
-url string         视频 URL、分享文本或本地文件
-config string      配置文件，默认 configs/config.yaml
-language string    ASR 语言，例如 auto、zh、en
-enable-llm         是否启用 LLM Markdown 优化（默认 true）
-cache-dir string   音频、视频和元数据缓存目录
-output-dir string  转写和 Markdown 输出目录
```

### 测试

```bash
go test ./...
go vet ./...
```

---

## 配置

### 优先级链

```
环境变量（最高）→ .env 文件 → config.yaml → 代码默认值（最低）
```

### .env 文件（推荐）

项目根目录的 `.env` 文件自动加载，适用于敏感配置：

```bash
# LLM 配置
LLM_BASE_URL=https://xxxxx/v1
LLM_API_KEY=sk-xxx
LLM_MODEL=deepseek-v4-flash

# 镜像源
USE_TSINGHUA=true
USE_HF_MIRROR=true

# Cookie 策略
DOUYIN_COOKIE_MODE=browser
DOUYIN_COOKIES_FROM_BROWSER=chrome

# 代理
YTDLP_PROXY=http://127.0.0.1:7890
```

### 完整配置结构

```yaml
asr:
  model: Qwen/Qwen3-ASR-0.6B
  language: auto
  retry_times: 1             # ASR 转写重试次数

paths:
  output_dir: ./data/transcripts
  cache_dir: ./data/audio_cache
  venv_path: ./.video2md_venv

env:
  use_hf_mirror: true
  hf_endpoint: https://hf-mirror.com
  auto_install: true
  auto_install_python_packages: true
  skip_checks: false          # 设为 true 跳过运行时环境检查

llm:
  enabled: true
  api_key: ""
  base_url: ""
  model: ""
  processed_suffix: _optimized
  timeout_seconds: 300
  retry_times: 0              # LLM 不重试（非关键路径）

download:
  retry_times: 1              # 下载重试次数
  yt_dlp:
    impersonate: chrome
    proxy: ""
    socket_timeout_seconds: 30
    concurrent_fragments: 4
    no_playlist: true
    cookies:
      douyin:
        mode: none            # none | file | browser
        file: ""
        browser: chrome
        profile: ""
        browser_fallback: false
      tiktok:
        mode: none
        file: ""
        browser: chrome
        profile: ""
        browser_fallback: false
      default:
        mode: none
        file: ""
        browser: ""
        profile: ""
        browser_fallback: false
```

---

## 工作流程

```text
输入 URL / 分享文本 / 本地文件
             │
             ▼
       输入解析与平台识别
             │
             ▼
       环境初始化（只检查，不安装）
             │
             ▼
      ┌──── 音频获取子图 ────┐
      │  Resolve → 缓存检查   │
      │    ├─ 命中 → 读缓存   │
      │    └─ 未命中 → 下载   │
      │       ├─ 纯音频优先   │
      │       └─ 失败→视频降级 │
      └──────────┬───────────┘
                 ▼
            Qwen3-ASR 转写
                 ▼
          ┌─ LLM 启用? ─┐
          │ 是        否 │
          ▼             ▼
     LLM Markdown    原始转写
          │             │
          └──────┬──────┘
                 ▼
              输出
```

### 关键行为

- **重试策略**：各阶段独立配置（`asr.retry_times` / `llm.retry_times` / `download.retry_times`）
- **降级**：LLM 失败保留原始转写；音频获取失败降级下载完整视频
- **缓存**：基于 `platform + resourceID` 的缓存键，短链接与完整链接共享

---

## 平台说明

### 支持的输入

- YouTube、Douyin、TikTok、Bilibili 及其他 yt-dlp 支持的公开链接
- 短链接（`v.douyin.com`、`vm.tiktok.com`、`youtu.be` 等）
- 含分享文案的文本（自动提取第一个 HTTP/HTTPS URL）
- 本地 MP3、WAV、MP4 等音视频文件

### Douyin Cookie

Douyin 经常要求浏览器 Cookie。推荐使用 browser 模式：

```bash
export DOUYIN_COOKIE_MODE=browser
export DOUYIN_COOKIES_FROM_BROWSER=chrome
./dist/video2md "https://v.douyin.com/SHORT_LINK"
```

容器环境使用文件模式：

```bash
export DOUYIN_COOKIE_MODE=file
export DOUYIN_COOKIE_FILE=/path/to/cookies.txt
```

---

## 输出与缓存

### 目录结构

```
data/
├── audio_cache/             # 音频、视频、元数据缓存
│   ├── dy_<id>.mp3
│   ├── dy_<id>.mp4          # Douyin 额外保留视频
│   ├── dy_<id>.metadata.json
│   └── asr_workspaces/      # ASR 临时工作目录
└── transcripts/             # 转写与 Markdown 产物
    ├── dy_<id>.txt
    └── dy_<id>_<标题>.md
```

### 文件名前缀

| 平台 | 前缀 |
|---|---|
| YouTube | `ytb_` |
| 抖音 | `dy_` |
| 其他 | 原平台名 |

---

## 项目结构

```
video2md/
├── cmd/cli/main.go              # CLI 入口
├── internal/
│   ├── app/workflow.go          # 工作流装配
│   ├── graph/                   # 主图、子图、Context、类型
│   ├── nodes/                   # 业务节点
│   ├── adapters/
│   │   ├── downloader/          # Local + YTDLP 统一适配器
│   │   ├── asr/                 # Qwen3-ASR 适配器
│   │   └── llm/                 # OpenAI 兼容适配器（Eino ChatModel）
│   └── service/                 # 缓存、命令、文件、ffmpeg
├── pkg/
│   ├── config/                  # 配置加载与校验
│   ├── logger/                  # 结构化日志 + Eino callback
│   └── retry/                   # 退避重试
├── skills/video2md/             # Skill 自包含安装包
│   ├── SKILL.md                 # AI 读取的用法说明
│   ├── scripts/
│   │   ├── run-video2md.sh      # 入口脚本
│   │   └── setup_env.sh         # 环境安装脚本
│   └── assets/config.yaml       # 默认配置
├── scripts/setup_env.sh         # 项目级安装脚本
├── .env                         # 环境变量（自动加载，不提交 Git）
└── configs/config.yaml          # 项目配置（示例见 config.yaml.example）
```

---

## 设计边界

当前实现是面向本地单任务执行的 Go CLI，不是 HTTP 服务、任务队列或持久化工作流引擎：

- 每次调用在内存中创建 TraceID 和工作流上下文；进程退出后不保留节点状态
- 音频、转写和 Markdown 缓存在本地文件系统中，用于重跑时跳过已完成文件
- 项目默认针对 Apple Silicon 本机使用 Qwen3-ASR MLX；部署到 Linux 或多机环境需要替换/新增 ASR 适配器
- 不处理 DRM、付费、私有或无访问权限的内容

## 安全

- `--cookies`、`--cookies-from-browser`、代理和认证参数在日志中脱敏
- yt-dlp Resolve JSON 不写入日志尾部
- API Key 通过 `.env` 或环境变量注入，不提交到 Git
- `configs/config.yaml`、`.env`、`.video2md_venv` 和 `data` 默认不应提交到版本控制

## 详细文档

- [架构设计](docs/基于Eino的多平台视频转写工作流%20架构设计.md) — 工作流拓扑、适配器设计、缓存策略
- [优化方案](docs/video2md-优化方案.md) — 代码审查结论与后续优化路线图