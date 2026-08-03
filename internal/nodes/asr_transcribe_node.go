package nodes

import (
	"context"
	"os"

	"video2md/internal/adapters/asr"
	"video2md/internal/graph"
	"video2md/internal/service"
)

func TranscribeASR(ctx context.Context, in *graph.Context) (*graph.Context, error) {
	out := in.Clone()
	cache := service.NewCacheService(out.Config.Paths.CacheDir, out.Config.Paths.OutputDir)
	out.Transcription.TextPath = cache.TranscriptPath(string(out.Task.Platform), out.Task.ResourceID)
	if service.NonEmptyFileExists(out.Transcription.TextPath) {
		raw, err := os.ReadFile(out.Transcription.TextPath)
		if err != nil {
			return nil, err
		}
		out.Transcription.CacheHit = true
		out.Transcription.Text = string(raw)
		return out, nil
	}

	adapter, err := asr.NewAdapter(ctx, out.Config)
	if err != nil {
		return nil, err
	}
	result, err := adapter.Transcribe(ctx, asr.Request{
		AudioPath:  out.Audio.AudioPath,
		ResourceID: out.Task.ResourceID,
		Platform:   string(out.Task.Platform),
		Language:   out.Audio.Language,
		OutputPath: out.Transcription.TextPath,
	})
	if err != nil {
		return nil, graph.Retryable(err)
	}
	out.Transcription.TextPath = result.TextPath
	out.Transcription.Text = result.Text
	return out, nil
}
