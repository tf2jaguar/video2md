# 基于 yt-dlp 的统一多平台解析下载方案

## 1. 背景与目标

当前项目已经使用 yt-dlp 处理 YouTube，并为 Douyin 预留了适配器，但现有 Douyin 实现只是简单委托给 YouTube 下载器，TikTok 也没有独立的平台识别和配置能力。

本方案调整为：**所有远程音视频平台统一使用 yt-dlp 完成链接解析、元数据获取和媒体下载**，不再迁移或依赖 TikTokDownloader。

目标如下：

1. 使用一套解析、缓存、下载和音频转换流程支持 YouTube、Douyin、TikTok、Bilibili 以及 yt-dlp 已支持的其他平台。
2. 平台差异只体现在 yt-dlp 参数策略中，不再为每个平台重复实现下载协议。
3. 正确处理 Douyin 对 fresh cookies 的要求，支持浏览器实时读取和 Cookie 文件两种模式。
4. 保持现有 Qwen3-ASR 转写、文本缓存、LLM Markdown 优化和结果输出逻辑不变。
5. 支持 yt-dlp nightly 版本快速跟随网站接口变化，同时允许锁定和回滚已验证版本。

## 2. 范围说明

### 2.1 本次范围

- 所有 HTTP/HTTPS 视频链接统一交给 yt-dlp。
- 使用 yt-dlp 获取平台、资源 ID、标题、作者、时长、语言和规范 URL。
- 使用 yt-dlp 的 `bestaudio/best` 格式回退策略获取完整音轨：有纯音频流时只下载音频，没有纯音频流时下载带音频的视频并提取 MP3。
- 支持按平台注入 Cookie、浏览器 Cookie、代理、Referer、客户端模拟等参数。
- Douyin、TikTok、YouTube 和其他平台共用同一个远程下载适配器。
- 本地音视频文件继续使用 Local Adapter 和 ffmpeg，不经过远程解析。

### 2.2 非本次范围

- 不迁移 TikTokDownloader 的签名、接口、批量账号采集、数据库或下载器代码。
- 不自行实现 Douyin `a_bogus`、TikTok `X-Bogus` 或 `X-Gnarly`。
- 不绕过 DRM、付费、账号权限、验证码或地区限制。
- 不保证 yt-dlp 官方清单中的所有 extractor 始终可用。
- 不修改 ASR 模型调用、转写文件格式和 LLM 优化 Prompt。

## 3. 总体架构

```text
URL / 分享文本 / 本地文件
          │
          ▼
InputParser
提取输入中的 URL，识别本地文件或远程资源
          │
          ▼
EnvironmentInit
检查 Python、yt-dlp、ffmpeg、Deno 和可选依赖
          │
          ▼
YTDLPResolve（仅远程资源）
--dump-single-json --skip-download
获取 extractor、资源 ID、规范 URL 和元数据
          │
          ▼
CacheCheck
按 extractor + resourceID 检查音频与元数据缓存
          │
     命中 ├───────────────┐
          │               │
        未命中            │
          ▼               │
YTDLPAcquireAudio         │
-f "bestaudio/best"      │
-x --audio-format mp3     │
  ├─ audio-only：只下载音频流
  └─ muxed video：下载视频后提取音频
          │               │
      异常失败时           │
          ▼               │
YTDLPDownloadVideo        │
          │               │
          ▼               │
FFmpegExtractAudio        │
          │               │
          └───────┬───────┘
                  ▼
              Qwen3-ASR
                  ▼
              LLM 优化
                  ▼
                输出
```

架构统一的是处理阶段和数据契约。不同平台仍可拥有独立的 yt-dlp 参数策略，例如 Douyin 使用 Cookie 和浏览器模拟，YouTube 启用 JavaScript Runtime。

`YTDLPAcquireAudio` 是逻辑上的统一音频获取节点，并不代表所有平台都存在可独立下载的音频流：

- YouTube 通常提供 audio-only 格式，yt-dlp 可以只下载 Opus、M4A 等音频流后转换为 MP3。
- Douyin 普通视频通常只提供包含视频和 AAC 音轨的 MP4 格式，yt-dlp 会下载该视频文件，再调用 ffmpeg 提取 MP3。
- 上述差异由 `bestaudio/best` 自动选择完成，业务工作流不需要为 Douyin 单独编排一个正常下载分支。

## 4. 核心组件设计

### 4.1 InputParser

InputParser 只负责：

- 清理 Shell 转义字符。
- 从分享文本中提取第一个 HTTP/HTTPS URL。
- 识别本地文件。
- 将远程 URL 标记为待 yt-dlp 探测资源。

InputParser 不再维护大量平台 URL 正则，也不把未知域名默认识别成 YouTube。

对于远程资源，在 yt-dlp 解析完成前可以使用规范化 URL 的稳定哈希作为临时 ID。解析成功后，使用 yt-dlp 返回的真实资源 ID 和 extractor key 更新任务信息。

### 4.2 YTDLPClient

新增统一的 `YTDLPClient`，封装所有 yt-dlp 调用：

```go
type YTDLPClient interface {
    Resolve(ctx context.Context, req ResolveRequest) (MediaInfo, error)
    AcquireAudio(ctx context.Context, req DownloadRequest) (AudioResult, error)
    DownloadVideo(ctx context.Context, req DownloadRequest) (VideoResult, error)
}
```

统一媒体信息：

```go
type MediaInfo struct {
    ExtractorKey string
    Platform     string
    ResourceID   string
    CanonicalURL string
    Title        string
    Uploader     string
    Duration     float64
    Language     string
    IsLive       bool
}
```

平台值优先使用 yt-dlp 的 `extractor_key` 或 `extractor` 字段生成，例如：

| extractor key | 缓存平台名 |
|---|---|
| `Youtube` | `youtube` |
| `Douyin` | `douyin` |
| `TikTok` | `tiktok` |
| `BiliBili` | `bilibili` |
| 其他 | 规范化后的 extractor key |

### 4.3 PlatformPolicy

所有远程平台使用同一个 YTDLPClient，但通过 `PlatformPolicy` 添加平台参数：

```go
type PlatformPolicy interface {
    ResolveArgs(cfg config.Config) []string
    AcquireAudioArgs(cfg config.Config) []string
    DownloadVideoArgs(cfg config.Config) []string
}
```

建议内置以下策略：

- `DefaultPolicy`：适用于大多数 yt-dlp 支持的平台。
- `YouTubePolicy`：检查 yt-dlp-ejs 和 JavaScript Runtime。
- `DouyinPolicy`：注入 fresh cookies、浏览器模拟和 Referer。
- `TikTokPolicy`：支持可选 Cookie、浏览器模拟和请求间隔。

平台策略只负责参数，不负责自行发送平台 API 请求。

### 4.4 YTDLPResolve 节点

远程资源首先执行：

```bash
python -m yt_dlp \
  --dump-single-json \
  --skip-download \
  --no-warnings \
  "VIDEO_URL"
```

该节点完成：

1. 展开短链接。
2. 确定实际 extractor。
3. 获取真实资源 ID。
4. 获取标题、作者、时长、语言和规范 URL。
5. 将元数据保存在工作流上下文中。

缓存检查必须放在 Resolve 之后，确保同一作品的短链接和完整链接使用相同缓存键：

```text
<extractor>_<resourceID>.mp3
```

可以额外保存一个 URL 映射缓存：

```text
stableHash(originalURL) -> extractor + resourceID + canonicalURL
```

后续再次输入相同短链接时，可以先读取映射缓存，减少一次网络探测。

### 4.5 音频下载

统一使用 yt-dlp 的 audio-only 优先、muxed video 回退策略：

```bash
python -m yt_dlp \
  -f "bestaudio/best" \
  -x \
  --audio-format mp3 \
  --audio-quality 0 \
  --no-playlist \
  -o "/target/audio.mp3" \
  "VIDEO_URL"
```

也可以使用 yt-dlp 内置的 MP3 预设：

```bash
python -m yt_dlp -t mp3 --no-playlist -o "/target/audio.mp3" "VIDEO_URL"
```

其核心选择规则为 `ba/b`：

1. `bestaudio`（`ba`）：优先选择只有音频、没有视频的最佳格式。
2. `best`（`b`）：平台没有纯音频格式时，回退到最佳音视频合并格式。
3. `-x`：下载完成后通过 ffmpeg 提取或转换目标音频。

不能只使用下面的命令：

```bash
python -m yt_dlp -x --audio-format mp3 "VIDEO_URL"
```

`-x` 只表示下载后执行音频提取，并不负责选择 audio-only 格式。没有显式 `-f` 时，yt-dlp 默认通常等价于 `bestvideo*+bestaudio/best`，因此即使处理 YouTube，也可能同时下载视频流和音频流。

#### YouTube 实际行为

YouTube 通常提供独立音频格式：

```text
bestaudio 命中
  -> 只下载 Opus/M4A 等音频流
  -> 必要时转换为 MP3
```

这能避免下载无用的视频流，减少网络流量和临时磁盘占用。

#### Douyin 实际行为

Douyin 普通视频的 yt-dlp formats 通常来自 `play_addr`、`download_addr` 和 `bit_rate`，表现为带 H.264/H.265 视频和 AAC 音轨的 MP4，没有与完整视频声音等价的 audio-only 格式：

```text
bestaudio 未命中
  -> 回退 best
  -> 下载带音频的 MP4
  -> ffmpeg 从 MP4 提取 MP3
```

Douyin 的 AcquireAudio 命令必须增加 `--keep-video --force-overwrites`，提取 MP3 后保留下载得到的 MP4。`--force-overwrites` 用于升级后 MP3 已存在但 MP4 缺失的补齐场景，避免 yt-dlp 因最终 MP3 已存在而跳过下载。文件与 MP3 一起存放在音频缓存目录：

```text
data/audio_cache/douyin_<resourceID>.mp4
data/audio_cache/douyin_<resourceID>.mp3
```

Douyin 音频缓存只有在 MP3 和 MP4 同时存在时才算命中。升级前已经存在 MP3、但 MP4 被删除的任务会自动重新进入 AcquireAudio 补齐 MP4；已有 ASR 和 LLM 结果仍可继续命中各自缓存。

Douyin 返回的 `music` 或背景音乐元数据不能替代视频完整音轨，因为它可能不包含人物说话声、环境声和后期混音，不得将背景音乐 URL 用作 ASR 输入。

`YTDLPAcquireAudio` 已经覆盖 Douyin 的正常“下载视频再提取音频”行为。只有该命令异常失败，且错误不是 Cookie、认证、DRM 或地区限制时，才执行显式完整视频降级：

```bash
python -m yt_dlp \
  -f "bestvideo*+bestaudio/best" \
  --merge-output-format mp4 \
  --no-playlist \
  -o "/target/video.%(ext)s" \
  "VIDEO_URL"
```

下载成功后复用现有 ffmpeg 节点提取 MP3。

所有中间视频使用独立扩展名或临时目录，并作为缓存产物保留。任何远程平台进入显式完整视频降级路径后，成功生成 MP3 也不删除下载的视频；本地输入文件同样永不删除。失败时保留必要诊断信息，但不保留包含 Cookie 的日志。

### 4.6 元数据处理

元数据由 YTDLPResolve 一次性获取。原有 `ExtractVideoMetadata` 节点不应在下载后再次调用 yt-dlp，否则会产生重复网络请求，并可能覆盖已经解析成功的元数据。

Douyin 同样具备元数据，不需要为了获取元数据先下载视频。yt-dlp 的 Douyin extractor 可以返回：

- 作品 ID、标题和描述。
- 发布者名称、UID、频道和主页地址。
- 发布时间和视频时长。
- 浏览、点赞、分享、评论和收藏数量。
- 封面、背景音乐名称和音乐作者。
- 可下载的视频 formats。

Douyin 元数据解析依赖详情接口，因此 fresh cookies 失效时可能在 `YTDLPResolve` 阶段就失败。Resolve 和 AcquireAudio 必须使用相同的 Cookie、代理、Referer 和 impersonate 策略。

新的处理方式：

1. Resolve 成功后写入 `Audio.Metadata`。
2. 音频下载成功后直接写入元数据缓存。
3. 缓存命中时读取音频和元数据。
4. 元数据缺失不阻止 ASR，但记录 warning。

## 5. Douyin fresh cookies 处理方案

### 5.1 fresh cookies 的含义

Douyin 经常要求来自近期浏览器会话的 Cookie。即使不登录账号，也可能需要浏览器访问 Douyin 后生成的风控和设备 Cookie。

常见错误包括：

```text
Fresh cookies (not necessarily logged in) are needed
Failed to parse JSON
HTTP Error 403
web detail JSON 返回空内容
```

“fresh”没有可靠的固定有效期。Cookie 是否有效由 Douyin 当前的设备、IP、浏览器会话和风控状态共同决定，因此不能仅通过文件修改时间断定 Cookie 一定有效。

### 5.2 Cookie 模式

为 Douyin 支持三种模式：

#### 模式一：浏览器实时读取

适用于本地桌面运行，优先解决 fresh-cookie 问题：

```bash
python -m yt_dlp \
  --cookies-from-browser "chrome:Default" \
  --impersonate chrome \
  --referer "https://www.douyin.com/" \
  --dump-single-json \
  --skip-download \
  "DOUYIN_URL"
```

也可以使用 Edge、Firefox 或 Safari，具体名称以 yt-dlp 支持列表为准。

优点：

- 每次调用直接读取浏览器当前 Cookie。
- 不需要手动维护 Cookie 文件。
- 用户在浏览器重新访问或完成人机验证后，下一次调用即可读取新会话。

限制：

- 服务进程必须有权限访问浏览器配置和系统密钥链。
- 浏览器配置目录、容器和远程服务器环境可能不可用。
- 浏览器数据库锁定或系统权限可能导致读取失败。

#### 模式二：Netscape Cookie 文件

适用于服务进程、容器和无浏览器环境：

```bash
python -m yt_dlp \
  --cookies "/secure/path/douyin.cookies.txt" \
  --impersonate chrome \
  --referer "https://www.douyin.com/" \
  --dump-single-json \
  --skip-download \
  "DOUYIN_URL"
```

要求：

- 文件必须是 yt-dlp 支持的 Netscape Cookie 格式。
- Cookie 文件由外部流程或人工定期更新。
- Cookie 文件不得提交到 Git。
- Unix 系统建议权限设为 `0600`。
- 配置中只保存文件路径，不保存 Cookie 明文。

#### 模式三：不提供 Cookie

允许对公开资源进行尝试，但 Douyin 解析失败概率较高。该模式只适合作为兼容选项，不作为生产默认配置。

### 5.3 推荐选择

| 运行环境 | 推荐模式 |
|---|---|
| macOS 本地 CLI | `browser` |
| 有桌面浏览器的开发环境 | `browser` |
| 容器、服务器、CI | `file` |
| 临时测试 | `none` 或 `browser` |

### 5.4 Cookie 参数必须用于所有 yt-dlp 阶段

同一个任务的解析和下载必须使用相同认证策略：

```text
ResolveArgs = CookieArgs + ImpersonateArgs + RefererArgs
AcquireAudioArgs = CookieArgs + ImpersonateArgs + RefererArgs
DownloadVideoArgs = CookieArgs + ImpersonateArgs + RefererArgs
```

不能只在 `--dump-single-json` 时指定 Cookie，否则解析得到的媒体 URL可能在下载阶段因会话不一致而返回 403。

### 5.5 fresh-cookie 错误处理

新增 Douyin 错误分类：

```go
type CookieExpiredError struct {
    Platform string
    Cause    error
}
```

匹配以下错误特征：

- `Fresh cookies`
- `cookies are needed`
- `Failed to parse JSON` 且 extractor 为 Douyin
- Douyin 详情接口 403
- Douyin 详情响应为空

处理策略：

1. `browser` 模式：重新读取浏览器 Cookie 后重试一次。
2. `file` 模式：不重复使用相同文件进行无意义重试，直接返回可操作错误，提示更新 Cookie 文件。
3. 如果同时配置 file 和 browser fallback：file 失败后允许切换 browser 重试一次。
4. Cookie 刷新重试独立于普通网络重试，最多一次，避免触发更强风控。
5. 返回错误时包含平台、Cookie 模式和建议操作，但不输出 Cookie 内容。

建议错误信息：

```text
Douyin 需要新的浏览器 Cookie。请先在配置的浏览器中打开目标视频并完成人机验证，
或更新 DOUYIN_COOKIE_FILE 指向的 Netscape Cookie 文件后重试。
```

## 6. 配置设计

建议扩展配置：

```yaml
download:
  retry_times: 1
  yt_dlp:
    release_channel: nightly
    impersonate: chrome
    proxy: ""
    socket_timeout_seconds: 30
    concurrent_fragments: 4
    no_playlist: true
    cookies:
      douyin:
        mode: browser     # none | file | browser
        file: ""
        browser: chrome
        profile: Default
        browser_fallback: false
      tiktok:
        mode: none
        file: ""
        browser: chrome
        profile: Default
        browser_fallback: false
      default:
        mode: none
        file: ""
        browser: ""
        profile: ""
        browser_fallback: false
```

敏感配置通过环境变量覆盖：

```text
DOUYIN_COOKIE_MODE
DOUYIN_COOKIE_FILE
DOUYIN_COOKIES_FROM_BROWSER
DOUYIN_BROWSER_PROFILE
TIKTOK_COOKIE_MODE
TIKTOK_COOKIE_FILE
YTDLP_PROXY
YTDLP_IMPERSONATE
```

不要通过命令行参数传递 Cookie 明文；`--cookies` 只传文件路径，`--cookies-from-browser` 只传浏览器和配置名称。

## 7. 命令构建与日志脱敏

当前命令服务会记录命令和全部参数。新增 YTDLPClient 后应增加参数脱敏器，至少处理：

- `--cookies` 后的文件路径可只保留文件名或标记为 `<redacted-cookie-file>`。
- `--proxy` 中的用户名、密码必须隐藏。
- `--add-header Cookie:`、`--username`、`--password`、`--video-password` 必须隐藏。
- yt-dlp 输出中如果包含请求头、Cookie 或签名 URL，日志只保留错误摘要。
- 不允许在 warning 或重试日志中打印完整命令行。

真实执行参数和日志参数应分别构建，不能通过修改真实参数实现脱敏。

## 8. 环境与版本管理

### 8.1 Python 依赖

建议安装：

```bash
python -m pip install -U --pre "yt-dlp[default,curl-cffi]"
```

其中：

- `default` 包含 yt-dlp 推荐的默认依赖和 EJS 支持。
- `curl-cffi` 用于 `--impersonate` 浏览器请求模拟。
- Python 要求保持 3.10 及以上。

### 8.2 JavaScript Runtime

完整 YouTube 支持需要 yt-dlp-ejs 和 JavaScript Runtime。官方推荐 Deno，也可以使用受支持版本的 Node.js、Bun 或 QuickJS。

环境初始化应执行能力检查：

```text
python 可用
yt-dlp 可用
ffmpeg/ffprobe 可用
yt-dlp-ejs 可用
Deno 或其他 JS Runtime 可用
curl-cffi 可用（启用 impersonate 时）
```

缺少 Deno 不应阻止 Local 或部分非 YouTube 平台运行，但应对 YouTube 输出明确 warning。

### 8.3 发布通道

yt-dlp 官方推荐普通用户使用 nightly，因为网站接口变化往往先在 nightly 修复。

项目建议：

1. 开发环境默认 nightly。
2. 生产环境锁定一个已经通过集成测试的 nightly 版本。
3. 不在每次工作流运行时自动升级 yt-dlp。
4. 通过独立升级命令更新版本并运行多平台回归测试。
5. 保留上一版本，升级失败时可以快速回滚。
6. 在日志和最终结果中记录实际 yt-dlp 版本。

## 9. 工作流改造

### 9.1 主图

主图保持：

```text
InputParser
  -> EnvInit
  -> AudioFetchSubGraph
  -> ASR
  -> LLMOptimize（可选）
  -> ResultOutput
```

ASR 和 LLM 节点不修改。

### 9.2 AudioFetchSubGraph

调整为：

```text
ResolveSource
  -> CheckAudioCache
      ├─ hit  -> ReadCacheMetadata -> END
      └─ miss -> AcquireAudio（-f bestaudio/best -x）
                    ├─ audio-only -> 只下载音频流并转换
                    ├─ muxed      -> 下载视频并提取音频
                    ├─ success -> WriteMetadata -> END
                    └─ unexpected fail -> DownloadVideo
                                      -> FormatAudio
                                      -> WriteMetadata
                                      -> END
```

主要变化：

- 新增 ResolveSource。
- 移除独立的 PlatformRoute 或将其改为 PlatformPolicy 选择。
- 移除下载后的 ExtractVideoMetadata。
- 所有远程平台统一调用 YTDLPClient。
- 平台是否存在纯音频流由 yt-dlp format selector 决定，不在图中按平台硬编码分支。
- Local Adapter 保持独立分支。

## 10. 代码调整建议

建议涉及以下文件：

```text
internal/adapters/downloader/
├── interface.go
├── local_downloader.go
├── yt_dlp_client.go
├── yt_dlp_adapter.go
├── yt_dlp_policy.go
├── yt_dlp_policy_douyin.go
├── yt_dlp_policy_tiktok.go
└── yt_dlp_errors.go

internal/nodes/
├── input_parser_node.go
├── env_init_node.go
└── audio_fetch_node.go

internal/graph/
├── context.go
└── subgraphs/audio_fetch_subgraph.go

internal/service/
├── command.go
└── command_redaction.go

pkg/config/
└── config.go

configs/
└── config.yaml.example

scripts/
└── setup_env.sh
```

处理原则：

- 删除或废弃 `douyin_downloader.go` 中委托 YouTube Adapter 的实现。
- 不新增 TikTokDownloader 相关 Python 文件或依赖。
- YouTube Adapter 的能力合并到通用 YTDLPAdapter。
- `PlatformUnknown` 不再等于 YouTube，而是表示尚未 Resolve 的远程资源。

## 11. 错误分类与重试

建议将错误分为：

| 错误类型 | 示例 | 处理方式 |
|---|---|---|
| 网络临时错误 | timeout、连接重置、5xx | 指数退避重试 |
| 限流 | 429 | 延迟后有限重试 |
| Cookie 失效 | Fresh cookies、Douyin 403 | Cookie 刷新策略 |
| 认证不足 | 登录内容、私有视频 | 不重试，提示 Cookie/账号 |
| 地区限制 | geo restriction | 不重试，提示代理配置 |
| DRM | DRM protected | 不重试 |
| 不支持 URL | unsupported URL | 不重试 |
| 下载后处理失败 | ffmpeg 错误 | 尝试完整视频降级或返回错误 |

不得对所有错误统一重试。尤其是 Douyin fresh-cookie 错误，重复使用同一 Cookie 重试不会解决问题，还可能增加风控概率。

## 12. 测试方案

### 12.1 单元测试

- 解析 yt-dlp JSON 为统一 `MediaInfo`。
- extractor key 到平台缓存名的映射。
- 音频命令必须显式包含 `-f bestaudio/best` 或等价的 `-t mp3`，不能只有 `-x`。
- YouTube fixture 存在 audio-only format 时优先选择 audio-only。
- Douyin fixture 不存在完整 audio-only format 时回退 muxed video，并最终生成 MP3。
- Douyin 背景音乐 URL 不得被选为视频转写音轨。
- Douyin file/browser/none 三种参数构建。
- Cookie 参数同时应用于 Resolve、AcquireAudio 和 DownloadVideo。
- Cookie、代理和认证参数日志脱敏。
- fresh-cookie 错误识别。
- 网络错误、认证错误和不支持错误的可重试分类。
- 短链接 URL 映射缓存。
- Local 文件流程回归。

单元测试不访问真实网站，通过假命令执行器和固定 JSON fixture 完成。

### 12.2 在线集成测试

通过环境变量显式开启：

```text
YTDLP_LIVE_TEST=1
```

测试矩阵：

| 平台 | 用例 |
|---|---|
| YouTube | 普通视频、Shorts、播放列表中单条视频；确认只下载 audio-only 流 |
| Douyin | 完整链接、`v.douyin.com` 短链接、browser Cookie、file Cookie；确认下载 muxed video 后提取 MP3 |
| TikTok | 完整链接、`vm`/`vt` 短链接 |
| Bilibili | 普通公开视频 |
| Generic | 一个非内置识别但受 yt-dlp 支持的网站 |
| Local | 本地 MP3、WAV、MP4 |

Douyin 在线测试必须覆盖：

1. 有效 fresh Cookie 成功解析和下载。
2. 不下载媒体即可获得作品 ID、标题、作者和时长等元数据。
3. 生成的 MP3 包含视频完整声音，而不是仅包含背景音乐。
4. 无 Cookie 时返回可理解错误。
5. 失效 Cookie 不进行普通盲重试。
6. browser fallback 配置开启时只切换并重试一次。

### 12.3 回归测试

- `go test ./...` 全部通过。
- YouTube 现有输出路径和文件格式保持兼容。
- ASR 原始文本不因下载器重构改变。
- LLM Markdown 输出规则保持不变。
- 第二次执行同一资源能够命中音频、转写和 Markdown 缓存。

## 13. 验收标准

满足以下条件视为完成：

1. YouTube、Douyin 和 TikTok 均通过统一 YTDLPAdapter 运行。
2. 项目中不存在对 TikTokDownloader 的运行时依赖。
3. Douyin 可配置 `--cookies` 或 `--cookies-from-browser`。
4. Douyin fresh-cookie 错误能够被识别并返回明确操作指引。
5. Cookie 明文不会出现在配置、命令日志、warning 或错误输出中。
6. yt-dlp 返回的真实 extractor 和资源 ID 用于缓存。
7. 解析元数据不会在下载后被重复获取或覆盖。
8. 音频获取显式使用 `bestaudio/best`：YouTube 优先只下载音频流，Douyin 无纯音频流时自动下载视频并提取。
9. Douyin 元数据可在媒体下载前获得，背景音乐地址不会被错误用作 ASR 音轨。
10. `AcquireAudio` 异常失败时可以降级到显式完整视频加 ffmpeg。
11. YouTube、本地文件、ASR 和 LLM 流程通过回归测试。
12. yt-dlp 版本可查询、可锁定、可升级和可回滚。

## 14. 推荐实施顺序

1. 新增配置结构、命令参数脱敏和 YTDLPClient。
2. 将现有 YouTube 行为迁移到通用 YTDLPAdapter，完成回归测试。
3. 新增 ResolveSource 节点并调整缓存键和元数据流转。
4. 接入 Douyin Cookie 策略及 fresh-cookie 错误分类。
5. 接入 TikTok 和 DefaultPolicy。
6. 删除旧 Douyin 委托实现和下载后元数据提取节点。
7. 更新环境安装、示例配置和 README。
8. 执行离线测试与受控在线集成测试。

该顺序先保证 YouTube 行为不变，再逐步扩展 Douyin、TikTok 和其他 yt-dlp 平台，可以降低一次性重构的风险。

## 15. 实施验证记录

验证日期：2026-07-18。

验证链接：`https://v.douyin.com/VGDHxsPns0o`。

验证配置：

```text
DOUYIN_COOKIE_MODE=browser
DOUYIN_COOKIES_FROM_BROWSER=chrome
DOUYIN_BROWSER_PROFILE=Default
```

Resolve 结果：

| 字段 | 结果 |
|---|---|
| extractor | `Douyin` |
| resource ID | `7663344372934587045` |
| 标题 | `人工智能大会开幕 市场AI板块科技相关发力表现` |
| 作者 | `嘉森编股事` |
| 时长 | 25 秒 |
| formats | 24 个 |
| audio-only formats | 0 个 |
| muxed formats | 24 个 |

下载阶段实际选择 `bytevc1_720p_456077-3` MP4，yt-dlp 下载完成后通过 ffmpeg 自动提取 MP3，并使用 `--keep-video` 保留 Douyin MP4，符合 `bestaudio/best` 在 Douyin 无纯音频格式时回退 muxed video 的设计。

产物验证：

```text
音频：data/audio_cache/douyin_7663344372934587045.mp3
元数据：data/audio_cache/douyin_7663344372934587045.metadata.json
转写：data/transcripts/douyin_7663344372934587045.txt
```

- MP3 时长约 25.85 秒，文件大小约 883 KB。
- 保留的 MP4 时长约 25.82 秒，文件大小约 1.47 MB。
- ASR 成功生成非空中文转写。
- 第二次运行命中音频和转写缓存，没有重复下载和转写。
- Resolve 命令参数中的浏览器 Profile 已脱敏。
- yt-dlp 敏感输出不再写入日志尾部，避免 Cookie 和媒体签名 URL 泄露。
- `go test ./...`、`go vet ./...` 和 `git diff --check` 均通过。

本次验证关闭 LLM 分支，避免调用外部付费模型；ASR、LLM 节点及其数据契约未做业务逻辑修改。
