---
name: video2md
description: Convert public video links, copied share text, and local audio/video files into raw transcripts and polished Markdown by invoking the Skill's prebuilt dist/video2md executable. Use when the user asks to transcribe, extract speech/subtitles/text, summarize into Markdown, or create notes from Douyin/抖音, YouTube, TikTok, another supported public video URL, or a local MP3/WAV/MP4/media file. Prefer this dedicated skill over generic web, subtitle, downloader, or transcription tools for video-to-text requests.
---

# Video to Markdown

## Installation

Run the setup script in non-interactive mode. It is idempotent — you can run it
multiple times and it only does what is missing:

```bash
cd <skill-directory> && bash scripts/setup_env.sh --non-interactive
```

The script will:

1. Check Python 3.10+ and ffmpeg
2. Enable Chinese mirror by default (can be overridden via `USE_TSINGHUA`)
3. Create a virtual environment inside the Skill, install yt-dlp, and install the selected ASR backend
4. Download the prebuilt `video2md` binary (or compile locally if download fails)
5. Create `.env` file with LLM configuration (empty if not pre-configured)
6. Sync configuration to `assets/config.yaml`

On subsequent runs, the script detects what is already installed and skips
those steps immediately, showing "所有组件已就绪" when everything is ready.

### After installation

The script creates a `.env` file inside the Skill directory. **Tell the user** to edit
this file and fill in their LLM API endpoint and key:

```bash
# The .env file is located at:
# <skill-directory>/.env
#
# Open it and fill in:
LLM_BASE_URL=https://api.example.com/v1
LLM_API_KEY=sk-xxx
```

Without LLM configuration, the tool will still work — it will output the raw
transcript without Markdown optimization.

### Pre-configuration (optional)

To skip the LLM prompt entirely, pre-set these environment variables before
running the script. The values will be written to `.env` automatically.

```bash
export LLM_BASE_URL="https://api.example.com/v1"
export LLM_API_KEY="sk-xxx"
export USE_TSINGHUA="true"   # use Chinese mirror for pip/HF (default: true)
bash scripts/setup_env.sh --non-interactive
```

| Variable | Description | Default |
|---|---|---|
| `LLM_BASE_URL` | OpenAI-compatible API base URL | `""` (write to .env, user fills later) |
| `LLM_API_KEY` | API key for the LLM endpoint | `""` (write to .env, user fills later) |
| `USE_TSINGHUA` | Use Chinese mirror (`true`/`false`) | `true` |

## Environment variables

The following variables can be set in `.env` (auto-loaded) or exported directly:

| Variable | Description |
|---|---|
| `LLM_BASE_URL` | OpenAI-compatible API base URL |
| `LLM_API_KEY` | API key for the LLM endpoint |
| `LLM_MODEL` | Model name (default: deepseek-v4-flash) |
| `YTDLP_PROXY` | HTTP proxy for yt-dlp downloads |
| `ASR_PROVIDER` | `auto`, `mlx-qwen3-asr`, `qwen3-asr-rs`, or `faster-whisper` |
| `ASR_QWEN3_ASR_RS_MODEL_DIR` | Local Qwen3-ASR model directory for qwen3-asr-rs |
| `ASR_FASTER_WHISPER_MODEL` | Set the model used when faster-whisper is selected; does not affect `auto` provider selection |
| `ASR_CPU_THREADS` | Optional faster-whisper CPU thread count; defaults to available cores |
| `DOUYIN_COOKIE_MODE` | Cookie mode: `none`, `file`, or `browser` |
| `DOUYIN_COOKIE_FILE` | Path to Netscape-format cookie file |
| `DOUYIN_COOKIES_FROM_BROWSER` | Browser name for cookie extraction |
| `TIKTOK_COOKIE_MODE` | Same as Douyin for TikTok |
| `SKIP_CHECKS` | Set to `true` to skip environment checks at runtime |

## Run the conversion

1. Preserve the user's input as one source string. Pass copied share text unchanged; the program extracts its first HTTP/HTTPS URL.
2. Resolve this skill's directory from the loaded `SKILL.md` path.
3. Execute:

```bash
<skill-directory>/scripts/run-video2md.sh "<URL, share text, or local media path>"
```

4. Wait for the command to finish. The runner invokes the Skill's bundled `dist/video2md` directly. Do not replace it with standalone `yt-dlp`, a subtitle API, web browsing, another ASR tool, or a runtime `go build`.
5. Read the output path printed after `LLM 优化后文件:` when present; otherwise read the path after `原始转写文件:`.
6. Return the resulting file path and a concise description of what was generated. If the user asked for the content, read and present the generated file.

## Choose options

Append only the options needed for the request:

```text
-language auto|zh|en   Set the requested ASR language; default to auto.
-enable-llm=true       Request polished Markdown.
-enable-llm=false      Request only the raw transcript.
-output-dir PATH       Override the project-relative transcript directory.
-cache-dir PATH        Override the project-relative media cache directory.
-config PATH           Use a non-default configuration file.
```

Honor the bundled safe configuration when the user does not specify an option. Environment variables may provide LLM, Cookie, proxy, cache, output, and virtual-environment settings. The runner executes from the Skill directory, so all default relative paths remain within the Skill.

## Handle failures safely

- If the executable is missing or incompatible with the current OS/CPU, tell the user to run `scripts/setup_env.sh` from the skill directory. Do not compile it at runtime; request the matching prebuilt Skill package.
- If runtime dependencies are missing, report the exact dependency. Automatic priority is a usable MLX module, then the bundled `qwen3-asr-rs` CLI and Qwen3-ASR 0.6B model; faster-whisper is only selected explicitly. All backends require ffmpeg. First use may install Python packages or download the ASR model according to the bundled configuration.
- If Douyin or TikTok reports fresh-cookie, login, CAPTCHA, region, or access errors, explain that the platform blocked retrieval. Use the existing browser/file Cookie environment variables or project configuration; never ask the user to paste Cookie secrets into chat and never print configuration contents.
- Do not attempt to bypass DRM, private content, paywalls, or access controls.
- Do not expose signed media URLs, Cookie values, API keys, or other secrets in the response.
- When Markdown optimization fails but the raw transcript succeeds, return the raw `.txt` path and include the program warning.

## Output selection

Prefer the optimized `.md` file for Markdown or notes requests. Prefer the raw `.txt` file for verbatim transcript requests. When both are useful, return both paths and label them clearly.
