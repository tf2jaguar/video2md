package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/cloudwego/eino/compose"

	"video2md/internal/app"
	"video2md/internal/graph"
	"video2md/pkg/config"
	"video2md/pkg/logger"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	pre := flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
	pre.SetOutput(io.Discard)
	preConfig := pre.String("config", "configs/config.yaml", "配置文件路径")
	_ = pre.Parse(os.Args[1:])

	cfg, err := config.Load(*preConfig)
	if err != nil {
		return err
	}

	fs := flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	configPath := fs.String("config", *preConfig, "配置文件路径")
	source := fs.String("url", "", "视频 URL 或本地音频/视频文件")
	language := fs.String("language", cfg.ASR.Language, "转写语言，例如 auto、zh、en")
	enableLLM := fs.Bool("enable-llm", cfg.LLM.Enabled, "是否启用 LLM Markdown 优化")
	outputDir := fs.String("output-dir", cfg.Paths.OutputDir, "转写结果输出目录")
	cacheDir := fs.String("cache-dir", cfg.Paths.CacheDir, "音频和中间文件缓存目录")
	if err := fs.Parse(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	if *configPath != *preConfig {
		cfg, err = config.Load(*configPath)
		if err != nil {
			return err
		}
	}

	cfg.ASR.Language = strings.TrimSpace(*language)
	cfg.LLM.Enabled = *enableLLM
	cfg.Paths.OutputDir = strings.TrimSpace(*outputDir)
	cfg.Paths.CacheDir = strings.TrimSpace(*cacheDir)

	inputSource := strings.TrimSpace(*source)
	if inputSource == "" && fs.NArg() > 0 {
		inputSource = strings.TrimSpace(fs.Arg(0))
	}
	if inputSource == "" {
		return fmt.Errorf("missing video URL or local file; use -url or pass it as the first argument")
	}

	wf, err := app.BuildWorkflow()
	if err != nil {
		return err
	}

	in := &graph.Context{
		TraceID: graph.NewTraceID(),
		Input: graph.Input{
			Source: inputSource,
		},
		Config: cfg,
	}

	out, err := wf.Invoke(context.Background(), in, compose.WithCallbacks(logger.NewEinoCallback(in.TraceID)))
	if err != nil {
		return err
	}

	fmt.Println()
	fmt.Println("全部任务执行完成")
	fmt.Printf("- TraceID: %s\n", out.TraceID)
	fmt.Printf("- 音频缓存文件: %s\n", out.Audio.AudioPath)
	fmt.Printf("- 原始转写文件: %s\n", out.Transcription.TextPath)
	if out.Optimization.MarkdownPath != "" {
		fmt.Printf("- LLM 优化后文件: %s\n", out.Optimization.MarkdownPath)
	}
	if len(out.Warnings) > 0 {
		fmt.Println("- 警告:")
		for _, warning := range out.Warnings {
			fmt.Printf("  - %s\n", warning)
		}
	}

	return nil
}
