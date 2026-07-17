# video2md

基于 Eino Graph 的多平台视频转写工作流。当前实现将 `youtube2text.sh` 的 YouTube 音频下载、Qwen3-ASR 转写、OpenAI 兼容 LLM Markdown 优化流程拆分为 Eino 主 DAG 与音频获取子图。

## 运行

```bash
cp configs/config.yaml.example configs/config.yaml
go run ./cmd/cli -url "https://www.youtube.com/watch?v=VIDEO_ID"
```

也可以通过环境变量覆盖敏感配置：

```bash
export LLM_API_KEY="..."
export LLM_BASE_URL="https://api.example.com/v1"
export LLM_MODEL="DeepSeek-V4-Flash"
go run ./cmd/cli -url "https://youtu.be/VIDEO_ID"
```

输出默认写入：

- 音频缓存：`./data/audio_cache`
- ASR 临时工作目录：`./data/audio_cache/asr_workspaces`
- 原始转写：`./data/transcripts`
- LLM 优化 Markdown：`./data/transcripts`
