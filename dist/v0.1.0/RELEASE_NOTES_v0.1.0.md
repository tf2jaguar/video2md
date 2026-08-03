# v0.1.0 — 多平台视频转写工作流

基于 Eino Graph 的多平台视频转写工具。支持 YouTube、抖音、TikTok、Bilibili 等平台的视频链接，解析后通过 yt-dlp 下载音频、Qwen3-ASR 生成转写、可选 LLM 优化为结构化 Markdown。

## 功能

- **多平台支持**：YouTube、抖音、TikTok、Bilibili 及所有 yt-dlp 支持的公开链接
- **智能降级**：纯音频流优先 → 无纯音频时下载视频并提取音轨 → LLM 失败保留原始转写
- **文件缓存**：音频、转写、元数据均按平台+资源ID缓存，重复运行秒级跳过
- **LLM 优化**：通过 OpenAI 兼容接口将原始转写整理为结构化 Markdown（含分类标签、层级标题、内容总结）
- **Cookie 策略**：支持 browser / file / none 三种模式，适配桌面和容器环境
- **静默安全**：日志脱敏（Cookie、代理、凭据），不泄露签名 URL

## 下载

| 文件 | 平台 |
|---|---|
| `video2md` | macOS Apple Silicon |
| `video2md_darwin_amd64` | macOS Intel |
| `video2md_linux_amd64` | Linux x86_64 |
| `video2md_linux_arm64` | Linux ARM |
| `video2md_windows_amd64.exe` | Windows x86_64 |

## 快速开始

### 方式一：二进制直接使用（适合个人）

```bash
# 1. 安装环境依赖（Python 3.10+、ffmpeg）
bash scripts/setup_env.sh

# 2. 转换视频
./video2md -url "https://www.youtube.com/watch?v=VIDEO_ID"

# 3. 配置 LLM（可选，用于 Markdown 优化）
export LLM_BASE_URL="https://api.example.com/v1"
export LLM_API_KEY="sk-xxx"
./video2md -url "https://youtu.be/VIDEO_ID" -enable-llm=true
```

### 方式二：Skill 方式（适合 Claude Code 等 AI 工具）

```bash
# 进入 Skill 目录，运行安装脚本
cd skills/video2md && bash scripts/setup_env.sh

# AI 工具读取 SKILL.md 后自动执行
bash scripts/run-video2md.sh "<视频 URL 或分享文案>"
```

Skill 是自包含的安装包，包含 `SKILL.md`（AI 用法说明）、`assets/config.yaml`（默认配置）、`scripts/run-video2md.sh`（入口脚本）和 `scripts/setup_env.sh`（环境安装脚本）。给 Claude Code、Cursor 等 AI 工具使用时，直接指向 `skills/video2md/` 目录即可。

## 架构

```
输入 → 输入解析 → 环境初始化 → 音频获取子图 → Qwen3-ASR → LLM 优化 → 输出
```

适配器模式设计：`downloader`（Local + 统一 YTDLP）、`asr`（Qwen3-ASR MLX）、`llm`（OpenAI 兼容，Eino ChatModel）

## 注意事项

- Qwen3-ASR MLX 需要 Apple Silicon macOS，首次运行自动下载 ~1.2GB 模型
- 其他平台可运行但 ASR 需要替换适配器（如 Whisper）
- yt-dlp 的站点支持随平台接口变化，不保证所有链接持续可用
- 不处理 DRM、付费、私有内容