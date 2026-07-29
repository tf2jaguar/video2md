# video2md

基于 Eino Graph 的多平台视频转写工作流。项目使用 yt-dlp 统一完成远程视频链接解析、元数据获取和媒体下载，再通过 Qwen3-ASR 生成原始转写，并可选调用 OpenAI 兼容接口进行 Markdown 优化。

## 当前实现边界

当前实现是面向本地单任务执行的 Go CLI，不是 HTTP 服务、任务队列或持久化工作流引擎。Eino Graph 用于组织确定性 DAG、缓存/降级分支、节点级重试和回调日志；它不包含 Agent 自主规划、多租户任务调度、数据库状态持久化或跨进程断点恢复。

- 每次调用在内存中创建 `TraceID` 和工作流上下文；进程退出后不保留节点状态。
- 音频、转写和 Markdown 缓存在本地文件系统中，用于重跑时跳过已完成文件。
- 长任务、并发配额、人工审核、重试队列和服务端鉴权不在本项目范围内。
- 项目默认针对 Apple Silicon 本机使用 Qwen3-ASR MLX；部署到 Linux 或多机环境需要替换/新增 ASR 适配器。

支持的输入包括：

- YouTube、Douyin、TikTok、Bilibili 以及其他 yt-dlp 支持的公开链接。
- `v.douyin.com`、`vm.tiktok.com`、`vt.tiktok.com` 等短链接。
- 包含分享文案的文本，程序会提取其中第一个 HTTP/HTTPS URL。
- 本地 MP3、WAV、MP4 等音视频文件。

> yt-dlp 的站点支持会随平台接口、Cookie、地区限制和风控策略变化。出现在 yt-dlp 支持列表中不代表所有内容长期稳定可用。

## 工作流程

```text
输入 URL / 分享文本 / 本地文件
             │
             ▼
       输入解析与平台提示
             │
             ▼
    yt-dlp Resolve（远程资源）
真实 extractor / 资源 ID / 元数据
             │
             ▼
          缓存检查
             │
             ▼
       yt-dlp 获取完整音轨
     -f "bestaudio/best" -x
             │
      ┌──────┴──────┐
      │             │
 audio-only     muxed video
 只下载音频     下载视频并提取
      │             │
      └──────┬──────┘
             ▼
         Qwen3-ASR
             ▼
       LLM Markdown 优化
             ▼
            输出
```

平台媒体格式不同，但业务流程保持统一：

- YouTube 通常提供独立 audio-only 格式，程序优先只下载 Opus、M4A 等音频流。
- Douyin 普通视频通常没有与完整视频声音等价的纯音频流，yt-dlp 会下载带 AAC 音轨的 MP4，再通过 ffmpeg 提取 MP3。
- Douyin 返回的背景音乐地址不会作为 ASR 音轨，因为背景音乐可能不包含视频中的人物说话声和环境声。
- 如果正常音频获取失败，程序会降级下载完整视频，再由公共 ffmpeg 节点提取 MP3。

## 环境要求

- Go 1.24 或更高版本。
- Python 3.10 或更高版本。
- ffmpeg 和 ffprobe。
- Apple Silicon macOS，Qwen3-ASR MLX 在该环境下支持最好。
- 完整 YouTube 支持建议安装 Deno 或其他 yt-dlp 支持的 JavaScript Runtime。

### 运行时依赖安装说明

默认配置允许程序在 `env.auto_install=true` 和 `env.auto_install_python_packages=true` 时创建虚拟环境、安装 Python 包，并在缺少 ffmpeg 时尝试执行 `brew install ffmpeg`。这适合个人 macOS CLI 的首次使用，不适合生产服务：生产环境应在镜像构建或发布阶段预装并锁定依赖，然后关闭这两个选项。

Python 环境会使用以下主要依赖：

- `yt-dlp[default,curl-cffi]`
- `yt-dlp-ejs`
- `mlx-qwen3-asr`
- `httpx[socks]`

初始化环境：

```bash
./scripts/setup_env.sh
```

## 配置

复制示例配置：

```bash
cp configs/config.yaml.example configs/config.yaml
```

主要配置结构：

```yaml
asr:
  model: Qwen/Qwen3-ASR-0.6B
  language: auto

paths:
  output_dir: ./data/transcripts
  cache_dir: ./data/audio_cache
  venv_path: ./.video2md_venv

env:
  use_hf_mirror: true
  hf_endpoint: https://hf-mirror.com
  auto_install: true
  auto_install_python_packages: true

llm:
  enabled: true
  api_key: ""
  base_url: ""
  model: ""
  processed_suffix: _optimized
  timeout_seconds: 300

download:
  retry_times: 1
  yt_dlp:
    impersonate: chrome
    proxy: ""
    socket_timeout_seconds: 30
    concurrent_fragments: 4
    no_playlist: true
    cookies:
      douyin:
        mode: none # none | file | browser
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

敏感配置建议通过环境变量传入，不要提交到 Git。

## 运行

### 源码运行

```bash
go run ./cmd/cli -url "https://www.youtube.com/watch?v=VIDEO_ID"
```

也可以将输入作为第一个位置参数：

```bash
go run ./cmd/cli "https://youtu.be/VIDEO_ID"
```

### 可执行文件

构建当前系统可执行文件：

```bash
mkdir -p dist
go build -trimpath -o dist/video2md ./cmd/cli
```

运行：

```bash
./dist/video2md -url "https://www.youtube.com/watch?v=VIDEO_ID"
```

可执行文件仍依赖项目配置的 Python 虚拟环境、yt-dlp、ffmpeg 和 ASR 模型文件。

### 常用参数

```text
-url string         视频 URL、分享文本或本地文件
-config string      配置文件，默认 configs/config.yaml
-language string    ASR 语言，例如 auto、zh、en
-enable-llm         是否启用 LLM Markdown 优化
-cache-dir string   音频、视频和元数据缓存目录
-output-dir string  转写和 Markdown 输出目录
```

禁用 LLM：

```bash
./dist/video2md -url "VIDEO_URL" -enable-llm=false
```

本地文件：

```bash
./dist/video2md -url "/path/to/input.mp4"
```

## Douyin fresh cookies

Douyin 的详情接口经常要求来自近期浏览器会话的 Cookie。即使视频公开、账号未登录，也可能出现：

```text
Fresh cookies (not necessarily logged in) are needed
Failed to parse JSON
HTTP Error 403
```

### 本地桌面：读取浏览器 Cookie

推荐本地 macOS 使用 browser 模式：

```bash
export DOUYIN_COOKIE_MODE=browser
export DOUYIN_COOKIES_FROM_BROWSER=chrome

# 可选；不设置时由 yt-dlp 使用浏览器默认 Profile
export DOUYIN_BROWSER_PROFILE=Default

./dist/video2md -url "https://v.douyin.com/SHORT_LINK"
```

也可以在 `configs/config.yaml` 中配置：

```yaml
download:
  yt_dlp:
    cookies:
      douyin:
        mode: browser
        browser: chrome
        profile: Default
```

程序会在 Resolve 和下载阶段使用相同的 Cookie、Referer 和浏览器模拟参数。浏览器模式发生 fresh-cookie 错误时，会重新读取 Cookie 并有限重试。

### 服务器或容器：Cookie 文件

使用 Netscape 格式 Cookie 文件：

```bash
export DOUYIN_COOKIE_MODE=file
export DOUYIN_COOKIE_FILE=/secure/path/douyin.cookies.txt

./dist/video2md -url "https://www.douyin.com/video/VIDEO_ID"
```

安全要求：

- Cookie 文件不得提交到 Git。
- Unix 系统建议执行 `chmod 600 /secure/path/douyin.cookies.txt`。
- 配置中只保存路径，不保存 Cookie 明文。
- file 模式发现 Cookie 失效后不会反复使用同一文件盲目重试。

可选环境变量：

```text
DOUYIN_COOKIE_MODE
DOUYIN_COOKIE_FILE
DOUYIN_COOKIES_FROM_BROWSER
DOUYIN_BROWSER_PROFILE
DOUYIN_BROWSER_FALLBACK

TIKTOK_COOKIE_MODE
TIKTOK_COOKIE_FILE
TIKTOK_COOKIES_FROM_BROWSER
TIKTOK_BROWSER_PROFILE
TIKTOK_BROWSER_FALLBACK

YTDLP_IMPERSONATE
YTDLP_PROXY
YTDLP_SOCKET_TIMEOUT_SECONDS
YTDLP_CONCURRENT_FRAGMENTS
```

如果 `curl-cffi` 的浏览器模拟发生 TLS/OpenSSL 兼容错误，程序会移除 `--impersonate` 自动重试，不会让可选模拟能力阻断整个下载链路。

## LLM 配置

通过环境变量设置 OpenAI 兼容接口：

```bash
export LLM_API_KEY="..."
export LLM_BASE_URL="https://api.example.com/v1"
export LLM_MODEL="MODEL_NAME"

./dist/video2md -url "VIDEO_URL" -enable-llm=true
```

LLM 调用失败时会保留原始转写，并以 warning 形式返回，不影响原始文本输出。

LLM 当前输出自由 Markdown，不使用 JSON Schema 校验。该策略适合“转写保真整理”；如扩展到需要事实证据、置信度、审核状态或数据库入库的场景，应改为结构化 JSON 输出并由程序渲染 Markdown。

## 输出与缓存

默认目录：

- 音频、视频和元数据缓存：`./data/audio_cache`
- ASR 临时工作目录：`./data/audio_cache/asr_workspaces`
- 原始转写：`./data/transcripts`
- LLM 优化 Markdown：`./data/transcripts`

以 Douyin 作品为例：

```text
data/audio_cache/dy_<resourceID>.mp4
data/audio_cache/dy_<resourceID>.mp3
data/audio_cache/dy_<resourceID>.metadata.json
data/transcripts/dy_<resourceID>.txt
data/transcripts/dy_<resourceID>_<LLM生成的一级标题>.md
```

LLM 优化文件使用结果中的第一个一级标题命名。例如一级标题为
`2024年上半年中国经济数据深度分析` 时，最终文件名为
`ytb_<resourceID>_2024年上半年中国经济数据深度分析.md`。不适合文件名的字符会替换为 `-`。

文件名前缀使用平台简写：YouTube 为 `ytb`，抖音为 `dy`，其他平台保留原平台名。

视频保留策略：

- Douyin 正常提取 MP3 时使用 `--keep-video --force-overwrites`，MP4 与 MP3 同时保留；`--force-overwrites` 仅用于补齐升级前已有 MP3、但缺少 MP4 的缓存。
- Douyin 缓存只有 MP3、MP4 同时存在时才视为命中；旧缓存缺少 MP4 时会自动补齐。
- 任意平台进入完整视频降级路径后，视频文件都会保留。
- 本地输入文件永远不会删除。

缓存键使用 yt-dlp Resolve 返回的真实 extractor 和资源 ID，因此短链接和完整链接可以映射到同一作品缓存。

## 日志安全

- `--cookies`、`--cookies-from-browser`、代理和认证参数会在日志中脱敏。
- yt-dlp Resolve JSON 不写入日志尾部，避免泄露 Cookie 和临时媒体签名 URL。
- 错误摘要会再次清理 Cookie 值和带查询参数的签名 URL。

## 已验证 Douyin 链路

测试链接：`https://v.douyin.com/VGDHxsPns0o`。

验证结果：

- 短链接成功展开为 Douyin 作品 `7663344372934587045`。
- 成功获取标题、作者、时长和规范 URL。
- 该作品返回 24 个 muxed formats、0 个 audio-only formats。
- yt-dlp 下载 MP4 后成功提取 MP3。
- MP4、MP3 和元数据文件均成功保留。
- Qwen3-ASR 成功生成非空中文转写。
- 第二次运行可命中缓存，跳过重复下载和转写。

详细设计和验证记录见 [docs/yt-dlp统一多平台解析下载方案.md](docs/yt-dlp统一多平台解析下载方案.md)。

## 测试

```bash
go test ./...
go vet ./...
```

如果执行环境不允许写入默认 Go Build Cache，可以临时指定：

```bash
GOCACHE=/tmp/video2md-gocache go test ./...
GOCACHE=/tmp/video2md-gocache go vet ./...
```

当前单元测试覆盖输入解析、下载参数/降级、缓存、命令参数脱敏和部分节点逻辑。真实视频下载、浏览器 Cookie、ASR 模型调用、LLM API、自动安装和端到端恢复流程依赖外部服务与本机环境，尚未纳入自动化集成测试。

## 生产化建议

若要接入 n8n、Webhook 或多用户服务，不应直接并发调用 CLI。建议将本项目封装为独立 worker：由 API/队列创建任务，数据库记录输入、状态、重试和产物路径，worker 负责下载、ASR 和 LLM 节点，n8n 仅负责触发、通知和人工审核。

涉及 Cookie、LLM Key 和下载链接时，凭据仅通过环境变量或密钥服务注入，禁止写入可提交的配置文件和日志。

## 文档总览

项目的当前代码核验、运行边界、历史文档状态、微信群消息分析复用建议和后续演进路线，见 [docs/video2md-项目总览与文档核验.md](docs/video2md-项目总览与文档核验.md)。原有架构、下载方案、工作流图和历史审查文档均保留，未经确认不删除。

## 注意事项

- 第一次运行 Qwen3-ASR 可能需要下载约 1.2 GB 的模型文件。
- 完整 YouTube 支持建议安装 Deno，并确保 `yt-dlp-ejs` 可用。
- Douyin、TikTok 等平台可能因地区、Cookie、验证码和反自动化策略临时失败。
- 项目不处理 DRM、付费、私有或无访问权限的内容。
- `configs/config.yaml`、`.video2md_venv` 和 `data` 默认不应提交到版本控制。
