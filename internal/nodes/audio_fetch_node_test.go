package nodes

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"video2md/internal/graph"
	"video2md/pkg/config"
)

func TestDouyinCacheRequiresMP3AndMP4(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Default()
	cfg.Paths.CacheDir = dir
	cfg.Paths.OutputDir = dir
	ctx := &graph.Context{
		Config: cfg,
		Task: graph.Task{
			Platform:   graph.PlatformDouyin,
			ResourceID: "douyin-test",
		},
	}
	mp3 := filepath.Join(dir, "douyin_douyin-test.mp3")
	mp4 := filepath.Join(dir, "douyin_douyin-test.mp4")
	if err := os.WriteFile(mp3, []byte("mp3"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := CheckAudioCache(context.Background(), ctx)
	if err != nil {
		t.Fatal(err)
	}
	if out.Audio.CacheHit {
		t.Fatal("Douyin cache should miss when MP4 is absent")
	}
	if err := os.WriteFile(mp4, []byte("mp4"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err = CheckAudioCache(context.Background(), ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Audio.CacheHit {
		t.Fatal("Douyin cache should hit when MP3 and MP4 both exist")
	}
}
