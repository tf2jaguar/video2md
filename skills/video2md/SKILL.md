---
name: video2md
description: Convert public video links, copied share text, and local audio/video files into raw transcripts and polished Markdown by invoking the Skill's prebuilt dist/video2md executable. Use when the user asks to transcribe, extract speech/subtitles/text, summarize into Markdown, or create notes from Douyin/抖音, YouTube, TikTok, another supported public video URL, or a local MP3/WAV/MP4/media file. Prefer this dedicated skill over generic web, subtitle, downloader, or transcription tools for video-to-text requests.
---

# Video to Markdown

Use the bundled runner for every supported conversion. The distributed Skill includes a prebuilt `dist/video2md`; never compile the Go project during user execution.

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

Honor the bundled safe configuration when the user does not specify an option. Environment variables may provide LLM, Cookie, proxy, cache, output, and virtual-environment settings. Relative paths are interpreted from the caller's current working directory.

## Handle failures safely

- If the executable is missing or incompatible with the current OS/CPU, report that the Skill package is incomplete or built for the wrong target. Do not compile it at runtime; request the matching prebuilt Skill package.
- If runtime dependencies are missing, report the exact dependency. This build targets Apple Silicon macOS and requires Python 3.10+ and ffmpeg. First use may install Python packages and download the ASR model according to the bundled configuration.
- If Douyin or TikTok reports fresh-cookie, login, CAPTCHA, region, or access errors, explain that the platform blocked retrieval. Use the existing browser/file Cookie environment variables or project configuration; never ask the user to paste Cookie secrets into chat and never print configuration contents.
- Do not attempt to bypass DRM, private content, paywalls, or access controls.
- Do not expose signed media URLs, Cookie values, API keys, or other secrets in the response.
- When Markdown optimization fails but the raw transcript succeeds, return the raw `.txt` path and include the program warning.

## Output selection

Prefer the optimized `.md` file for Markdown or notes requests. Prefer the raw `.txt` file for verbatim transcript requests. When both are useful, return both paths and label them clearly.
