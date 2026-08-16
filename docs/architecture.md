# video2md 项目架构（architecture.md）

> 由仓库 README/源码与 QwenPaw 实际操作经验（2026-08-02 ~ 08-16）整理，2026-08-16 合并原 project-structure.md。仓库自带更接近作者的架构设计文档见 `docs/基于Eino的多平台视频转写工作流 架构设计.md`，本文侧重「可运行事实 + AI 部署视角」。

---

## 1. 项目定位

本地**单任务**视频转写 CLI：输入公开视频链接 / 分享文案 / 本地音视频 → 输出原始转写 `.txt` + 可选 LLM 精修 Markdown `.md`。

- 语言/框架：Go，使用 **cloudwego/eino** 图编排（Graph）；LLM 走 OpenAI 兼容接口。
- 运行时形态：编译后的单二进制 `dist/video2md`（Linux amd64，约 25MB），仓库根目录运行。
- 不绕过 DRM、付费内容、私有内容、登录限制或验证码。

## 2. 核心工作流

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
              ASR 转写 (auto 后端)
             |
             v
       LLM 启用？-- 是 --> Markdown 整理
             | 否                 |
             +--------------------+
```

## 3. 关键组件

| 组件 | 说明 |
|---|---|
| `internal/nodes/llm_optimize_node.go` | LLM 优化节点：先查 `CachedOptimizedPath` 命中直接返回；调完 `FinalizeOptimizedMarkdown` 按标题重命名，失败降级保留原文 |
| `internal/adapters/llm/openai_compatible_adapter.go` | eino 框架 OpenAI 兼容接口，2 次重试 + 退避，记录 token 用量 |
| yt-dlp | 多平台媒体下载（YouTube/抖音/B站等），**非 dev 版本**（dev 版包结构不完整，见 pitfall ①） |
| ASR 后端（`asr.provider: auto`） | 按平台选择：macOS→MLX、Linux→qwen3-asr-rs（Qwen3-ASR 0.6B）、其他→faster-whisper；显式 `ASR_PROVIDER` 可强制指定 |
| sense-nova / sensenova API | LLM 端点（`https://token.sensenova.cn/v1`），OpenAI 兼容 |

## 4. 部署形态（setup_env.sh 幂等准备）

仓库根目录初始化产物：

- `dist/video2md` — 主二进制
- `configs/config.yaml` — 主配置
- `.env` — 密钥/端点配置（LLM_BASE_URL、LLM_API_KEY、USE_TSINGHUA、USE_HF_MIRROR）
- `.video2md_venv/` — Python 虚拟环境（yt-dlp、faster-whisper）
- `qwen3_asr_rs/` — Linux ASR 自动后端（qwen3-asr-rs CPU 发行物 + Qwen3-ASR 0.6B 模型）
- `data/` — 运行产物

> 2026-08-16 已删除 `skills/video2md/` 旧技能打包目录（Go 代码与根脚本均无引用，legacy）。

## 5. 目录结构

```
video2md/
├── README.md                  # 项目说明（标准入口：仓库根目录 dist/video2md）
├── memory.md                  # AI 记忆：全局约束/操作约定/长期指令
├── go.mod / go.sum            # Go 模块
├── cmd/                       # 主程序入口
├── internal/                  # 核心实现（节点、适配器）
│   ├── nodes/llm_optimize_node.go
│   └── adapters/llm/openai_compatible_adapter.go
├── pkg/                       # 公共包（含 config）
├── configs/
│   └── config.yaml            # 主配置（download.yt_dlp.proxy、douyin.cookies.mode）
├── .env                       # 密钥/端点（LLM_BASE_URL、LLM_API_KEY、镜像源）
├── dist/
│   ├── video2md               # 主二进制（Linux amd64，约 25MB）
│   └── v0.1.0/ v0.2.0/        # 历史版本目录
├── scripts/
│   ├── setup_env.sh           # 幂等初始化（dist、configs、.env、venv、qwen3_asr_rs、data）
│   ├── build_release.sh       # 发布构建
│   └── transcribe_faster_whisper.py  # ASR 转写辅助脚本
├── data/                      # 运行产物
│   ├── audio_cache/           # 下载的音频缓存 .mp3
│   ├── transcripts/           # 转写输出（原始 .txt + LLM 优化 .md）
│   └── logs/                  # 运行日志（完成标记 === VIDEO2MD_DONE ===）
├── qwen3_asr_rs/              # Linux ASR 自动后端（qwen3-asr-rs CPU 发行物）
├── .video2md_venv/            # Python 虚拟环境（yt-dlp、faster-whisper）
└── docs/
    ├── architecture.md        # 本文档
    ├── pitfall/               # 踩坑知识库
    │   ├── README.md          # 索引说明
    │   └── pitfall.md         # 全部踩坑（统一格式）
    ├── snapshot/              # 仓库自带历史快照（code-review、优化方案、youtube2text.sh 等）
    └── 基于Eino的多平台视频转写工作流 架构设计.md  # 仓库自带架构设计
```

## 6. 配置项

| 配置 | 位置 | 说明 |
|---|---|---|
| LLM 端点/密钥/镜像源 | `.env` | LLM_BASE_URL、LLM_API_KEY、USE_TSINGHUA、USE_HF_MIRROR |
| yt-dlp 代理 | `configs/config.yaml` 的 `download.yt_dlp.proxy` | 必须 `http://127.0.0.1:7890`，为空则走原生出口触发 bot 检测（pitfall ②/⑤） |
| 抖音 Cookie 模式 | `configs/config.yaml` 的 `douyin.cookies.mode: file` | 指向 `media/wechat_d0820e34_www.douyin.com_cookies.txt` |

## 7. 产物路径约定

| 产物 | 路径 | 说明 |
|---|---|---|
| 原始转写 | `data/transcripts/ytb_<id>.txt` | ASR 原始输出 |
| LLM 优化总结 | `data/transcripts/ytb_<id>_<标题>.md` | 最终产物 |
| 音频缓存 | `data/audio_cache/ytb_<id>.mp3` | 可复用 |
| 运行日志 | `data/logs/video2md_<时间戳>.log` | 末尾写 `=== VIDEO2MD_DONE ===` 标记完成 |

> 降级路径（bot 检测）产物路径必须与常规一致，否则下游（微信 send_file、日志完成标记检测）找不到文件。

## 8. 平台约束

- **ASR 后端按 `asr.provider` 自动选择**：macOS 用 MLX（`mlx-qwen3-asr`，仅 Apple Silicon M1-M4），Linux x86_64 用 qwen3-asr-rs + Qwen3-ASR 0.6B 本地模型，其他系统用 faster-whisper；显式设置 `ASR_PROVIDER` / `asr.provider` 可强制指定后端（如 Linux 上 `ASR_PROVIDER=faster-whisper`）。
- 本机 4GB 内存、无 swap：安装大包易被系统 kill（OOM），setup_env 需重试或分批安装（pitfall ⑧）。

## 9. 阶段耗时参考（供预估）

| 阶段 | 参考耗时 |
|---|---|
| 视频解析 & 下载 | ~3s |
| 音频下载 | ~22s |
| 语音转写（faster-whisper 实测） | ~3m25s（约 10 分钟视频） |
| LLM 优化 | ~24s |
| **典型总耗时** | ~4m ~ 5m（曾见 4'17"、4'44" 案例；异常链路如 bot 降级可达 25 分钟） |

## 10. 关联文档

- `memory.md` — AI 操作约定与全局规则
- `docs/pitfall/pitfall.md` — 全部踩坑
- `docs/基于Eino的多平台视频转写工作流 架构设计.md` — 仓库自带架构设计
- `docs/snapshot/` — 历史设计快照（优化方案、yt-dlp 方案、代码审查报告等）