package downloader

import (
	"context"

	"video2md/internal/graph"
	"video2md/pkg/config"
)

type Request struct {
	Source     string
	Platform   graph.Platform
	ResourceID string
	TargetPath string
	Language   string
}

type AudioResult struct {
	AudioPath string
	Metadata  graph.Metadata
}

type VideoResult struct {
	VideoPath string
	Metadata  graph.Metadata
}

type Adapter interface {
	FetchAudio(ctx context.Context, req Request) (AudioResult, error)
	FetchVideo(ctx context.Context, req Request) (VideoResult, error)
}

func New(platform graph.Platform, cfg config.Config) (Adapter, error) {
	switch platform {
	case graph.PlatformYouTube, graph.PlatformUnknown:
		return NewYouTube(cfg), nil
	case graph.PlatformDouyin:
		return NewDouyin(cfg), nil
	case graph.PlatformLocal:
		return NewLocal(cfg), nil
	default:
		return nil, ErrUnsupportedPlatform{Platform: string(platform)}
	}
}

type ErrUnsupportedPlatform struct {
	Platform string
}

func (e ErrUnsupportedPlatform) Error() string {
	return "unsupported platform: " + e.Platform
}
