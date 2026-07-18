package config

import "testing"

func TestDefaultDataDirectories(t *testing.T) {
	cfg := Default()
	if cfg.Paths.OutputDir != "./data/transcripts" {
		t.Fatalf("OutputDir = %s", cfg.Paths.OutputDir)
	}
	if cfg.Paths.CacheDir != "./data/audio_cache" {
		t.Fatalf("CacheDir = %s", cfg.Paths.CacheDir)
	}
	if cfg.Paths.VenvPath != "./.video2md_venv" {
		t.Fatalf("VenvPath = %s", cfg.Paths.VenvPath)
	}
}

func TestDefaultYTDLPConfig(t *testing.T) {
	cfg := Default()
	if cfg.Download.YTDLP.Impersonate != "chrome" {
		t.Fatalf("Impersonate = %q", cfg.Download.YTDLP.Impersonate)
	}
	if cfg.Download.YTDLP.Cookies.Douyin.Mode != "none" {
		t.Fatalf("Douyin cookie mode = %q", cfg.Download.YTDLP.Cookies.Douyin.Mode)
	}
	if cfg.Download.YTDLP.Cookies.Douyin.Browser != "chrome" {
		t.Fatalf("Douyin browser = %q", cfg.Download.YTDLP.Cookies.Douyin.Browser)
	}
}

func TestDouyinCookieEnvironment(t *testing.T) {
	t.Setenv("DOUYIN_COOKIES_FROM_BROWSER", "safari")
	t.Setenv("DOUYIN_BROWSER_PROFILE", "Profile 1")
	cfg := Default()
	applyEnv(&cfg)
	if cfg.Download.YTDLP.Cookies.Douyin.Mode != "browser" {
		t.Fatalf("mode = %q", cfg.Download.YTDLP.Cookies.Douyin.Mode)
	}
	if cfg.Download.YTDLP.Cookies.Douyin.Browser != "safari" {
		t.Fatalf("browser = %q", cfg.Download.YTDLP.Cookies.Douyin.Browser)
	}
	if cfg.Download.YTDLP.Cookies.Douyin.Profile != "Profile 1" {
		t.Fatalf("profile = %q", cfg.Download.YTDLP.Cookies.Douyin.Profile)
	}
}
