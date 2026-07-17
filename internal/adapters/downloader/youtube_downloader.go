package downloader

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"video2md/internal/graph"
	"video2md/internal/service"
	"video2md/pkg/config"
)

type YouTube struct {
	Base
}

func NewYouTube(cfg config.Config) *YouTube {
	return &YouTube{Base: NewBase(cfg)}
}

func (d *YouTube) FetchAudio(ctx context.Context, req Request) (AudioResult, error) {
	if err := ensureParent(req.TargetPath); err != nil {
		return AudioResult{}, err
	}
	meta, _ := d.metadata(ctx, req.Source)
	args := []string{"-x", "--audio-format", "mp3", "-o", req.TargetPath, req.Source, "--quiet"}
	name, commandArgs := d.ytDLP(args...)
	if err := run(ctx, "", name, commandArgs...); err != nil {
		return AudioResult{}, err
	}
	if !service.FileExists(req.TargetPath) {
		return AudioResult{}, fmt.Errorf("yt-dlp finished but audio file was not created: %s", req.TargetPath)
	}
	return AudioResult{AudioPath: req.TargetPath, Metadata: meta}, nil
}

func (d *YouTube) FetchVideo(ctx context.Context, req Request) (VideoResult, error) {
	if err := ensureParent(req.TargetPath); err != nil {
		return VideoResult{}, err
	}
	meta, _ := d.metadata(ctx, req.Source)
	videoPath := strings.TrimSuffix(req.TargetPath, filepath.Ext(req.TargetPath)) + ".download.%(ext)s"
	args := []string{"-f", "best", "-o", videoPath, req.Source, "--quiet"}
	name, commandArgs := d.ytDLP(args...)
	if err := run(ctx, "", name, commandArgs...); err != nil {
		return VideoResult{}, err
	}
	matches, err := filepath.Glob(strings.ReplaceAll(videoPath, "%(ext)s", "*"))
	if err != nil || len(matches) == 0 {
		return VideoResult{}, fmt.Errorf("downloaded video file not found")
	}
	return VideoResult{VideoPath: matches[0], Metadata: meta}, nil
}

func (d *YouTube) metadata(ctx context.Context, source string) (graph.Metadata, error) {
	name, args := d.ytDLP("--dump-single-json", "--skip-download", source)
	output, err := service.CommandOutput(ctx, "", name, args...)
	if err != nil {
		return graph.Metadata{}, err
	}
	var raw struct {
		ID       string  `json:"id"`
		Title    string  `json:"title"`
		Uploader string  `json:"uploader"`
		Duration float64 `json:"duration"`
		Language string  `json:"language"`
		Webpage  string  `json:"webpage_url"`
	}
	if err := json.Unmarshal([]byte(output), &raw); err != nil {
		return graph.Metadata{}, err
	}
	return graph.Metadata{
		ID:       raw.ID,
		Title:    raw.Title,
		Uploader: raw.Uploader,
		Duration: raw.Duration,
		Language: raw.Language,
		Webpage:  raw.Webpage,
	}, nil
}

type Local struct {
	Base
}

func NewLocal(cfg config.Config) *Local {
	return &Local{Base: NewBase(cfg)}
}

func (d *Local) FetchAudio(ctx context.Context, req Request) (AudioResult, error) {
	if err := ensureParent(req.TargetPath); err != nil {
		return AudioResult{}, err
	}
	if filepath.Ext(req.Source) == ".mp3" {
		if req.Source == req.TargetPath {
			return AudioResult{AudioPath: req.TargetPath}, nil
		}
		if err := service.CopyFile(req.Source, req.TargetPath); err != nil {
			return AudioResult{}, err
		}
		return AudioResult{AudioPath: req.TargetPath}, nil
	}
	tmp := strings.TrimSuffix(req.TargetPath, filepath.Ext(req.TargetPath)) + ".local" + filepath.Ext(req.Source)
	if err := service.CopyFile(req.Source, tmp); err != nil {
		return AudioResult{}, err
	}
	return AudioResult{}, fmt.Errorf("local source requires ffmpeg extraction from %s", tmp)
}

func (d *Local) FetchVideo(_ context.Context, req Request) (VideoResult, error) {
	stat, _ := os.Stat(req.Source)
	return VideoResult{
		VideoPath: req.Source,
		Metadata: graph.Metadata{
			ID:       req.ResourceID,
			Title:    filepath.Base(req.Source),
			Duration: stat.ModTime().Sub(stat.ModTime()).Seconds(),
		},
	}, nil
}
