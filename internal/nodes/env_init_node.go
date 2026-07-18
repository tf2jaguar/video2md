package nodes

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"video2md/internal/graph"
	"video2md/internal/service"
)

func InitEnvironment(ctx context.Context, in *graph.Context) (*graph.Context, error) {
	out := in.Clone()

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
		if !out.Config.Env.AutoInstall {
			return nil, fmt.Errorf("ffmpeg not found; install it or set env.auto_install=true")
		}
		if err := installWithBrew(ctx, "ffmpeg"); err != nil {
			return nil, err
		}
	}

	if _, err := exec.LookPath("yt-dlp"); err != nil && out.Task.Platform != graph.PlatformLocal {
		out.AddWarning("yt-dlp 不在 PATH 中，将优先尝试虚拟环境内的 yt-dlp")
	}

	if strings.TrimSpace(out.Config.Paths.VenvPath) != "" {
		if _, err := os.Stat(out.Config.Paths.VenvPath); os.IsNotExist(err) {
			if err := service.RunCommand(ctx, "", "python3", "-m", "venv", out.Config.Paths.VenvPath); err != nil {
				return nil, err
			}
		}
		python := service.VenvBinary(out.Config.Paths.VenvPath, "python")
		if python == "" {
			return nil, fmt.Errorf("invalid Python virtual environment at %s: Python executable not found", out.Config.Paths.VenvPath)
		}
		if out.Config.Env.AutoInstallPythonPackages {
			if err := service.RunCommand(ctx, "", python, "-m", "pip", "install", "--upgrade", "pip", "-q"); err != nil {
				return nil, err
			}
			if err := service.RunCommand(ctx, "", python, "-m", "pip", "install", "--pre", "yt-dlp[default,curl-cffi]", "mlx-qwen3-asr", "httpx[socks]", "-q"); err != nil {
				return nil, err
			}
		}
	}
	if _, err := exec.LookPath("deno"); err != nil && out.Task.Platform == graph.PlatformYouTube {
		out.AddWarning("未找到 Deno；最新 yt-dlp 完整 YouTube 支持建议安装 Deno 或其他受支持的 JavaScript Runtime")
	}

	return out, nil
}

func installWithBrew(ctx context.Context, pkg string) error {
	if _, err := exec.LookPath("brew"); err != nil {
		return fmt.Errorf("brew not found; install Homebrew and %s, or disable auto install", pkg)
	}
	return service.RunCommand(ctx, "", "brew", "install", pkg, "-q")
}
