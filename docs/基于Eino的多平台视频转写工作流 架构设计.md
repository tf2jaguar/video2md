# 基于 Eino 的多平台视频转写工作流架构设计

## 1. 文档定位

本文是 `video2md` 当前实现的架构主文档，覆盖工作流、运行时行为、产物缓存和运维边界。

### 1.1 当前边界

当前项目是面向本机单任务的 Go CLI：Eino Graph 负责确定性 DAG 编排、条件分支、节点重试和回调日志；远程媒体由 yt-dlp 统一解析与下载，Qwen3-ASR 生成原始转写，LLM 优化为可选步骤。

Eino 在当前项目中的实际价值是：

- 强类型工作流上下文；
- 主图与音频获取子图；
- 缓存命中、下载降级、LLM 启用等条件分支；
- 可重试/不可重试错误包装；
- Eino callback 驱动的 TraceID、节点开始/结束/错误日志。

当前没有以下能力：HTTP API、任务队列、数据库状态持久化、跨进程断点续跑、流式输出、多租户、鉴权和分布式调度。进程退出后，工作流上下文及节点状态不会保留；本地文件缓存只能让后续重跑跳过已有产物。

## 2. 分层与代码映射

```mermaid
flowchart TB
    CLI[CLI: cmd/cli] --> APP[装配层: internal/app]
    APP --> GRAPH[Eino Graph: internal/graph]
    GRAPH --> NODES[业务节点: internal/nodes]
    NODES --> ADAPTERS[适配器: internal/adapters]
    NODES --> SERVICES[领域服务: internal/service]
    ADAPTERS --> SERVICES
    NODES --> CONFIG[配置与日志: pkg/config, pkg/logger]

    ADAPTERS --> YTDLP[yt-dlp + ffmpeg]
    ADAPTERS --> ASR[ASR provider: MLX, qwen3-asr-rs, or faster-whisper]
    ADAPTERS --> LLM[OpenAI-compatible API]
    SERVICES --> FILES[本地文件缓存与输出目录]
```

| 层次 | 当前实现 | 职责 |
|---|---|---|
| 入口 | `cmd/cli/main.go` | 接收 URL、分享文本或本地文件，加载配置并执行工作流，打印产物路径与 warning。 |
| 开发调试 | `cmd/eino-dev/main.go` | 本地 Eino Dev 调试入口，编译并注册主图。 |
| 装配 | `internal/app/workflow.go` | 装配主图节点和音频获取子图。 |
| 编排 | `internal/graph` | 定义强类型 `Context`、主 DAG、子图、分支与节点级重试。 |
| 节点 | `internal/nodes` | 解析输入、初始化环境、音频获取、ASR、LLM 优化、结果校验。 |
| 适配器 | `internal/adapters` | 本地媒体、yt-dlp、平台选择的 ASR 后端、OpenAI-compatible LLM 的实现。 |
| 服务与基础能力 | `internal/service`、`pkg` | 文件缓存、命令执行与脱敏、ffmpeg、元数据、配置、日志、重试。 |

工作流使用 `graph.Context` 在节点间传递任务、音频、转写、优化结果和 warning。节点返回新的上下文副本，编排逻辑集中在 `internal/graph`，但个别节点仍按自身职责决定可重试或不可重试错误。

## 3. 主工作流

`internal/graph/workflow.go` 中的真实节点与边如下。`llm_optimize` 是否执行由 `llm.enabled` 决定。


主图节点顺序如下：

1. 输入解析：识别本地文件、YouTube、抖音、TikTok、Bilibili 或未知 yt-dlp 资源；分享文案只提取第一个 URL。
2. 环境初始化：创建输出和缓存目录，检查 Python、虚拟环境和选定的 ASR 模块；依赖由 Skill 安装脚本预装。
3. 音频获取子图：解析真实资源、检查缓存、获取音频或完整视频，并统一得到 MP3 与元数据。
4. ASR：按优先级选择 MLX、qwen3-asr-rs 或显式配置的 faster-whisper 生成文本，已有非空转写文件则跳过。
5. LLM 优化：仅在 `llm.enabled=true` 时执行；失败时保留原始转写并记为 warning。
6. 输出：校验转写产物存在并记录完成时间。


```mermaid
flowchart TD
    START([START]) --> input_parser[input_parser\n输入解析]
    input_parser --> env_init[env_init\n环境初始化]
    env_init --> audio_fetch_subgraph[audio_fetch_subgraph\n音频获取子图]
    audio_fetch_subgraph --> asr_transcribe[asr_transcribe\nQwen3-ASR 转写]
    asr_transcribe --> llm_enabled{llm.enabled?}
    llm_enabled -->|是| llm_optimize[llm_optimize\nMarkdown 优化]
    llm_enabled -->|否| result_output[result_output\n结果校验]
    llm_optimize --> result_output
    result_output --> END([END])

    style input_parser fill:#e1f5fe,stroke:#0288d1
    style env_init fill:#e1f5fe,stroke:#0288d1
    style audio_fetch_subgraph fill:#fff3e0,stroke:#f57c00,stroke-dasharray: 5 5
    style asr_transcribe fill:#e8f5e9,stroke:#388e3c
    style llm_optimize fill:#f3e5f5,stroke:#7b1fa2
    style result_output fill:#e8f5e9,stroke:#388e3c
```

### 3.1 重试与降级

- 所有图节点均由 `retryNode` 包装；最多执行 `1 + download.retry_times` 次，当前退避为按尝试次数递增的秒数。
- 只有 `graph.Retryable` 标记的错误进入节点级重试。Cookie 失效、认证不足、DRM、地区限制和不支持链接等永久性错误不会盲目重试。
- LLM 优化失败不会中断主链路：记录 warning，保留原始转写并正常输出。
- 音频获取失败且不是永久性错误时，子图会进入完整视频下载加 ffmpeg 提取的降级路径。

## 4. 音频获取子图

`internal/graph/subgraphs/audio_fetch_subgraph.go` 的真实拓扑如下。`resolve_source` 在缓存检查之前运行，因此短链接和规范链接可使用 yt-dlp 返回的真实平台与资源 ID 形成同一缓存键。

```mermaid
flowchart TD
    SUB_START([START]) --> resolve_source[resolve_source\n解析链接与元数据]
    resolve_source --> audio_cache_check[audio_cache_check\n检查音频缓存]
    audio_cache_check --> cache_hit{Audio.CacheHit?}
    cache_hit -->|命中| audio_read_cache_metadata[audio_read_cache_metadata\n读取缓存元数据]
    audio_read_cache_metadata --> SUB_END([END])
    cache_hit -->|未命中| acquire_audio[acquire_audio\nyt-dlp 获取音频]
    acquire_audio --> audio_ready{Audio.AudioReady?}
    audio_ready -->|是| format_audio[format_audio\n确保 MP3]
    audio_ready -->|否| fallback_video_extract[fallback_video_extract\n下载视频并提取]
    fallback_video_extract --> format_audio
    format_audio --> write_metadata[write_metadata\n写入元数据缓存]
    write_metadata --> SUB_END

    style resolve_source fill:#e3f2fd,stroke:#1565c0
    style audio_cache_check fill:#fff9c4,stroke:#fbc02d
    style audio_read_cache_metadata fill:#f5f5f5,stroke:#9e9e9e
    style acquire_audio fill:#e8f5e9,stroke:#388e3c
    style fallback_video_extract fill:#ffebee,stroke:#d32f2f
    style format_audio fill:#e8f5e9,stroke:#388e3c
    style write_metadata fill:#f3e5f5,stroke:#7b1fa2
```

远程资源的实际平台、资源 ID、标题、作者、时长、语言和规范 URL 均由 `resolve_source` 一次取得；下载器在适配器内部选择平台参数，`write_metadata` 只负责落盘缓存。

### 4.1 输入与解析

- `input_parser` 从分享文本提取第一个 HTTP/HTTPS URL，或识别本地音视频文件。
- 本地文件选择 `Local` 适配器；所有其他远程资源选择通用 `YTDLP` 适配器，而不是按平台使用独立下载器。
- `resolve_source` 对远程资源执行 yt-dlp 的 JSON 探测，更新实际 `extractor` 对应的平台、资源 ID、规范 URL 和元数据。本地输入则由本地适配器生成相应信息。
- 缓存路径以 `platform + resourceID` 构造。当前没有 URL 映射缓存，因此同一短链接的重复运行仍会先执行 Resolve；这属于可选优化，不是已实现能力。

## 5. 统一 yt-dlp 下载策略

`internal/adapters/downloader/yt_dlp_adapter.go` 是远程平台的统一实现。YouTube、Douyin、TikTok、Bilibili 及其他 yt-dlp 支持的公开链接共用 `Resolve`、`FetchAudio` 与 `FetchVideo` 三个接口方法；没有专用 Douyin、YouTube 或 TikTok 下载器。

### 5.1 Resolve

远程 Resolve 使用等价于下列的 yt-dlp 参数：

```bash
python -m yt_dlp --dump-single-json --skip-download --quiet --no-warnings "VIDEO_URL"
```

下载器会从 JSON 中读取 `id`、标题、作者/频道、时长、语言、规范 URL、`extractor` 与 `extractor_key`。实际平台以 extractor 结果优先判定，资源 ID 缺失时才使用来源 URL 的稳定 ID。

### 5.2 音频优先与视频降级

正常音频获取显式使用：

```bash
python -m yt_dlp -f "bestaudio/best" -x --audio-format mp3 --audio-quality 0 "VIDEO_URL"
```

- `bestaudio` 优先取得纯音频流；YouTube 常见的 Opus/M4A 音频通常只会下载音频。
- 不存在纯音频流时，`best` 回退到含音轨的合并媒体，yt-dlp 随后通过 ffmpeg 提取 MP3。Douyin 普通视频通常走该分支。
- 正常路径异常失败且非永久错误时，执行 `FetchVideo`，显式选择 `bestvideo*+bestaudio/best`，再由 `format_audio` 使用 ffmpeg 提取 MP3。
- 本地输入不会经过 yt-dlp 的远程解析，必要时由 ffmpeg 转为 MP3。

本地 MP3 可直接进入缓存；本地 MP4、WAV 等媒体由 `Local` 适配器提供源文件，并在需要时进入公共 ffmpeg 提取路径。

Douyin 的正常音频获取会额外使用 `--keep-video --force-overwrites`。因此其缓存命中要求同一资源的 MP3 和 MP4 同时存在；背景音乐元数据不能代替完整视频音轨作为 ASR 输入。

## 6. Cookie、代理与日志安全

### 6.1 Cookie 策略

配置提供 `none`、`file` 与 `browser` 三种模式，当前对 Douyin、TikTok 和默认策略分别配置：

- `browser`：从本机浏览器读取当前 Cookie，适合 macOS 本地 CLI。
- `file`：使用 Netscape 格式 Cookie 文件，适合容器、服务器和 CI；文件应由外部流程更新且权限收紧。
- `none`：不提供 Cookie，仅适用于可匿名访问的内容。

同一策略会应用于 Resolve、正常音频获取和完整视频降级下载，以避免解析与下载会话不一致。Douyin fresh-cookie 错误被识别为永久错误；浏览器模式会有限重读并重试，文件模式不会对同一失效文件做无意义重试。代理、Referer 和 `--impersonate` 等参数由下载器策略统一注入。浏览器模拟发生 TLS/OpenSSL 兼容问题时，下载器会移除 `--impersonate` 后重试一次。

### 6.2 脱敏与限制

命令执行采用 `internal/service/command_redaction.go` 脱敏 Cookie、代理、账号和密码类参数；日志只记录可诊断摘要，不能记录 Cookie 明文、带认证信息的代理 URL 或签名媒体 URL。Resolve 的原始 JSON 不会写入日志尾部。配置中应只保存 Cookie 文件路径，敏感值优先通过环境变量注入，且不得提交到 Git。

项目不尝试绕过 DRM、付费内容、账号权限、验证码或地区限制。yt-dlp 对站点的支持会随平台接口与风控变化，不能承诺所有链接持续可用。

## 7. ASR、LLM 与输出

### 7.1 ASR

`asr_transcribe` 按 `asr.provider` 选择 ASR 适配器。自动模式会优先探测可用的 Qwen3-ASR MLX 模块，再使用 Skill 内的 `qwen3-asr-rs` CLI 和 Qwen3-ASR 0.6B 本地模型；用户显式设置 faster-whisper 后才选用其 Python launcher。三个后端都会归一写入相同的转写缓存路径。

### 7.2 LLM 与 Markdown 产物

`llm_optimize` 调用 OpenAI-compatible `/chat/completions`，产出自由格式 Markdown，不使用 JSON Schema。当前 Prompt 要求保留核心事实，仅清理无效口语、补充分层标题和分类标签，并以“内容总结”收尾；它不适合作为需要结构化字段校验、证据关联或模型版本化的中间结果。

临时 Markdown 会从第一个一级标题生成安全文件名，并写入优化结果索引；下次运行优先通过索引命中已完成的优化产物。LLM 调用失败时只记录 warning，保留原始转写并继续输出。

该设计适合视频文本整理，不适合直接用于事实性分析或投资相关结论：

- 没有 JSON Schema、字段校验或模型响应版本；
- 没有证据 ID、置信度、审核状态或分析输入快照；
- LLM 失败按 warning 降级，适合“有原始转写可交付”的视频场景，不适合“分析结果必须完整”的任务。

### 7.3 缓存与结果

`result_output` 仅校验转写文件路径存在并写入完成时间；CLI 负责展示最终路径和 warning。缓存以平台简写和资源 ID 为键，包含 MP3、必要时的 MP4、元数据 JSON、转写 TXT、优化 Markdown 及优化结果索引。缓存不是工作流检查点，不能恢复内存中的节点状态。

这种文件缓存适合单机视频素材，不是任务状态持久化或跨进程恢复机制。

## 8. 运行时依赖与发布建议

当前 `env_init` 只检查 Python、ffmpeg、虚拟环境和已选择的 ASR 后端。安装脚本会在 Skill 目录创建虚拟环境，并按需安装 MLX/faster-whisper，或下载带 libtorch 的 `qwen3-asr-rs` Linux 发行物和 Qwen3-ASR 0.6B 模型。Linux 缺少后端时会在下载媒体前直接给出安装命令。

生产或团队环境建议：

1. 在镜像构建或发布阶段预装 Python、ffmpeg/ffprobe、yt-dlp、ASR 依赖和 JavaScript Runtime，并关闭运行时自动安装。
2. 将 yt-dlp 固定为经过受控在线回归验证的版本；升级由独立发布步骤完成，并保留上一可用版本以便回滚。当前配置未提供 `release_channel` 或版本锁定字段。
3. 对 YouTube 准备 yt-dlp-ejs 与受支持的 JavaScript Runtime，例如 Deno；缺少时当前实现仅发出 warning，不会阻断所有任务。
4. 以环境变量注入 LLM API Key、Cookie 路径和代理等敏感配置。

配置还支持 `LLM_API_KEY`、`LLM_BASE_URL`、`LLM_MODEL`、`YTDLP_PROXY` 及平台 Cookie 相关环境变量覆盖。不得在可提交配置、普通日志或文档中写入 API Key、Cookie、签名 URL 或完整转写原文；已有明文凭据应轮换后改由环境变量或密钥管理系统注入。

## 9. 测试与验收

现有仓库包含下载器、音频节点、缓存、配置与命令脱敏的 Go 单元测试。推荐分两层维护测试：

- 离线单元测试：使用固定 yt-dlp JSON 和命令执行器替身，覆盖 extractor 映射、`bestaudio/best` 参数、Cookie 参数传播、fresh-cookie 分类、脱敏、缓存和本地文件流程。
- 受控在线集成测试：仅通过显式环境开关执行，覆盖 YouTube、Douyin、TikTok、Bilibili、短链接和本地媒体。在线测试应检查媒体可用性与产物完整性，不应在普通单测中依赖外部站点。

验收重点是：远程资源通过统一 YTDLP 适配器运行；Resolve 在缓存之前获得真实 ID；正常路径显式选择 `bestaudio/best`；Cookie/代理参数全阶段一致且日志脱敏；LLM 失败仍保留原始转写；重复运行能够复用文件缓存。

当前没有指标系统、追踪后端、告警、任务状态表或统一错误码；节点重试共用 `download.retry_times`，ASR 与 LLM 没有独立重试策略；也缺少真实外部服务集成测试。当前已通过 Eino callback 记录组件开始、结束、错误和耗时，并在命令日志记录命令名、脱敏参数、耗时、输出长度及必要的错误尾部。

### 9.1 历史验证记录

曾以浏览器 Cookie 模式验证一个 Douyin 短链接：Resolve 返回 `Douyin` extractor 与资源 ID，未发现完整 audio-only 格式；yt-dlp 回退下载包含 AAC 音轨的 MP4，随后成功提取 MP3、生成元数据和中文转写，二次运行命中音频与转写缓存。该记录是当时环境下的验证结果，不构成当前或未来对 Douyin 可用性的保证。

## 10. 后续演进边界

以下事项是建议，不应误读为当前已经实现：

| 方向 | 建议 |
|---|---|
| URL 映射缓存 | 保存短链接到 `extractor + resourceID + canonicalURL` 的映射，减少重复 Resolve。 |
| 服务化 | 新增 API、鉴权、任务队列、持久化任务状态、并发限流和可观测指标。 |
| 可恢复执行 | 在任务数据库或对象存储中保存阶段状态与产物引用，不能仅依赖本地文件缓存。 |
| 版本治理 | 增加 yt-dlp 版本查询、锁定、升级、回滚和多平台回归流水线。 |
| 多平台策略 | 根据在线验证逐步扩展平台参数策略，但仍保持 yt-dlp 统一适配器，不重复实现各站点协议。 |

## 11. 真实目录概览

```text
cmd/
  cli/main.go                 CLI 入口
  eino-dev/main.go            Eino 开发入口
internal/
  app/workflow.go             工作流装配
  graph/                      Context、主图、类型与音频子图
  nodes/                      各阶段业务节点
  adapters/
    downloader/               Local 与统一 YTDLP 适配器
    asr/                      MLX、qwen3-asr-rs 与 faster-whisper ASR 适配器
    llm/                      OpenAI-compatible 适配器
  service/                    缓存、命令、脱敏、ffmpeg、文件与元数据
pkg/
  config/ logger/ retry/      配置、日志、重试等公共能力
configs/config.yaml.example   配置示例
```
