package asr

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"video2md/internal/service"
	"video2md/pkg/config"
	"video2md/pkg/logger"
)

type Qwen3MLX struct {
	cfg config.Config
}

func NewQwen3MLX(cfg config.Config) *Qwen3MLX {
	return &Qwen3MLX{cfg: cfg}
}

func (a *Qwen3MLX) Transcribe(ctx context.Context, req Request) (Result, error) {
	if req.Language == "" {
		req.Language = a.cfg.ASR.Language
	}
	if req.Language == "" {
		req.Language = "auto"
	}
	if err := os.MkdirAll(filepath.Dir(req.OutputPath), 0o755); err != nil {
		return Result{}, err
	}
	workDir := filepath.Join(a.cfg.Paths.CacheDir, "asr_workspaces", service.PlatformPrefix(req.Platform)+"_"+req.ResourceID)
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		return Result{}, err
	}
	started := time.Now()
	python := service.VenvBinary(a.cfg.Paths.VenvPath, "python")
	if python == "" {
		python = "python"
	}
	args := []string{
		"-m", "mlx_qwen3_asr",
		req.AudioPath,
		"--model", a.cfg.ASR.Model,
		"--language", req.Language,
		"--output-dir", workDir,
		"--output-format", "txt",
	}
	logger.FromContext(ctx).Info("asr transcribe start", map[string]any{
		"audio_path": req.AudioPath,
		"model":      a.cfg.ASR.Model,
		"language":   req.Language,
		"output_dir": workDir,
	})
	if _, err := service.RunCommandStreaming(ctx, "", python, args...); err != nil {
		return Result{}, err
	}

	candidates, err := filepath.Glob(filepath.Join(workDir, "*.txt"))
	if err != nil {
		return Result{}, err
	}
	for _, candidate := range candidates {
		if service.NonEmptyFileExists(candidate) {
			if stat, err := os.Stat(candidate); err == nil && stat.ModTime().Before(started.Add(-time.Second)) {
				continue
			}
			if candidate != req.OutputPath {
				if err := os.Rename(candidate, req.OutputPath); err != nil {
					raw, readErr := os.ReadFile(candidate)
					if readErr != nil {
						return Result{}, err
					}
					if writeErr := os.WriteFile(req.OutputPath, raw, 0o644); writeErr != nil {
						return Result{}, writeErr
					}
				}
			}
			raw, err := os.ReadFile(req.OutputPath)
			if err != nil {
				return Result{}, err
			}
			logger.FromContext(ctx).Info("asr transcribe end", map[string]any{
				"text_path":  req.OutputPath,
				"text_bytes": len(raw),
				"elapsed_ms": time.Since(started).Milliseconds(),
			})
			return Result{TextPath: req.OutputPath, Text: string(raw)}, nil
		}
	}
	return Result{}, fmt.Errorf("ASR completed but transcript file was not found")
}
