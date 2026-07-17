package nodes

import (
	"context"
	"fmt"
	"time"

	"video2md/internal/graph"
)

func OutputResult(_ context.Context, in *graph.Context) (*graph.Context, error) {
	out := in.Clone()
	if out.Transcription.TextPath == "" {
		return nil, fmt.Errorf("missing transcription output")
	}
	out.Output.CompletedAt = time.Now()
	return out, nil
}
