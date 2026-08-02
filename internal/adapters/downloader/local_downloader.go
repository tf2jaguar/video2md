package downloader

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"video2md/internal/graph"
	"video2md/internal/service"
	"video2md/pkg/config"
)

type Local struct {
	Base
}

func NewLocal(cfg config.Config) *Local {
	return &Local{Base: NewBase(cfg)}
}

func (d *Local) Resolve(_ context.Context, req Request) (ResolvedMedia, error) {
	title := strings.TrimSuffix(filepath.Base(req.Source), filepath.Ext(req.Source))
	meta := graph.Metadata{
		ID:      req.ResourceID,
		Title:   title,
		Webpage: req.Source,
	}
	return ResolvedMedia{
		Platform:     graph.PlatformLocal,
		ResourceID:   req.ResourceID,
		CanonicalURL: req.Source,
		Metadata:     meta,
	}, nil
}

func (d *Local) FetchAudio(_ context.Context, req Request) (AudioResult, error) {
	if err := ensureParent(req.TargetPath); err != nil {
		return AudioResult{}, err
	}
	if strings.EqualFold(filepath.Ext(req.Source), ".mp3") {
		if req.Source == req.TargetPath {
			return AudioResult{AudioPath: req.TargetPath, Metadata: req.Metadata}, nil
		}
		if err := service.CopyFile(req.Source, req.TargetPath); err != nil {
			return AudioResult{}, err
		}
		return AudioResult{AudioPath: req.TargetPath, Metadata: req.Metadata}, nil
	}
	return AudioResult{}, fmt.Errorf("local source requires ffmpeg extraction")
}

func (d *Local) FetchVideo(_ context.Context, req Request) (VideoResult, error) {
	if _, err := os.Stat(req.Source); err != nil {
		return VideoResult{}, err
	}
	return VideoResult{VideoPath: req.Source, Metadata: req.Metadata}, nil
}

func (d *Local) CacheRequirement(_ graph.Platform) CacheRequirement {
	return CacheSingleFile
}

func (d *Local) FallbackSource(req Request) string {
	return req.Source
}
