package asr

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strings"

	"video2md/internal/service"
	"video2md/pkg/config"
)

type Request struct {
	AudioPath  string
	ResourceID string
	Platform   string
	Language   string
	OutputPath string
}

type Result struct {
	TextPath string
	Text     string
}

type Adapter interface {
	Transcribe(ctx context.Context, req Request) (Result, error)
}

const (
	ProviderMLX           = "mlx-qwen3-asr"
	ProviderQwen3ASRRS    = "qwen3-asr-rs"
	ProviderFasterWhisper = "faster-whisper"
)

// ResolveProvider validates explicit configuration. Automatic selection is
// deferred until runtime because it is based on the host operating system.
func ResolveProvider(cfg config.Config) (string, error) {
	provider := strings.ToLower(strings.TrimSpace(cfg.ASR.Provider))
	switch provider {
	case "", "auto", ProviderMLX, ProviderQwen3ASRRS, ProviderFasterWhisper:
		return provider, nil
	default:
		return "", fmt.Errorf("unsupported ASR provider %q", cfg.ASR.Provider)
	}
}

func NewAdapter(ctx context.Context, cfg config.Config) (Adapter, error) {
	provider, err := SelectProvider(ctx, cfg)
	if err != nil {
		return nil, err
	}
	switch provider {
	case ProviderMLX:
		return NewQwen3MLX(cfg), nil
	case ProviderQwen3ASRRS:
		return NewQwen3ASRRS(cfg), nil
	case ProviderFasterWhisper:
		return NewFasterWhisper(cfg), nil
	default:
		return nil, fmt.Errorf("unsupported ASR provider %q", provider)
	}
}

// SelectProvider uses an explicitly configured provider when present. In auto
// mode, macOS uses MLX, Linux uses qwen3-asr-rs, and other systems use
// faster-whisper. Model settings configure their selected backend only; they
// do not affect automatic provider selection.
func SelectProvider(ctx context.Context, cfg config.Config) (string, error) {
	provider, err := ResolveProvider(cfg)
	if err != nil {
		return "", err
	}
	if provider != "" && provider != "auto" {
		return provider, nil
	}
	return selectAutoProvider(runtime.GOOS), nil
}

func selectAutoProvider(goos string) string {
	switch goos {
	case "darwin":
		return ProviderMLX
	case "linux":
		return ProviderQwen3ASRRS
	default:
		return ProviderFasterWhisper
	}
}

// CheckRuntime reports a missing ASR dependency before any media is downloaded.
func CheckRuntime(ctx context.Context, cfg config.Config) (string, error) {
	provider, err := SelectProvider(ctx, cfg)
	if err != nil {
		return "", err
	}
	switch provider {
	case ProviderQwen3ASRRS:
		command := strings.TrimSpace(cfg.ASR.Qwen3ASRRSCommand)
		modelDir := strings.TrimSpace(cfg.ASR.Qwen3ASRRSModelDir)
		if command == "" || modelDir == "" {
			return "", fmt.Errorf("ASR provider %s requires command and model directory configuration", provider)
		}
		if _, err := os.Stat(command); err != nil {
			return "", fmt.Errorf("ASR provider %s executable not found at %s; run skills/video2md/scripts/setup_env.sh --non-interactive: %w", provider, command, err)
		}
		if _, err := os.Stat(modelDir); err != nil {
			return "", fmt.Errorf("ASR provider %s model not found at %s; run skills/video2md/scripts/setup_env.sh --non-interactive: %w", provider, modelDir, err)
		}
		return provider, nil
	case ProviderFasterWhisper:
		script := strings.TrimSpace(cfg.ASR.FasterWhisperScript)
		if script == "" {
			return "", fmt.Errorf("ASR provider %s requires asr.faster_whisper_script", provider)
		}
		if _, err := os.Stat(script); err != nil {
			return "", fmt.Errorf("ASR provider %s launcher not found at %s: %w", provider, script, err)
		}
	}

	module := "mlx_qwen3_asr"
	if provider == ProviderFasterWhisper {
		module = "faster_whisper"
	}
	python := service.VenvBinary(cfg.Paths.VenvPath, "python")
	if python == "" {
		python = "python3"
	}
	if err := service.RunCommand(ctx, "", python, "-c", "import "+module); err != nil {
		return "", fmt.Errorf("ASR provider %s is unavailable; run skills/video2md/scripts/setup_env.sh --non-interactive: %w", provider, err)
	}
	return provider, nil
}
