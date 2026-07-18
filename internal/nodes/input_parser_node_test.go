package nodes

import (
	"context"
	"testing"

	"video2md/internal/graph"
)

func TestParseInputYouTube(t *testing.T) {
	out, err := ParseInput(context.Background(), &graph.Context{
		Input: graph.Input{Source: "https://www.youtube.com/watch?v=abc_123-X"},
	})
	if err != nil {
		t.Fatalf("ParseInput returned error: %v", err)
	}
	if out.Task.Platform != graph.PlatformYouTube {
		t.Fatalf("platform = %s, want %s", out.Task.Platform, graph.PlatformYouTube)
	}
	if out.Task.ResourceID != "abc_123-X" {
		t.Fatalf("resource id = %s", out.Task.ResourceID)
	}
}

func TestParseInputYouTubeWithShellEscapedQuery(t *testing.T) {
	out, err := ParseInput(context.Background(), &graph.Context{
		Input: graph.Input{Source: `https://www.youtube.com/watch\?v\=iyjwRPNM0L4`},
	})
	if err != nil {
		t.Fatalf("ParseInput returned error: %v", err)
	}
	if out.Task.Platform != graph.PlatformYouTube {
		t.Fatalf("platform = %s, want %s", out.Task.Platform, graph.PlatformYouTube)
	}
	if out.Task.ResourceID != "iyjwRPNM0L4" {
		t.Fatalf("resource id = %s", out.Task.ResourceID)
	}
	if out.Task.CanonicalURL != "https://www.youtube.com/watch?v=iyjwRPNM0L4" {
		t.Fatalf("canonical url = %s", out.Task.CanonicalURL)
	}
}

func TestParseInputDouyin(t *testing.T) {
	out, err := ParseInput(context.Background(), &graph.Context{
		Input: graph.Input{Source: "https://www.douyin.com/video/7644427601339938395"},
	})
	if err != nil {
		t.Fatalf("ParseInput returned error: %v", err)
	}
	if out.Task.Platform != graph.PlatformDouyin {
		t.Fatalf("platform = %s, want %s", out.Task.Platform, graph.PlatformDouyin)
	}
	if out.Task.ResourceID != "7644427601339938395" {
		t.Fatalf("resource id = %s", out.Task.ResourceID)
	}
}

func TestParseInputDouyinShareText(t *testing.T) {
	out, err := ParseInput(context.Background(), &graph.Context{
		Input: graph.Input{Source: "复制此链接，打开抖音 https://v.douyin.com/VGDHxsPns0o 观看视频"},
	})
	if err != nil {
		t.Fatalf("ParseInput returned error: %v", err)
	}
	if out.Task.Platform != graph.PlatformDouyin {
		t.Fatalf("platform = %s", out.Task.Platform)
	}
	if out.Task.CanonicalURL != "https://v.douyin.com/VGDHxsPns0o" {
		t.Fatalf("canonical url = %s", out.Task.CanonicalURL)
	}
}

func TestParseInputTikTok(t *testing.T) {
	out, err := ParseInput(context.Background(), &graph.Context{
		Input: graph.Input{Source: "https://www.tiktok.com/@example/video/7591909487573830967"},
	})
	if err != nil {
		t.Fatalf("ParseInput returned error: %v", err)
	}
	if out.Task.Platform != graph.PlatformTikTok {
		t.Fatalf("platform = %s", out.Task.Platform)
	}
	if out.Task.ResourceID != "7591909487573830967" {
		t.Fatalf("resource id = %s", out.Task.ResourceID)
	}
}
