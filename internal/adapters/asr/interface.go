package asr

import "context"

type Request struct {
	AudioPath  string
	ResourceID string
	Platform   string
	Language   string
	OutputPath string
}

type Result struct {
	TextPath string
	Text     string
}

type Adapter interface {
	Transcribe(ctx context.Context, req Request) (Result, error)
}
