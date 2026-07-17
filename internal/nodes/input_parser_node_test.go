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
		Input: graph.Input{Source: "https://www.douyin.com/video/1234567890"},
	})
	if err != nil {
		t.Fatalf("ParseInput returned error: %v", err)
	}
	if out.Task.Platform != graph.PlatformDouyin {
		t.Fatalf("platform = %s, want %s", out.Task.Platform, graph.PlatformDouyin)
	}
	if out.Task.ResourceID == "" {
		t.Fatal("resource id is empty")
	}
}
