package nodes

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"video2md/internal/graph"
	"video2md/internal/service"
)

var (
	youtubeWatchRE = regexp.MustCompile(`[?&]v=([a-zA-Z0-9_-]+)`)
	youtubeShortRE = regexp.MustCompile(`youtu\.be/([a-zA-Z0-9_-]+)`)
)

func MainNodeSet() graph.MainNodes {
	return graph.MainNodes{
		ParseInput:      ParseInput,
		InitEnvironment: InitEnvironment,
		TranscribeASR:   TranscribeASR,
		OptimizeWithLLM: OptimizeWithLLM,
		OutputResult:    OutputResult,
	}
}

func AudioNodeSet() graph.AudioNodes {
	return graph.AudioNodes{
		CheckAudioCache:         CheckAudioCache,
		ReadAudioCacheMetadata:  ReadAudioCacheMetadata,
		RoutePlatformAdapter:    RoutePlatformAdapter,
		DownloadDirectAudio:     DownloadDirectAudio,
		DownloadVideoAndExtract: DownloadVideoAndExtractAudio,
		FormatAudioToMP3:        FormatAudioToMP3,
		ExtractVideoMetadata:    ExtractVideoMetadata,
	}
}

func ParseInput(_ context.Context, in *graph.Context) (*graph.Context, error) {
	out := in.Clone()
	source := normalizeInputSource(out.Input.Source)
	if source == "" {
		return nil, fmt.Errorf("input source is empty")
	}
	out.Input.Source = source

	if stat, err := os.Stat(source); err == nil && !stat.IsDir() {
		id, err := service.FileSHA256(source)
		if err != nil {
			return nil, err
		}
		out.Task.Platform = graph.PlatformLocal
		out.Task.ResourceID = id[:16]
		out.Task.CanonicalURL = source
		out.Task.Title = strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))
		return out, nil
	}

	parsed, err := url.Parse(source)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("unsupported input source: %s", source)
	}

	host := strings.ToLower(parsed.Host)
	switch {
	case strings.Contains(host, "youtube.com") || strings.Contains(host, "youtu.be"):
		id := extractYouTubeID(source)
		if id == "" {
			return nil, fmt.Errorf("unable to parse YouTube video id from %s", source)
		}
		out.Task.Platform = graph.PlatformYouTube
		out.Task.ResourceID = id
		out.Task.CanonicalURL = source
	case strings.Contains(host, "douyin.com"):
		out.Task.Platform = graph.PlatformDouyin
		out.Task.ResourceID = service.StableID(source)
		out.Task.CanonicalURL = source
	default:
		out.Task.Platform = graph.PlatformUnknown
		out.Task.ResourceID = service.StableID(source)
		out.Task.CanonicalURL = source
	}

	return out, nil
}

func extractYouTubeID(source string) string {
	parsed, err := url.Parse(source)
	if err == nil {
		if id := parsed.Query().Get("v"); id != "" {
			return id
		}
	}
	if match := youtubeWatchRE.FindStringSubmatch(source); len(match) == 2 {
		return match[1]
	}
	if match := youtubeShortRE.FindStringSubmatch(source); len(match) == 2 {
		return match[1]
	}
	return ""
}

func normalizeInputSource(source string) string {
	source = strings.TrimSpace(source)
	replacements := []struct {
		old string
		new string
	}{
		{`\/`, `/`},
		{`\?`, `?`},
		{`\=`, `=`},
		{`\&`, `&`},
		{`\#`, `#`},
		{`\:`, `:`},
	}
	for _, replacement := range replacements {
		source = strings.ReplaceAll(source, replacement.old, replacement.new)
	}
	return source
}
