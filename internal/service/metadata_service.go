package service

import (
	"context"
	"encoding/json"

	"video2md/internal/graph"
)

func ExtractMetadata(ctx context.Context, source string, venvPath string) (graph.Metadata, error) {
	name, args := PythonModuleCommand(venvPath, "yt_dlp", "yt-dlp", "--dump-single-json", "--skip-download", source)
	output, err := CommandOutput(ctx, "", name, args...)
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
