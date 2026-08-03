package asr

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"video2md/internal/service"
	"video2md/pkg/config"
	"video2md/pkg/logger"
)

type FasterWhisper struct {
	cfg config.Config
}

func NewFasterWhisper(cfg config.Config) *FasterWhisper {
	return &FasterWhisper{cfg: cfg}
}

func (a *FasterWhisper) Transcribe(ctx context.Context, req Request) (Result, error) {
	if err := os.MkdirAll(filepath.Dir(req.OutputPath), 0o755); err != nil {
		return Result{}, err
	}
	script := strings.TrimSpace(a.cfg.ASR.FasterWhisperScript)
	if script == "" {
		return Result{}, fmt.Errorf("faster-whisper launcher is not configured")
	}
	if _, err := os.Stat(script); err != nil {
		return Result{}, fmt.Errorf("faster-whisper launcher not found at %s: %w", script, err)
	}
	model := strings.TrimSpace(a.cfg.ASR.FasterWhisperModel)
	if model == "" {
		model = "base"
	}
	computeType := strings.TrimSpace(a.cfg.ASR.FasterWhisperComputeType)
	if computeType == "" {
		computeType = "int8"
	}
	args := []string{
		script,
		"--audio", req.AudioPath,
		"--model", model,
		"--compute-type", computeType,
		"--output", req.OutputPath,
	}
	if req.Language != "" && req.Language != "auto" {
		args = append(args, "--language", req.Language)
	}
	if a.cfg.ASR.CPUThreads > 0 {
		args = append(args, "--cpu-threads", strconv.Itoa(a.cfg.ASR.CPUThreads))
	}
	python := service.VenvBinary(a.cfg.Paths.VenvPath, "python")
	if python == "" {
		python = "python3"
	}
	started := time.Now()
	logger.FromContext(ctx).Info("asr transcribe start", map[string]any{
		"provider":     ProviderFasterWhisper,
		"audio_path":   req.AudioPath,
		"model":        model,
		"compute_type": computeType,
		"language":     req.Language,
		"output_path":  req.OutputPath,
	})
	if _, err := service.RunCommandStreaming(ctx, "", python, args...); err != nil {
		return Result{}, err
	}
	if !service.NonEmptyFileExists(req.OutputPath) {
		return Result{}, fmt.Errorf("faster-whisper completed but transcript file was not found at %s", req.OutputPath)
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
