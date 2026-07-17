package downloader

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"video2md/internal/graph"
	"video2md/pkg/config"
)

func TestLocalFetchVideoReturnsSourceForFallback(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "input.wav")
	if err := os.WriteFile(source, []byte("fake"), 0o644); err != nil {
		t.Fatal(err)
	}

	adapter := NewLocal(config.Default())
	result, err := adapter.FetchVideo(context.Background(), Request{
		Source:     source,
		Platform:   graph.PlatformLocal,
		ResourceID: "local",
		TargetPath: filepath.Join(dir, "local.mp3"),
	})
	if err != nil {
		t.Fatalf("FetchVideo returned error: %v", err)
	}
	if result.VideoPath != source {
		t.Fatalf("VideoPath = %s, want %s", result.VideoPath, source)
	}
}
