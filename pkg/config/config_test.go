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
	if cfg.ASR.Qwen3ASRRSCommand != "qwen3_asr_rs/asr" {
		t.Fatalf("Qwen3ASRRSCommand = %s", cfg.ASR.Qwen3ASRRSCommand)
	}
	if cfg.ASR.Qwen3ASRRSModelDir != "qwen3_asr_rs/Qwen3-ASR-0.6B" {
		t.Fatalf("Qwen3ASRRSModelDir = %s", cfg.ASR.Qwen3ASRRSModelDir)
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

func TestDefaultConfigValidatePasses(t *testing.T) {
	cfg := Default()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("default config should validate: %v", err)
	}
}

func TestConfigValidateEmptyOutputDir(t *testing.T) {
	cfg := Default()
	cfg.Paths.OutputDir = ""
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error for empty output_dir")
	}
}

func TestConfigValidateInvalidRetryTimes(t *testing.T) {
	cfg := Default()
	cfg.Download.RetryTimes = 10
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error for retry_times > 5")
	}
}

func TestConfigValidateASRProviderAndCPUThreads(t *testing.T) {
	cfg := Default()
	cfg.ASR.Provider = "unsupported"
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want invalid provider error")
	}

	cfg = Default()
	cfg.ASR.CPUThreads = -1
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want invalid CPU threads error")
	}
}

func TestConfigValidateInvalidCookieMode(t *testing.T) {
	cfg := Default()
	cfg.Download.YTDLP.Cookies.Douyin.Mode = "invalid"
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error for invalid cookie mode")
	}
}

func TestConfigValidateCookieFileModeMissingPath(t *testing.T) {
	cfg := Default()
	cfg.Download.YTDLP.Cookies.Default.Mode = "file"
	cfg.Download.YTDLP.Cookies.Default.File = ""
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error for file mode without path")
	}
}

func TestConfigValidateCookieBrowserModeMissingName(t *testing.T) {
	cfg := Default()
	cfg.Download.YTDLP.Cookies.Douyin.Mode = "browser"
	cfg.Download.YTDLP.Cookies.Douyin.Browser = ""
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error for browser mode without name")
	}
}

func TestConfigValidateLLMTimeout(t *testing.T) {
	cfg := Default()
	cfg.LLM.Enabled = true
	cfg.LLM.TimeoutSeconds = 10
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error for llm timeout < 30")
	}
}

func TestConfigValidateNewRetryFields(t *testing.T) {
	cfg := Default()
	cfg.ASR.RetryTimes = 3
	cfg.LLM.RetryTimes = 1
	if err := cfg.Validate(); err != nil {
		t.Fatalf("retry_times of 3 and 1 should be valid: %v", err)
	}
}
