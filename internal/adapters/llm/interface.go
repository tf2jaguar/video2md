package llm

import "context"

type Request struct {
	TranscriptPath string
	OutputPath     string
}

type Result struct {
	MarkdownPath     string
	PromptTokens     int `json:"prompt_tokens,omitempty"`
	CompletionTokens int `json:"completion_tokens,omitempty"`
	TotalTokens      int `json:"total_tokens,omitempty"`
}

type Adapter interface {
	Optimize(ctx context.Context, req Request) (Result, error)
}
