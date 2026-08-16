package nodes

import (
	"context"

	"video2md/internal/adapters/llm"
	"video2md/internal/graph"
	"video2md/internal/service"
	"video2md/pkg/logger"
)

func OptimizeWithLLM(ctx context.Context, in *graph.Context) (*graph.Context, error) {
	out := in.Clone()
	cache := service.NewCacheService(out.Config.Paths.CacheDir, out.Config.Paths.OutputDir)
	platform := string(out.Task.Platform)
	if cachedPath := cache.CachedOptimizedPath(platform, out.Task.ResourceID); cachedPath != "" {
		out.Optimization.MarkdownPath = cachedPath
		out.Optimization.CacheHit = true
		return out, nil
	}

	out.Optimization.MarkdownPath = cache.OptimizedPath(platform, out.Task.ResourceID, out.Config.LLM.ProcessedSuffix)
	if service.NonEmptyFileExists(out.Optimization.MarkdownPath) {
		out.Optimization.CacheHit = true
		finalPath, err := cache.FinalizeOptimizedMarkdown(platform, out.Task.ResourceID, out.Optimization.MarkdownPath)
		temporaryPath := out.Optimization.MarkdownPath
		out.Optimization.MarkdownPath = finalPath
		if err != nil {
			addFinalizeWarning(out, temporaryPath, finalPath, err)
		}
		return out, nil
	}

	adapter := llm.NewOpenAICompatible(out.Config)
	result, err := adapter.Optimize(ctx, llm.Request{
		TranscriptPath: out.Transcription.TextPath,
		OutputPath:     out.Optimization.MarkdownPath,
	})
	if err != nil {
		logger.FromContext(ctx).Error("llm optimization failed, skipping markdown output", map[string]any{
			"error": err.Error(),
		})
		out.AddWarning("LLM 优化失败，已降级保留原始转写: %v", err)
		out.Optimization.MarkdownPath = ""
		return out, nil
	}
	finalPath, finalizeErr := cache.FinalizeOptimizedMarkdown(platform, out.Task.ResourceID, result.MarkdownPath)
	out.Optimization.MarkdownPath = finalPath
	if finalizeErr != nil {
		addFinalizeWarning(out, result.MarkdownPath, finalPath, finalizeErr)
	}
	return out, nil
}

func addFinalizeWarning(out *graph.Context, temporaryPath, finalPath string, err error) {
	if finalPath == temporaryPath {
		out.AddWarning("LLM 优化文件按标题重命名失败，已保留默认文件名: %v", err)
		return
	}
	out.AddWarning("LLM 优化文件已按标题重命名，但缓存索引写入失败: %v", err)
}
