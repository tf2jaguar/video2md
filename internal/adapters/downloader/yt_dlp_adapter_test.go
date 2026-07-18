package downloader

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"video2md/internal/graph"
	"video2md/pkg/config"
)

func TestResolveMapsDouyinMetadata(t *testing.T) {
	cfg := config.Default()
	cfg.Download.YTDLP.Cookies.Douyin = config.CookieConfig{
		Mode:    "browser",
		Browser: "chrome",
		Profile: "Default",
	}
	adapter := NewYTDLP(cfg)
	var captured []string
	adapter.commandOutput = func(_ context.Context, _, _ string, args ...string) (string, error) {
		captured = append([]string(nil), args...)
		return `{"id":"7650000000000000000","title":"测试视频","uploader":"测试作者","duration":12.5,"webpage_url":"https://www.douyin.com/video/7650000000000000000","extractor_key":"Douyin"}`, nil
	}

	resolved, err := adapter.Resolve(context.Background(), Request{
		Source:   "https://v.douyin.com/example",
		Platform: graph.PlatformDouyin,
	})
	if err != nil {
		t.Fatal(err)
	}
	if resolved.Platform != graph.PlatformDouyin || resolved.ResourceID != "7650000000000000000" {
		t.Fatalf("resolved = %#v", resolved)
	}
	if resolved.Metadata.Title != "测试视频" || resolved.Metadata.Uploader != "测试作者" {
		t.Fatalf("metadata = %#v", resolved.Metadata)
	}
	wantCookieArgs := []string{"--cookies-from-browser", "chrome:Default"}
	if !containsSequence(captured, wantCookieArgs) {
		t.Fatalf("args do not contain %v: %v", wantCookieArgs, captured)
	}
}

func TestFetchAudioUsesAudioOnlyFallbackSelector(t *testing.T) {
	cfg := config.Default()
	adapter := NewYTDLP(cfg)
	target := filepath.Join(t.TempDir(), "audio.mp3")
	var captured []string
	adapter.commandOutput = func(_ context.Context, _, _ string, args ...string) (string, error) {
		captured = append([]string(nil), args...)
		if err := os.WriteFile(target, []byte("mp3"), 0o644); err != nil {
			return "", err
		}
		return "", nil
	}

	_, err := adapter.FetchAudio(context.Background(), Request{
		Source:     "https://example.com/video",
		Platform:   graph.PlatformYouTube,
		TargetPath: target,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !containsSequence(captured, []string{"-f", "bestaudio/best"}) {
		t.Fatalf("audio selector missing: %v", captured)
	}
	if !containsSequence(captured, []string{"-x", "--audio-format", "mp3"}) {
		t.Fatalf("audio extraction args missing: %v", captured)
	}
	if containsSequence(captured, []string{"--keep-video"}) {
		t.Fatalf("YouTube should not keep the downloaded video by default: %v", captured)
	}
}

func TestFetchAudioKeepsDouyinVideo(t *testing.T) {
	cfg := config.Default()
	adapter := NewYTDLP(cfg)
	target := filepath.Join(t.TempDir(), "douyin.mp3")
	var captured []string
	adapter.commandOutput = func(_ context.Context, _, _ string, args ...string) (string, error) {
		captured = append([]string(nil), args...)
		if err := os.WriteFile(target, []byte("mp3"), 0o644); err != nil {
			return "", err
		}
		return "", nil
	}

	_, err := adapter.FetchAudio(context.Background(), Request{
		Source:     "https://www.douyin.com/video/7650000000000000000",
		Platform:   graph.PlatformDouyin,
		TargetPath: target,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !containsSequence(captured, []string{"--keep-video"}) {
		t.Fatalf("Douyin keep-video argument missing: %v", captured)
	}
	if !containsSequence(captured, []string{"--force-overwrites"}) {
		t.Fatalf("Douyin force-overwrites argument missing: %v", captured)
	}
}

func TestClassifyDouyinFreshCookies(t *testing.T) {
	err := classifyYTDLPError(
		graph.PlatformDouyin,
		"ERROR: Fresh cookies (not necessarily logged in) are needed",
		errors.New("exit status 1"),
	)
	if !IsFreshCookiesError(err) || !IsPermanentError(err) {
		t.Fatalf("error was not classified as fresh cookies: %v", err)
	}
}

func TestImpersonationTransportFallback(t *testing.T) {
	cfg := config.Default()
	cfg.Download.YTDLP.Cookies.Douyin = config.CookieConfig{Mode: "none"}
	adapter := NewYTDLP(cfg)
	calls := 0
	adapter.commandOutput = func(_ context.Context, _, _ string, args ...string) (string, error) {
		calls++
		if containsSequence(args, []string{"--impersonate", "chrome"}) {
			return "curl: (35) TLS connect error: OPENSSL_INTERNAL:invalid library", errors.New("exit status 1")
		}
		return `{"id":"7650000000000000001","title":"ok","extractor_key":"Douyin"}`, nil
	}
	resolved, err := adapter.Resolve(context.Background(), Request{
		Source:   "https://www.douyin.com/video/7650000000000000001",
		Platform: graph.PlatformDouyin,
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || resolved.ResourceID != "7650000000000000001" {
		t.Fatalf("calls=%d resolved=%#v", calls, resolved)
	}
}

func TestCookieArgsFileMode(t *testing.T) {
	got, browser, err := cookieArgs(config.CookieConfig{Mode: "file", File: "/tmp/cookies.txt"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"--cookies", "/tmp/cookies.txt"}
	if !reflect.DeepEqual(got, want) || browser {
		t.Fatalf("got args=%v browser=%v", got, browser)
	}
}

func TestSanitizeYTDLPOutput(t *testing.T) {
	input := `{"cookies":"sid_tt=secret; Domain=example.com","url":"https://example.com/video?signature=secret"} sid_tt=another-secret`
	got := sanitizeYTDLPOutput(input)
	if strings.Contains(got, "secret") || strings.Contains(got, "another-secret") {
		t.Fatalf("sensitive output was not redacted: %s", got)
	}
}

func containsSequence(values, sequence []string) bool {
	if len(sequence) == 0 {
		return true
	}
	for i := 0; i+len(sequence) <= len(values); i++ {
		if reflect.DeepEqual(values[i:i+len(sequence)], sequence) {
			return true
		}
	}
	return false
}
