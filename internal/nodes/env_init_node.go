package nodes

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"video2md/internal/graph"
	"video2md/internal/service"
)

func InitEnvironment(ctx context.Context, in *graph.Context) (*graph.Context, error) {
	out := in.Clone()

	if out.Config.Env.SkipChecks {
		return out, nil
	}

	if runtime.GOARCH != "arm64" {
		out.AddWarning("当前架构为 %s，Qwen3-ASR MLX 在 Apple Silicon 上性能最佳", runtime.GOARCH)
	}
	if runtime.GOARCH == "arm64" {
		os.Setenv("PATH", "/opt/homebrew/bin:"+os.Getenv("PATH"))
	}
	if out.Config.Env.UseHFMirror {
		os.Setenv("HF_ENDPOINT", out.Config.Env.HFEndpoint)
	}

	if err := os.MkdirAll(out.Config.Paths.OutputDir, 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(out.Config.Paths.CacheDir, 0o755); err != nil {
		return nil, err
	}

	if err := service.CheckPythonVersion(ctx, "python3"); err != nil {
		return nil, err
	}

	if _, err := exec.LookPath("ffmpeg"); err != nil {
		out.AddWarning("ffmpeg 未找到，请通过 scripts/setup_env.sh 安装或手动安装: brew install ffmpeg")
	}

	if _, err := exec.LookPath("yt-dlp"); err != nil && out.Task.Platform != graph.PlatformLocal {
		out.AddWarning("yt-dlp 不在 PATH 中，将优先尝试虚拟环境内的 yt-dlp")
	}

	if strings.TrimSpace(out.Config.Paths.VenvPath) != "" {
		if _, err := os.Stat(out.Config.Paths.VenvPath); os.IsNotExist(err) {
			out.AddWarning("Python 虚拟环境 %s 不存在，请先运行 scripts/setup_env.sh", out.Config.Paths.VenvPath)
		} else {
			python := service.VenvBinary(out.Config.Paths.VenvPath, "python")
			if python == "" {
				out.AddWarning("Python 虚拟环境 %s 不完整，请重新运行 scripts/setup_env.sh", out.Config.Paths.VenvPath)
			}
		}
	}
	if _, err := exec.LookPath("deno"); err != nil && out.Task.Platform == graph.PlatformYouTube {
		out.AddWarning("未找到 Deno；最新 yt-dlp 完整 YouTube 支持建议安装 Deno 或其他受支持的 JavaScript Runtime")
	}

	return out, nil
}