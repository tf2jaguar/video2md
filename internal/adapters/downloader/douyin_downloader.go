package downloader

import (
	"context"

	"video2md/pkg/config"
)

type Douyin struct {
	delegate *YouTube
}

func NewDouyin(cfg config.Config) *Douyin {
	return &Douyin{delegate: NewYouTube(cfg)}
}

func (d *Douyin) FetchAudio(ctx context.Context, req Request) (AudioResult, error) {
	return d.delegate.FetchAudio(ctx, req)
}

func (d *Douyin) FetchVideo(ctx context.Context, req Request) (VideoResult, error) {
	return d.delegate.FetchVideo(ctx, req)
}
