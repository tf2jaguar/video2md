# video2md

`video2md` 是一个本地单任务视频转写 CLI。它用 Eino Graph 编排输入解析、yt-dlp 媒体获取、ASR、可选的 LLM Markdown 整理和本地缓存。

支持公开视频链接、分享文案和本地音视频文件。不会尝试绕过 DRM、付费内容、私有内容、登录限制或验证码。

## 工作流

```text
输入 URL / 分享文案 / 本地音视频
             |
             v
输入解析 -> 环境与 ASR 后端检查
             |
             v
解析资源 -> 音频缓存检查 -> 下载纯音频
                              | 失败
                              v
                       下载视频并提取 MP3
             |
             v
       写入元数据与音频缓存
             |
             v
              ASR 转写
             |
             v
       LLM 启用？-- 是 --> Markdown 整理
             | 否                 |
             +--------------------+
                          |
                          v
                       输出路径
```

音频下载、ASR 和 LLM 的重试次数独立配置。LLM 整理失败不会影响原始 `.txt` 转写交付；音频下载失败时会降级为下载完整视频再提取音频。

## Skill 方式

Skill 是推荐入口。运行器会先进入 `skills/video2md`，因此运行状态不会写到调用命令所在的执行空间。

### 安装

```bash
cd skills/video2md
bash scripts/setup_env.sh --non-interactive
```

安装脚本会在 Skill 目录内创建或更新：

- `dist/video2md`：匹配当前平台的 CLI 二进制；存在源码更新时会重新编译。
- `.video2md_venv/`：yt-dlp、SOCKS 支持和按需选择的 Python ASR 依赖。
- `qwen3_asr_rs/`：Linux 自动后端使用的 `qwen3-asr-rs` CPU 发行物、Qwen3-ASR 0.6B 模型和 tokenizer。
- `.env`：LLM、代理、Cookie 与可选 ASR 覆盖项。
- `data/`：音频缓存、转写和 Markdown 产物。

Linux 使用 `qwen3-asr-rs` 时会下载约 1.2 GB 的 Qwen3-ASR 0.6B 权重；其 Linux CPU 发行物包含所需的 libtorch。系统需要 Python 3.10+、ffmpeg；首次下载 qwen3-asr-rs 还需要 `curl` 和 `unzip`。

### 运行

```bash
cd skills/video2md

# YouTube
bash scripts/run-video2md.sh "https://www.youtube.com/watch?v=VIDEO_ID"

# 抖音分享文案
bash scripts/run-video2md.sh "3.14 复制打开抖音 https://v.douyin.com/SHORT_LINK"

# 本地媒体；相对路径在切换到 Skill 目录前会被解析
bash scripts/run-video2md.sh "../recordings/demo.mp4"

# 只保留原始转写
bash scripts/run-video2md.sh "https://youtu.be/VIDEO_ID" -enable-llm=false
```

常用参数：

```text
-url string         视频 URL、分享文本或本地音视频文件
-config string      配置文件路径
-language string    ASR 语言，例如 auto、zh、en
-enable-llm         是否启用 LLM Markdown 整理
-cache-dir string   音频、视频和元数据缓存目录
-output-dir string  原始转写和 Markdown 输出目录
```

## ASR 后端

`asr.provider` 支持 `auto`、`mlx-qwen3-asr`、`qwen3-asr-rs` 和 `faster-whisper`。

自动模式按操作系统选择后端：macOS 使用 MLX，Linux 使用
`qwen3-asr-rs` 和 Qwen3-ASR 0.6B 本地模型，其他系统使用
faster-whisper。`faster_whisper_model` 仅配置 faster-whisper 的模型，不参与
自动选择。

显式设置 `ASR_PROVIDER` 或 `asr.provider` 会直接指定后端。环境初始化会在媒体下载前检查选中后端；缺少二进制、模型、启动脚本或 Python 模块时会立即提示重新运行安装脚本。

可通过 `ASR_PROVIDER` 显式覆盖自动选择。Linux 上例如可强制使用
faster-whisper：

```bash
export ASR_PROVIDER=faster-whisper
export ASR_FASTER_WHISPER_MODEL=base
export ASR_CPU_THREADS=2
cd skills/video2md && bash scripts/setup_env.sh --non-interactive
```

`qwen3-asr-rs` 使用其官方 CLI 契约 `asr <model-dir> <audio> [language]`。项目解析其 `Text:` 输出并写回统一的转写缓存，因此切换后端不会改变下游 LLM 或文件格式。

## 配置

配置优先级为：环境变量 > 当前工作目录的 `.env` / `.env.local` > YAML 配置 > 代码默认值。

Skill 运行器将工作目录固定为 `skills/video2md`，它加载 Skill 内的 `.env` 和 `assets/config.yaml`。敏感值应仅写入该 `.env`，不要提交到版本控制。

```bash
# skills/video2md/.env
LLM_BASE_URL=https://api.example.com/v1
LLM_API_KEY=sk-xxx
LLM_MODEL=your-model

YTDLP_PROXY=http://127.0.0.1:7890

# 容器中使用导出的 Netscape Cookie 文件
DOUYIN_COOKIE_MODE=file
DOUYIN_COOKIE_FILE=/secure/path/cookies.txt
```

关键 ASR 配置如下。Skill 的默认路径相对 Skill 根目录；项目根目录直接运行时请使用 [configs/config.yaml.example](configs/config.yaml.example) 中的路径。

```yaml
asr:
  provider: auto
  model: Qwen/Qwen3-ASR-0.6B
  qwen3_asr_rs_command: qwen3_asr_rs/asr
  qwen3_asr_rs_model_dir: qwen3_asr_rs/Qwen3-ASR-0.6B
  faster_whisper_model: base
  faster_whisper_compute_type: int8
  faster_whisper_script: scripts/transcribe_faster_whisper.py
  cpu_threads: 0
  language: auto
  retry_times: 1

paths:
  output_dir: ./data/transcripts
  cache_dir: ./data/audio_cache
  venv_path: ./.video2md_venv

llm:
  enabled: false
  timeout_seconds: 300
  retry_times: 0
```

常用环境变量：

| 变量 | 用途 |
| --- | --- |
| `ASR_PROVIDER` | 显式选择 ASR 后端。 |
| `ASR_QWEN3_ASR_RS_COMMAND` | 覆盖 qwen3-asr-rs 二进制路径。 |
| `ASR_QWEN3_ASR_RS_MODEL_DIR` | 覆盖 Qwen3-ASR 本地模型目录。 |
| `ASR_FASTER_WHISPER_MODEL` | 设置 faster-whisper 使用的模型，例如 `base` 或 `small`；不会改变 auto 的后端选择。 |
| `ASR_CPU_THREADS` | faster-whisper 的 CPU 线程数，`0` 为后端默认。 |
| `LLM_BASE_URL` / `LLM_API_KEY` / `LLM_MODEL` | OpenAI 兼容 LLM 配置。 |
| `YTDLP_PROXY` | yt-dlp 使用的 HTTP 代理。 |
| `DOUYIN_COOKIE_MODE` | `none`、`file` 或 `browser`。 |
| `DOUYIN_COOKIE_FILE` | `file` 模式下的 Netscape Cookie 文件。 |

## 输入、缓存与产物

支持 YouTube、Douyin、TikTok、Bilibili 和其他 yt-dlp 支持的公开链接，也支持 `youtu.be`、`v.douyin.com` 等短链接、包含第一个 HTTP/HTTPS URL 的分享文案，以及本地 MP3、WAV、MP4 等文件。

缓存键使用 `platform + resourceID`，短链接和完整链接会复用同一缓存。抖音的缓存命中要求 MP3 与 MP4 同时存在，避免将背景音乐错误当作完整视频音轨。

```text
skills/video2md/
├── data/
│   ├── audio_cache/
│   │   ├── ytb_<id>.mp3
│   │   ├── dy_<id>.mp3
│   │   ├── dy_<id>.mp4
│   │   └── <platform>_<id>.metadata.json
│   └── transcripts/
│       ├── <platform>_<id>.txt
│       └── <platform>_<id>_<title>.md
├── qwen3_asr_rs/
└── dist/video2md
```

LLM 启用后，Markdown 会按标题生成安全文件名，并写入缓存索引；下次运行优先复用已有结果。CLI 在结束时打印音频缓存、原始转写和可用的 Markdown 路径。

## 项目方式

项目根目录的 `scripts/setup_env.sh` 是独立的开发安装入口，运行时产物放在项目根目录（`.env`、`.video2md_venv/`、`dist/`、`qwen3_asr_rs/` 与 `configs/config.yaml`）。Skill 安装脚本则只管理 `skills/video2md/` 下的独立环境。本地开发可使用：

```bash
bash scripts/setup_env.sh --non-interactive
go test ./...
go build -trimpath -o dist/video2md ./cmd/cli

# 推荐仍通过 Skill runner 运行，以固定工作目录和默认配置。
bash skills/video2md/scripts/run-video2md.sh "https://youtu.be/VIDEO_ID"
```

构建发布包时传入 tag，脚本会在 `dist/<tag>/` 下生成 macOS（x64、ARM64）、
Linux（x64、ARM64）和 Windows（x64）共五个产物：

```bash
bash scripts/build_release.sh v0.2.0
```

直接调用 `go run ./cmd/cli` 或 `./dist/video2md` 时，相对 `data/`、`.env` 和配置路径由当前工作目录决定；需要项目方式配置时可从 `configs/config.yaml.example` 创建实际配置文件，并显式传入 `-config`。

## 安全与限制

- 命令日志会脱敏 Cookie、代理凭据和敏感 yt-dlp 参数；Resolve 阶段的原始 JSON 不写入日志尾部。
- API Key、Cookie 文件和模型权重不应提交到 Git。
- 浏览器 Cookie 提取适合本机；容器与远程环境应使用受控的 Cookie 文件路径。
- 这是本地单进程 CLI，不提供 HTTP 服务、队列、并发任务管理或跨进程工作流恢复。

## 相关文档

- [架构设计](docs/基于Eino的多平台视频转写工作流%20架构设计.md)
- [Linux 执行待办与处理结论](docs/linux执行待办.md)
