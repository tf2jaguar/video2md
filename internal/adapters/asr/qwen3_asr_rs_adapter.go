package asr

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"video2md/internal/service"
	"video2md/pkg/config"
	"video2md/pkg/logger"
)

type Qwen3ASRRS struct {
	cfg config.Config
}

func NewQwen3ASRRS(cfg config.Config) *Qwen3ASRRS {
	return &Qwen3ASRRS{cfg: cfg}
}

func (a *Qwen3ASRRS) Transcribe(ctx context.Context, req Request) (Result, error) {
	if err := os.MkdirAll(filepath.Dir(req.OutputPath), 0o755); err != nil {
		return Result{}, err
	}
	command := strings.TrimSpace(a.cfg.ASR.Qwen3ASRRSCommand)
	modelDir := strings.TrimSpace(a.cfg.ASR.Qwen3ASRRSModelDir)
	if command == "" || modelDir == "" {
		return Result{}, fmt.Errorf("qwen3-asr-rs command or model directory is not configured")
	}
	args := []string{modelDir, req.AudioPath}
	if language := qwen3ASRRSLanguage(req.Language); language != "" {
		args = append(args, language)
	}
	started := time.Now()
	logger.FromContext(ctx).Info("asr transcribe start", map[string]any{
		"provider":   ProviderQwen3ASRRS,
		"audio_path": req.AudioPath,
		"model_dir":  modelDir,
		"language":   req.Language,
	})
	output, err := service.CommandOutput(ctx, "", command, args...)
	if err != nil {
		return Result{}, err
	}
	text, err := qwen3ASRRSText(output)
	if err != nil {
		return Result{}, err
	}
	if err := os.WriteFile(req.OutputPath, []byte(text+"\n"), 0o644); err != nil {
		return Result{}, err
	}
	logger.FromContext(ctx).Info("asr transcribe end", map[string]any{
		"text_path":  req.OutputPath,
		"text_bytes": len(text),
		"elapsed_ms": time.Since(started).Milliseconds(),
	})
	return Result{TextPath: req.OutputPath, Text: text + "\n"}, nil
}

func qwen3ASRRSLanguage(language string) string {
	switch strings.ToLower(strings.TrimSpace(language)) {
	case "", "auto":
		return ""
	case "zh", "zh-cn", "zh-hans", "chinese":
		return "chinese"
	case "en", "en-us", "english":
		return "english"
	default:
		return language
	}
}

func qwen3ASRRSText(output string) (string, error) {
	for _, line := range strings.Split(output, "\n") {
		if text, ok := strings.CutPrefix(strings.TrimSpace(line), "Text:"); ok {
			if text = strings.TrimSpace(text); text != "" {
				return text, nil
			}
		}
	}
	return "", fmt.Errorf("qwen3-asr-rs completed without a non-empty Text: line")
}
