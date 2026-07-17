package service

import "testing"

func TestCacheServicePathStandardization(t *testing.T) {
	cache := NewCacheService("cache", "out")

	if got := cache.AudioPath("youtube", "abc"); got != "cache/youtube_abc.mp3" {
		t.Fatalf("AudioPath = %s", got)
	}
	if got := cache.TranscriptPath("youtube", "abc"); got != "out/youtube_abc.txt" {
		t.Fatalf("TranscriptPath = %s", got)
	}
	if got := cache.OptimizedPath("youtube", "abc", "_optimized"); got != "out/youtube_abc_optimized.md" {
		t.Fatalf("OptimizedPath = %s", got)
	}
}
