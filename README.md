# video2md

`video2md` 是一个本地单任务视频转写 CLI。它用 Eino Graph 编排输入解析、yt-dlp 媒体获取、ASR、可选的 LLM Markdown 整理和本地缓存。

入口已经切换为仓库根目录命令行方式：初始化环境后，直接执行 `dist/video2md`。支持公开视频链接、分享文案和本地音视频文件。不会尝试绕过 DRM、付费内容、私有内容、登录限制或验证码。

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

音频下载和 ASR 的重试次数独立配置。LLM 整理遇到 429 或 5xx 时会按 1、2、4、8、16、32 秒指数退避重试 6 次，仍失败则记录错误并保留原始 `.txt` 转写；音频下载失败时会降级为下载完整视频再提取音频。

## 安装

在仓库根目录运行：

```bash
bash scripts/setup_env.sh --non-interactive
```

该脚本是根目录 CLI 的标准初始化入口，幂等执行。它会创建或更新：

- `dist/video2md`：当前平台可执行文件；下载失败时使用本地 Go 编译。
- `configs/config.yaml`：从 [configs/config.yaml.example](configs/config.yaml.example) 创建的本地配置文件。
- `.video2md_venv/`：yt-dlp、SOCKS 支持和按需选择的 Python ASR 依赖。
- `qwen3_asr_rs/`：Linux 自动后端使用的 `qwen3-asr-rs` CPU 发行物、Qwen3-ASR 0.6B 模型和 tokenizer。
- `.env`：LLM、代理、Cookie 与可选 ASR 覆盖项。
- `data/`：运行时音频缓存、转写和 Markdown 产物目录。

系统需要 Python 3.10+ 和 ffmpeg。Linux 使用 `qwen3-asr-rs` 时，首次准备模型和 libtorch 会占用数 GB 空间；下载 qwen3-asr-rs 还需要 `curl` 和 `unzip`。这些运行时目录均不应提交到 Git。

## 运行

从仓库根目录直接调用二进制：

```bash
# YouTube
./dist/video2md -config configs/config.yaml -url "https://www.youtube.com/watch?v=VIDEO_ID"

# 抖音分享文案
./dist/video2md -config configs/config.yaml -url "3.14 复制打开抖音 https://v.douyin.com/SHORT_LINK"

# 本地媒体
./dist/video2md -config configs/config.yaml -url "/absolute/path/to/demo.mp4"

# 只保留原始转写
./dist/video2md -config configs/config.yaml -url "https://youtu.be/VIDEO_ID" -enable-llm=false
```

`-config configs/config.yaml` 是默认值，显式写出可以避免从其他目录运行时加载错配置。相对路径以当前工作目录为基准；建议进入仓库根目录执行，或给 `-config`、`-url`、`-output-dir`、`-cache-dir` 使用绝对路径。

常用参数：

```text
-url string         视频 URL、分享文本或本地音视频文件
-config string      配置文件路径，默认 configs/config.yaml
-language string    ASR 语言，例如 auto、zh、en
-enable-llm         是否启用 LLM Markdown 整理
-cache-dir string   音频、视频和元数据缓存目录
-output-dir string  原始转写和 Markdown 输出目录
```

CLI 结束时会打印音频缓存、原始转写和可用的 Markdown 路径。需要结构化笔记时优先使用 `LLM 优化后文件`；需要逐字稿时使用 `原始转写文件`。

## ASR 后端

`asr.provider` 支持 `auto`、`mlx-qwen3-asr`、`qwen3-asr-rs` 和 `faster-whisper`。

自动模式按操作系统选择后端：macOS 使用 MLX，Linux 使用 `qwen3-asr-rs` 和 Qwen3-ASR 0.6B 本地模型，其他系统使用 faster-whisper。`faster_whisper_model` 仅配置 faster-whisper 的模型，不参与自动选择。

显式设置 `ASR_PROVIDER` 或 `asr.provider` 会直接指定后端。环境初始化会在媒体下载前检查选中后端；缺少二进制、模型、启动脚本或 Python 模块时会提示重新运行根目录安装脚本。

Linux 上例如可强制使用 faster-whisper：

```bash
export ASR_PROVIDER=faster-whisper
export ASR_FASTER_WHISPER_MODEL=base
export ASR_CPU_THREADS=2
bash scripts/setup_env.sh --non-interactive
```

`qwen3-asr-rs` 使用其官方 CLI 契约 `asr <model-dir> <audio> [language]`。项目解析其 `Text:` 输出并写回统一的转写缓存，因此切换后端不会改变下游 LLM 或文件格式。

## 配置

配置优先级为：环境变量 > 当前工作目录的 `.env` / `.env.local` > YAML 配置 > 代码默认值。

直接执行 `dist/video2md` 时，建议在仓库根目录运行，让程序加载根目录 `.env` 和 `configs/config.yaml`。敏感值应仅写入 `.env`，不要提交到版本控制。

```bash
# .env
LLM_BASE_URL=https://api.example.com/v1
LLM_API_KEY=sk-xxx
LLM_MODEL=your-model

YTDLP_PROXY=http://127.0.0.1:7890

# 容器中使用导出的 Netscape Cookie 文件
DOUYIN_COOKIE_MODE=file
DOUYIN_COOKIE_FILE=/secure/path/cookies.txt
```

关键 ASR 与路径配置如下：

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
  enabled: true
  timeout_seconds: 300
  retry_times: 0
```

`llm.retry_times` 保持为节点级兼容配置。OpenAI 兼容接口返回 429 或 5xx 时，LLM adapter 会内置执行 6 次指数退避重试；其它 4xx、配置错误或空响应不会重试。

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
video2md/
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

## 开发与发布

本地开发可使用：

```bash
bash scripts/setup_env.sh --non-interactive
go test ./...
go build -trimpath -o dist/video2md ./cmd/cli
./dist/video2md -config configs/config.yaml -url "https://youtu.be/VIDEO_ID"
```

构建发布包时传入 tag，脚本会在 `dist/<tag>/` 下生成 macOS（x64、ARM64）、Linux（x64、ARM64）和 Windows（x64）共五个产物：

```bash
bash scripts/build_release.sh v0.2.0
```

## 安全与限制

- 命令日志会脱敏 Cookie、代理凭据和敏感 yt-dlp 参数；Resolve 阶段的原始 JSON 不写入日志尾部。
- API Key、Cookie 文件和模型权重不应提交到 Git。
- 浏览器 Cookie 提取适合本机；容器与远程环境应使用受控的 Cookie 文件路径。
- 这是本地单进程 CLI，不提供 HTTP 服务、队列、并发任务管理或跨进程工作流恢复。

## 相关文档

- [架构设计](docs/基于Eino的多平台视频转写工作流%20架构设计.md)
