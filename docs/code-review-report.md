# 代码审查报告：video2md 项目一致性检查

> 审查日期：2026-07-14
> 审查范围：当前工作目录代码与 `youtube2text.sh` 功能、`基于 Eino 的多平台视频转写工作流 架构设计.md` 架构规范的一致性

---

## 一、总体结论

代码可以编译通过，基本功能骨架完整，**主 DAG 拓扑与架构设计完全一致**，`youtube2text.sh` **所有功能点均已覆盖**。但在 **Eino 范式遵循深度、可观测性、工程完整性** 三个维度存在明显差距。

---

## 二、与 `youtube2text.sh` 功能覆盖矩阵

| youtube2text.sh 步骤 | Eino Graph 对应节点 | 状态 |
|---|---|---|
| 1. 系统环境检查（ARM架构、Python版本） | `env_init_node.go` | ✅ |
| 2. 安装 Homebrew + ffmpeg | `env_init_node.go` (auto_install) | ✅ |
| 3. 创建虚拟环境 + pip 依赖 | `env_init_node.go` (venv + pip install) | ✅ |
| 4. 下载音频（缓存跳过） | `audio_fetch_subgraph.go` (cache check) | ✅ |
| 4a. yt-dlp 语言检测 | `audio_fetch_node.go:resolveASRLanguage` | ✅ |
| 4b. HF 国内镜像支持 | `env_init_node.go` set HF_ENDPOINT | ✅ |
| 5. Qwen3-ASR 语音转写 | `asr_transcribe_node.go` | ✅ |
| 5a. ASR 缓存跳过 | `asr_transcribe_node.go` (NonEmptyFileExists) | ✅ |
| 6. LLM 语义优化 | `llm_optimize_node.go` | ✅ |
| 6a. LLM 缓存跳过 | `llm_optimize_node.go` (NonEmptyFileExists) | ✅ |
| 6b. LLM 降级（失败不中断主流程） | `llm_optimize_node.go` (addWarning, return nil) | ✅ |
| 7. 结果输出与完成提示 | `result_output_node.go` + CLI print | ✅ |

**结论：功能覆盖完整。**

---

## 三、与架构设计 DAG 拓扑一致性

### 3.1 核心业务主 DAG

| 架构 DAG 节点 | 代码实现（`graph/workflow.go`） | 状态 |
|---|---|---|
| START → 输入解析与平台识别节点 | `START → NodeInputParser` | ✅ |
| → 环境初始化节点 | `NodeInputParser → NodeEnvInit` | ✅ |
| → 多平台音频获取子图 | `NodeEnvInit → NodeAudioFetch (SubGraph)` | ✅ |
| → ASR 语音转写节点 | `NodeAudioFetch → NodeASR` | ✅ |
| → 条件分支：是否启用LLM优化 | `AddBranch(ASR → LLM / Output)` | ✅ |
| → LLM 语义优化节点 | `NodeLLMOptimize → NodeResultOutput` | ✅ |
| → 结果输出节点 → END | `NodeResultOutput → END` | ✅ |

**主 DAG 完全匹配架构设计** ✅

### 3.2 关键子图：多平台音频获取子图

| 架构子图节点 | 代码实现（`subgraphs/audio_fetch_subgraph.go`） | 状态 |
|---|---|---|
| 音频缓存校验 | `CheckAudioCache` | ✅ |
| 命中 → 读取缓存元数据 | `ReadAudioCacheMetadata → END` | ✅ |
| 未命中 → 平台适配器路由 | `RoutePlatformAdapter → DirectAudio` | ✅ |
| 模式1：直接提取纯音频流 | `DownloadDirectAudio` | ✅ |
| 模式1成功 → 统一转MP3 | `DirectAudioOK → FormatAudioToMP3` | ✅ |
| 模式1失败 → 模式2下载完整视频 | `!DirectAudioOK → DownloadVideoAndExtractAudio` | ✅ |
| FFmpeg 剥离音轨 | `FormatAudioToMP3` | ✅ |
| 提取视频元数据 | `ExtractVideoMetadata → END` | ✅ |

**子图完全匹配架构设计** ✅

---

## 四、严重问题（必须修复）

### 🔴 4.1 `internal/workflow/context.go` 位置违反架构约定

**架构原文**（目录结构部分）：

> `internal/graph/context.go` — 工作流全局上下文结构体 强类型定义 节点间数据传递唯一载体

**实际情况**：
- `internal/graph/context.go` **仅是一行类型别名**，将 `workflow.Context` 重导出为 `graph.WorkflowContext`
- 真正的 `Context` 结构体定义在独立包 `internal/workflow/context.go` 中
- `internal/workflow/` 是一个架构未定义的独立包

**影响**：
- `graph` 包和 `nodes` 包都依赖 `workflow` 包，而非 `graph` 包
- 所有节点 import `video2md/internal/workflow` 而非 `video2md/internal/graph`，破坏了「graph 是工作流定义唯一入口」的约定
- 架构目录结构无此独立包，后续开发者会困惑

**建议**：将 `internal/workflow/context.go` 合并到 `internal/graph/context.go`，删除 `internal/workflow/` 目录。

---

### 🔴 4.2 未遵循 Eino 原生错误类型体系

**架构原文**（3.1.4 错误规范化原则）：

> 节点错误严格区分「可重试错误」与「不可重试错误」，通过 Eino 原生的错误类型体系返回，交由 Graph 引擎统一执行重试、降级、中断策略。节点内部不私自处理重试、不私自吞掉错误，保障全链路错误处理的一致性。

**实际情况**：
- 当前代码 **所有节点均返回普通 `error`**，未使用任何 Eino 错误类型
- Eino 的 Graph 引擎无法判断哪些错误可以自动重试
- `pkg/retry/retry.go` 文件存在但 **未被任何代码引用**
- 也未使用 Eino 的 `compose.WithGraphRetryPolicy()` 配置重试策略

**影响**：
- 网络抖动导致的下载失败、ASR 调用超时等可重试错误不会被自动重试
- 需要重试时每个节点只能自己实现，违反架构原则

**建议**：
- 引入 Eino 的 `compose.ErrRetryable` / `compose.ErrNonRetryable` 错误类型
- 在 `graph/workflow.go` 中通过 `compose.WithGraphRetryPolicy()` 配置全局重试策略
- 明确区分：网络类错误 → 可重试；配置错误/文件不存在 → 不可重试

---

### 🔴 4.3 无可观测性基础设施

**架构原文**（3.2.2 可观测性先行）：

> 每个节点内置日志埋点、耗时统计、状态上报，全链路 TraceID 透传。关键操作（下载、转写、LLM 调用）必须记录入参、出参、错误详情，支持按任务 ID 全链路排查问题。

**实际情况**：
- `pkg/logger/logger.go` 只是基础 `log.Logger`，没有任何结构化日志能力
- Logger 不支持 TraceID 绑定
- 各节点中 **几乎没有任何日志输出**
- 关键操作（下载、转写、LLM 调用）**未记录入参、出参和耗时**

**影响**：
- 生产环境出问题时完全无法排查
- 无法按 TraceID 追踪单次任务的全链路执行情况
- 无法定位是哪个节点耗时最长

**建议**：
- Logger 应支持 `WithTraceID(traceID)` 模式，返回带 traceID 的 logger 实例
- 在 `graph/workflow.go` 的 `BuildWorkflow()` 中注入 logger 到 context
- 各节点关键操作埋点：入参 → 开始执行 → 耗时 → 结果/错误
- 参考 Eino 的 `callbacks` 机制，使用 `compose.WithGraphCallbacks()` 实现全局埋点

---

## 五、中等问题（建议修复）

### 🟡 5.1 空目录问题

架构指定的以下目录当前全部为空文件：

| 目录 | 架构要求 | 现状 |
|---|---|---|
| `scripts/` | 辅助脚本：环境初始化、依赖安装、批量执行 | ❌ 空 |
| `docs/` | 设计文档、使用手册、最佳实践 | ❌ 空（本文件写入后解决） |
| `test/` | 集成测试、Mock 数据 | ❌ 空 |

### 🟡 5.2 ASR 输出文件定位逻辑脆弱

**文件**：`internal/adapters/asr/qwen3_mlx_adapter.go:48-73`

**问题**：通过 4 个候选路径逐一尝试找到 ASR 输出：

```go
candidates := []string{
    filepath.Join(a.cfg.Paths.CacheDir, req.Platform+"_"+req.ResourceID+".txt"),
    filepath.Join(a.cfg.Paths.CacheDir, req.ResourceID+".txt"),
    filepath.Join(a.cfg.Paths.CacheDir, filepath.Base(req.AudioPath)+".txt"),
    req.AudioPath + ".txt",
}
```

**影响**：
- mlx_qwen3_asr 的输出命名规则未明确约定，一旦输出命名变化就会找不到文件
- 违反架构 **3.3.4 资源路径标准化** 原则

**建议**：约束 ASR adapter 和 CacheService 的命名完全一致，或使用 `--output-dir` 输出后用 glob 搜索新生成的 `.txt` 文件。

### 🟡 5.3 `pkg/retry` 完全未使用

**架构原文**（3.2.4 全链路幂等设计）：

> 结合三级缓存机制与 Eino 节点状态持久化能力，任务中断后重跑自动跳过已成功节点，从失败点继续执行。

**实际情况**：`pkg/retry/retry.go` 文件存在但被零引用。Eino 本身的 `compose.WithGraphRetryPolicy()` 配合错误类型也未使用。

### 🟡 5.4 Local 平台适配器降级逻辑不完整

**文件**：`internal/adapters/downloader/youtube_downloader.go:90-108`

**问题**：`Local.FetchAudio()` 对非 mp3 文件返回 error 但未设置中间路径，而子图 `audio_fetch_subgraph.go` 的 fallback 分支期望 `Audio.IntermediatePath` 非空：

```go
func (d *Local) FetchAudio(ctx context.Context, req Request) (AudioResult, error) {
    // 非 mp3 文件...
    return AudioResult{}, fmt.Errorf("local source requires ffmpeg extraction from %s", tmp)
}
```

此时 `AudioResult` 为空，子图后续的 `FormatAudioToMP3` 拿到空的 `IntermediatePath` 会直接报错。

### 🟡 5.5 架构提到的 `douyin_downloader.go` 未实现

架构目录结构列出了 `douyin_downloader.go`，但实际代码中不存在。虽然 `youtube2text.sh` 也只支持 YouTube，但架构明确设计了多平台扩展。

---

## 六、轻微问题 / 建议优化

| 编号 | 问题 | 说明 | 建议 |
|---|---|---|---|
| 6.1 | 节点无流式输出 | 架构 **3.1.5** 预留了流式能力扩展，当前未实现 | 后续扩展实时转写进度、流式 LLM 输出时使用 Eino 原生 Stream 机制 |
| 6.2 | `Clone()` 方法完整拷贝 Config | 每个节点 `Clone()` 整个 Context，包含完整 Config 结构体，高频节点有性能开销 | 考虑使用指针共享 Config，仅深拷贝可变字段 |
| 6.3 | 缓存服务与节点职责边界模糊 | `TranscribeASR` 和 `OptimizeWithLLM` 内部直接调用了 `CacheService` 的路径计算方法和文件检查 | 应将缓存检查统一抽象到基础设施层，节点只关心业务逻辑 |
| 6.4 | `in.Clone()` 在条件分支中的无用开销 | 部分节点（如 `RoutePlatformAdapter`）clone 后仅做校验，无状态变更 | 对于只读校验节点，可直接返回 `in, nil` |

---

## 七、综合评分

| 维度 | 评分 | 说明 |
|---|---|---|
| 架构 DAG 一致性 | ⭐⭐⭐⭐⭐ | 主图+子图拓扑与架构设计完全一致 |
| 功能覆盖 (vs sh) | ⭐⭐⭐⭐⭐ | youtube2text.sh 所有功能均已覆盖 |
| Eino 范式遵循 | ⭐⭐⭐ | 未使用 Eino 错误类型、未使用 Graph 重试/状态持久化 |
| 可观测性 | ⭐ | 无结构化日志、无 TraceID 透传、无通用 callback 埋点 |
| 工程完整性 | ⭐⭐⭐⭐ | 3个空目录、无测试、无使用文档 |
| 可扩展性 | ⭐⭐⭐ | 适配器接口化，但缺 douyin 实现 |

---

## 八、优先修复建议

按重要性排序：

1. **Error 类型 + 重试策略** — 引入 Eino 的 retryable/non-retryable error，配合 `compose.WithGraphRetryPolicy()`
2. **Context 包位置** — 合并 `internal/workflow/` 到 `internal/graph/`
3. **Logger + TraceID 透传** — 结构化日志，全链路透传 TraceID，使用 Eino callbacks 机制
4. **测试** — 至少节点单元测试 + 子图集成测试
5. **ASR 输出路径规范化** — 减少候选探测，统一命名规范
6. **Local 平台适配器降级修复** — 确保非 mp3 本地文件也能正确 fallback