# v0.2.0 - 跨平台 ASR 与发布构建

此版本扩展了 v0.1.0 之后引入的 Linux 视频转 Markdown 工作流，按操作系统
确定自动 ASR 后端，并将项目开发环境与内置 Skill 环境彻底分离。

## 主要变更

- **确定性的 ASR 自动选择**：macOS 使用 `mlx-qwen3-asr`，Linux 使用
  `qwen3-asr-rs`，其他操作系统使用 `faster-whisper`。
- **显式指定后端**：可通过 `ASR_PROVIDER` 设置 `mlx-qwen3-asr`、
  `qwen3-asr-rs` 或 `faster-whisper`，覆盖自动选择。
- **faster-whisper 默认参数**：预设 `base` 模型、启动脚本、`int8` 计算类型
  和 CPU 线程配置。
- **Linux 本地 ASR 支持**：Linux 自动模式下，安装脚本会安装 qwen3-asr-rs CLI、
  Qwen3-ASR 0.6B 模型及 tokenizer。
- **独立的安装目录**：`scripts/setup_env.sh` 现在在仓库根目录安装项目 CLI
  环境；Skill 安装器继续只管理 `skills/video2md/` 内的环境。
- **发布构建脚本**：`scripts/build_release.sh <tag>` 一次构建 macOS x64/ARM64、
  Linux x64/ARM64 和 Windows x64 共五个发布产物。

## 发布资产

| 文件 | 平台 |
| --- | --- |
| `video2md_darwin_amd64` | macOS Intel |
| `video2md_darwin_arm64` | macOS Apple Silicon |
| `video2md_linux_amd64` | Linux x86_64 |
| `video2md_linux_arm64` | Linux ARM64 |
| `video2md_windows_amd64.exe` | Windows x86_64 |

## 升级说明

- `ASR_FASTER_WHISPER_MODEL` 现在只用于设置 faster-whisper 的模型；在
  `ASR_PROVIDER=auto` 时不再影响后端选择。需要强制使用 faster-whisper 时，
  请设置 `ASR_PROVIDER=faster-whisper`。
- 使用项目根目录 CLI 时，请重新执行
  `bash scripts/setup_env.sh --non-interactive`。它会在项目根目录独立创建
  `.env`、`.video2md_venv/`、`qwen3_asr_rs/`、`dist/video2md` 及
  `configs/config.yaml`。
- 使用 `bash scripts/build_release.sh v0.2.0` 可重新生成发布资产。

## 验证

- Go 测试：`go test ./...`
- 发布构建：在 `dist/v0.2.0/` 下生成并验证五个交叉编译产物。
