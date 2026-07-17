# Video2MD Eino Workflow Graph

## 主工作流 DAG

主流程采用线性 DAG + 条件分支结构，LLM 优化作为可选分支。

```mermaid
graph TD
    %% 主工作流 DAG
    input_parser[输入解析与平台识别]
    env_init[环境初始化]
    audio_fetch_subgraph[音频获取子图]
    asr_transcribe[ASR 语音转写]
    llm_optimize[LLM 语义优化]
    result_output[结果输出]

    %% 边
    START --> input_parser
    input_parser --> env_init
    env_init --> audio_fetch_subgraph
    audio_fetch_subgraph --> asr_transcribe
    asr_transcribe -->|LLM 启用| llm_optimize
    asr_transcribe -->|LLM 关闭| result_output
    llm_optimize --> result_output
    result_output --> END

    %% 样式
    style input_parser fill:#e1f5fe,stroke:#0288d1
    style env_init fill:#e1f5fe,stroke:#0288d1
    style audio_fetch_subgraph fill:#fff3e0,stroke:#f57c00,stroke-dasharray: 5 5
    style asr_transcribe fill:#e8f5e9,stroke:#388e3c
    style llm_optimize fill:#f3e5f5,stroke:#7b1fa2
    style result_output fill:#e8f5e9,stroke:#388e3c
```

## 多平台音频获取子图

将多平台适配、双模式降级、缓存校验等复杂逻辑封装为独立子图。

```mermaid
graph TD
    %% 音频获取子图
    audio_cache_check[音频缓存校验]
    audio_read_cache_metadata[读取缓存元数据]
    platform_route[平台适配器路由]
    direct_audio_download[模式1: 直接提取音频]
    fallback_video_extract[模式2: 下载完整视频]
    format_audio[统一转MP3格式]
    extract_metadata[提取视频元数据]

    %% 边
    SUB_START --> audio_cache_check
    audio_cache_check -->|缓存命中| audio_read_cache_metadata
    audio_cache_check -->|缓存未命中| platform_route
    audio_read_cache_metadata --> SUB_END
    platform_route --> direct_audio_download
    direct_audio_download -->|成功| format_audio
    direct_audio_download -->|失败| fallback_video_extract
    fallback_video_extract --> format_audio
    format_audio --> extract_metadata
    extract_metadata --> SUB_END

    %% 样式
    style audio_cache_check fill:#fff9c4,stroke:#fbc02d
    style audio_read_cache_metadata fill:#f5f5f5,stroke:#9e9e9e
    style platform_route fill:#e3f2fd,stroke:#1565c0
    style direct_audio_download fill:#e8f5e9,stroke:#388e3c
    style fallback_video_extract fill:#ffebee,stroke:#d32f2f
    style format_audio fill:#e8f5e9,stroke:#388e3c
    style extract_metadata fill:#f3e5f5,stroke:#7b1fa2
```

---

## 节点文件映射

### 主 DAG 节点

| 节点常量 | 节点名称 | 实现文件 | 说明 |
|---|---|---|---|
| `input_parser` | 输入解析与平台识别 | `internal/nodes/input_parser_node.go` | 解析 URL/本地文件，识别 YouTube/Douyin/Local |
| `env_init` | 环境初始化 | `internal/nodes/env_init_node.go` | 检查 Python/ffmpeg，创建 venv，安装依赖 |
| `audio_fetch_subgraph` | 音频获取子图 | `internal/graph/subgraphs/audio_fetch_subgraph.go` | 嵌入子图（见下方） |
| `asr_transcribe` | ASR 语音转写 | `internal/nodes/asr_transcribe_node.go` | Qwen3-ASR 转写音频为文本 |
| `llm_optimize` | LLM 语义优化 | `internal/nodes/llm_optimize_node.go` | OpenAI 兼容接口，Markdown 格式化 |
| `result_output` | 结果输出 | `internal/nodes/result_output_node.go` | 校验输出完整性，记录完成时间 |

### 音频获取子图节点

| 节点常量 | 节点名称 | 实现文件 | 说明 |
|---|---|---|---|
| `audio_cache_check` | 音频缓存校验 | `internal/nodes/audio_fetch_node.go` | 检查本地缓存是否存在 |
| `audio_read_cache_metadata` | 读取缓存元数据 | `internal/nodes/audio_fetch_node.go` | 缓存命中时读取元数据 |
| `platform_route` | 平台适配器路由 | `internal/nodes/audio_fetch_node.go` | 路由到对应平台适配器 |
| `direct_audio_download` | 模式1: 直接提取音频 | `internal/nodes/audio_fetch_node.go` | yt-dlp 直接下载音频流 |
| `fallback_video_extract` | 模式2: 下载完整视频 | `internal/nodes/audio_fetch_node.go` | 模式1失败时下载完整视频 |
| `format_audio` | 统一转MP3格式 | `internal/nodes/audio_fetch_node.go` | ffmpeg 提取/转换音频 |
| `extract_metadata` | 提取视频元数据 | `internal/nodes/audio_fetch_node.go` | 获取标题/时长/语言等信息 |

### 装配层

| 文件 | 职责 |
|---|---|
| `internal/app/workflow.go` | 组装 MainNodes + AudioNodes + SubGraph → 构建完整 Workflow |

---

> 由 `pkg/graphviz/graphviz.go` 支持代码化生成
> 在 GoLand 中打开此 .md 文件可预览 Mermaid 流程图