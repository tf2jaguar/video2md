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
	Metadata   graph.Metadata
}

type ResolvedMedia struct {
	Platform     graph.Platform
	ResourceID   string
	CanonicalURL string
	Metadata     graph.Metadata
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
	Resolve(ctx context.Context, req Request) (ResolvedMedia, error)
	FetchAudio(ctx context.Context, req Request) (AudioResult, error)
	FetchVideo(ctx context.Context, req Request) (VideoResult, error)
}

func New(platform graph.Platform, cfg config.Config) (Adapter, error) {
	switch platform {
	case graph.PlatformLocal:
		return NewLocal(cfg), nil
	default:
		return NewYTDLP(cfg), nil
	}
}

type ErrUnsupportedPlatform struct {
	Platform string
}

func (e ErrUnsupportedPlatform) Error() string {
	return "unsupported platform: " + e.Platform
}
