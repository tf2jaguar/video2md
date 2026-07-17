package nodes

import (
	"context"

	"video2md/internal/adapters/llm"
	"video2md/internal/graph"
	"video2md/internal/service"
)

func OptimizeWithLLM(ctx context.Context, in *graph.Context) (*graph.Context, error) {
	out := in.Clone()
	cache := service.NewCacheService(out.Config.Paths.CacheDir, out.Config.Paths.OutputDir)
	out.Optimization.MarkdownPath = cache.OptimizedPath(string(out.Task.Platform), out.Task.ResourceID, out.Config.LLM.ProcessedSuffix)
	if service.NonEmptyFileExists(out.Optimization.MarkdownPath) {
		out.Optimization.CacheHit = true
		return out, nil
	}

	adapter := llm.NewOpenAICompatible(out.Config)
	result, err := adapter.Optimize(ctx, llm.Request{
		TranscriptPath: out.Transcription.TextPath,
		OutputPath:     out.Optimization.MarkdownPath,
	})
	if err != nil {
		out.AddWarning("LLM 优化失败，已降级保留原始转写: %v", err)
		out.Optimization.MarkdownPath = ""
		return out, nil
	}
	out.Optimization.MarkdownPath = result.MarkdownPath
	return out, nil
}
