package llm

import "context"

type Request struct {
	TranscriptPath string
	OutputPath     string
}

type Result struct {
	MarkdownPath string
}

type Adapter interface {
	Optimize(ctx context.Context, req Request) (Result, error)
}
