package nodes

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"video2md/internal/adapters/downloader"
	"video2md/internal/graph"
	"video2md/internal/service"
)

func ResolveSource(ctx context.Context, in *graph.Context) (*graph.Context, error) {
	out := in.Clone()
	adapter, err := downloader.New(out.Task.Platform, out.Config)
	if err != nil {
		return nil, graph.NonRetryable(err)
	}
	resolved, err := adapter.Resolve(ctx, downloader.Request{
		Source:     out.Task.CanonicalURL,
		Platform:   out.Task.Platform,
		ResourceID: out.Task.ResourceID,
		Language:   out.Config.ASR.Language,
	})
	if err != nil {
		if downloader.IsPermanentError(err) {
			return nil, graph.NonRetryable(err)
		}
		return nil, graph.Retryable(err)
	}
	out.Task.Platform = resolved.Platform
	out.Task.ResourceID = resolved.ResourceID
	out.Task.CanonicalURL = resolved.CanonicalURL
	out.Task.Title = resolved.Metadata.Title
	out.Audio.Metadata = resolved.Metadata
	out.Audio.Language = resolveASRLanguage(out.Config.ASR.Language, resolved.Metadata.Language)
	return out, nil
}

func CheckAudioCache(_ context.Context, in *graph.Context) (*graph.Context, error) {
	out := in.Clone()
	cache := service.NewCacheService(out.Config.Paths.CacheDir, out.Config.Paths.OutputDir)
	out.Audio.AudioPath = cache.AudioPath(string(out.Task.Platform), out.Task.ResourceID)
	out.Audio.CacheHit = service.FileExists(out.Audio.AudioPath)
	adapter, err := downloader.New(out.Task.Platform, out.Config)
	if err == nil && adapter.CacheRequirement(out.Task.Platform) == downloader.CacheWithVideo {
		ext := filepath.Ext(out.Audio.AudioPath)
		companionPath := strings.TrimSuffix(out.Audio.AudioPath, ext) + ".mp4"
		out.Audio.CacheHit = out.Audio.CacheHit && service.FileExists(companionPath)
	}
	return out, nil
}

func ReadAudioCacheMetadata(_ context.Context, in *graph.Context) (*graph.Context, error) {
	out := in.Clone()
	cache := service.NewCacheService(out.Config.Paths.CacheDir, out.Config.Paths.OutputDir)
	meta, err := cache.ReadMetadata(string(out.Task.Platform), out.Task.ResourceID)
	if err == nil {
		out.Audio.Metadata = meta
		out.Audio.Language = meta.Language
	}
	if out.Audio.Language == "" || out.Audio.Language == "auto" {
		out.Audio.Language = out.Config.ASR.Language
	}
	return out, nil
}

func AcquireAudio(ctx context.Context, in *graph.Context) (*graph.Context, error) {
	out := in.Clone()
	adapter, err := downloader.New(out.Task.Platform, out.Config)
	if err != nil {
		return nil, err
	}
	req := downloader.Request{
		Source:     out.Task.CanonicalURL,
		Platform:   out.Task.Platform,
		ResourceID: out.Task.ResourceID,
		TargetPath: out.Audio.AudioPath,
		Language:   out.Config.ASR.Language,
		Metadata:   out.Audio.Metadata,
	}
	result, err := adapter.FetchAudio(ctx, req)
	if err != nil {
		out.Audio.AudioReady = false
		if downloader.IsPermanentError(err) {
			return nil, graph.NonRetryable(err)
		}
		if source := adapter.FallbackSource(req); source != "" {
			out.Audio.IntermediatePath = source
		}
		out.AddWarning("yt-dlp 音频获取失败，准备降级下载完整视频: %v", err)
		return out, nil
	}
	out.Audio.AudioReady = true
	out.Audio.AudioPath = result.AudioPath
	out.Audio.Language = resolveASRLanguage(out.Config.ASR.Language, result.Metadata.Language)
	out.Audio.Metadata = result.Metadata
	return out, nil
}

func DownloadVideoAndExtractAudio(ctx context.Context, in *graph.Context) (*graph.Context, error) {
	out := in.Clone()
	adapter, err := downloader.New(out.Task.Platform, out.Config)
	if err != nil {
		return nil, err
	}
	req := downloader.Request{
		Source:     out.Task.CanonicalURL,
		Platform:   out.Task.Platform,
		ResourceID: out.Task.ResourceID,
		TargetPath: out.Audio.AudioPath,
		Language:   out.Config.ASR.Language,
		Metadata:   out.Audio.Metadata,
	}
	result, err := adapter.FetchVideo(ctx, req)
	if err != nil {
		return nil, graph.Retryable(err)
	}
	out.Audio.IntermediatePath = result.VideoPath
	out.Audio.Language = resolveASRLanguage(out.Config.ASR.Language, result.Metadata.Language)
	out.Audio.Metadata = result.Metadata
	return out, nil
}

func FormatAudioToMP3(ctx context.Context, in *graph.Context) (*graph.Context, error) {
	out := in.Clone()
	if service.FileExists(out.Audio.AudioPath) {
		return out, nil
	}
	if out.Audio.IntermediatePath == "" {
		return nil, fmt.Errorf("missing downloaded media for audio formatting")
	}
	if err := service.ExtractMP3(ctx, out.Audio.IntermediatePath, out.Audio.AudioPath); err != nil {
		return nil, graph.Retryable(err)
	}
	return out, nil
}

func WriteAudioMetadata(_ context.Context, in *graph.Context) (*graph.Context, error) {
	out := in.Clone()
	cache := service.NewCacheService(out.Config.Paths.CacheDir, out.Config.Paths.OutputDir)
	if err := cache.WriteMetadata(string(out.Task.Platform), out.Task.ResourceID, out.Audio.Metadata); err != nil {
		out.AddWarning("写入元数据缓存失败: %v", err)
	}
	return out, nil
}

func resolveASRLanguage(configured string, detected string) string {
	if configured != "" && configured != "auto" {
		return configured
	}
	switch {
	case len(detected) >= 2 && detected[:2] == "zh":
		return "zh"
	case len(detected) >= 2 && detected[:2] == "en":
		return "en"
	case len(detected) >= 2 && detected[:2] == "ja":
		return "ja"
	case len(detected) >= 2 && detected[:2] == "ko":
		return "ko"
	case len(detected) >= 2 && detected[:2] == "fr":
		return "fr"
	case len(detected) >= 2 && detected[:2] == "de":
		return "de"
	case len(detected) >= 2 && detected[:2] == "ru":
		return "ru"
	case len(detected) >= 2 && detected[:2] == "es":
		return "es"
	default:
		return "zh"
	}
}
