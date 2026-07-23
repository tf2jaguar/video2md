package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCacheServicePathStandardization(t *testing.T) {
	cache := NewCacheService("cache", "out")

	if got := cache.AudioPath("youtube", "abc"); got != "cache/ytb_abc.mp3" {
		t.Fatalf("AudioPath = %s", got)
	}
	if got := cache.MetadataPath("youtube", "abc"); got != "cache/ytb_abc.metadata.json" {
		t.Fatalf("MetadataPath = %s", got)
	}
	if got := cache.TranscriptPath("youtube", "abc"); got != "out/ytb_abc.txt" {
		t.Fatalf("TranscriptPath = %s", got)
	}
	if got := cache.OptimizedPath("youtube", "abc", "_optimized"); got != "out/ytb_abc_optimized.md" {
		t.Fatalf("OptimizedPath = %s", got)
	}
	if got := cache.AudioPath("douyin", "abc"); got != "cache/dy_abc.mp3" {
		t.Fatalf("Douyin AudioPath = %s", got)
	}
	if got := PlatformPrefix("bilibili"); got != "bilibili" {
		t.Fatalf("PlatformPrefix fallback = %s", got)
	}
}

func TestFinalizeOptimizedMarkdownUsesFirstLevelOneTitle(t *testing.T) {
	root := t.TempDir()
	cacheDir := filepath.Join(root, "cache")
	outputDir := filepath.Join(root, "out")
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cache := NewCacheService(cacheDir, outputDir)
	temporaryPath := cache.OptimizedPath("youtube", "PWUXT-Ohntk", "_optimized")
	markdown := "**分类标签：财经理财/宏观经济分析**\n\n# 2024年上半年中国经济数据深度分析\n\n## 第一章\n"
	if err := os.WriteFile(temporaryPath, []byte(markdown), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := cache.FinalizeOptimizedMarkdown("youtube", "PWUXT-Ohntk", temporaryPath)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(outputDir, "ytb_PWUXT-Ohntk_2024年上半年中国经济数据深度分析.md")
	if got != want {
		t.Fatalf("FinalizeOptimizedMarkdown = %q, want %q", got, want)
	}
	if NonEmptyFileExists(temporaryPath) {
		t.Fatalf("temporary output still exists: %s", temporaryPath)
	}
	if cached := cache.CachedOptimizedPath("youtube", "PWUXT-Ohntk"); cached != want {
		t.Fatalf("CachedOptimizedPath = %q, want %q", cached, want)
	}
}

func TestFinalizeOptimizedMarkdownSanitizesFilename(t *testing.T) {
	root := t.TempDir()
	cache := NewCacheService(filepath.Join(root, "cache"), root)
	temporaryPath := cache.OptimizedPath("youtube", "abc", "_optimized")
	if err := os.WriteFile(temporaryPath, []byte("# 宏观/经济:复盘?\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := cache.FinalizeOptimizedMarkdown("youtube", "abc", temporaryPath)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(got) != "ytb_abc_宏观-经济-复盘.md" {
		t.Fatalf("unexpected sanitized filename: %s", filepath.Base(got))
	}
}

func TestFinalizeOptimizedMarkdownKeepsTemporaryPathWithoutTitle(t *testing.T) {
	root := t.TempDir()
	cache := NewCacheService(filepath.Join(root, "cache"), root)
	temporaryPath := cache.OptimizedPath("youtube", "abc", "_optimized")
	if err := os.WriteFile(temporaryPath, []byte("## 只有二级标题\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := cache.FinalizeOptimizedMarkdown("youtube", "abc", temporaryPath)
	if err == nil || !strings.Contains(err.Error(), "no level-one") {
		t.Fatalf("expected missing title error, got %v", err)
	}
	if got != temporaryPath || !NonEmptyFileExists(temporaryPath) {
		t.Fatalf("temporary output was not preserved: %s", got)
	}
}
