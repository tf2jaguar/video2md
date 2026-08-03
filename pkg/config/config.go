package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	ASR      ASRConfig      `yaml:"asr"`
	Paths    PathsConfig    `yaml:"paths"`
	Env      EnvConfig      `yaml:"env"`
	LLM      LLMConfig      `yaml:"llm"`
	Download DownloadConfig `yaml:"download"`
}

type ASRConfig struct {
	Provider                 string `yaml:"provider"`
	Model                    string `yaml:"model"`
	Qwen3ASRRSCommand        string `yaml:"qwen3_asr_rs_command"`
	Qwen3ASRRSModelDir       string `yaml:"qwen3_asr_rs_model_dir"`
	FasterWhisperModel       string `yaml:"faster_whisper_model"`
	FasterWhisperComputeType string `yaml:"faster_whisper_compute_type"`
	FasterWhisperScript      string `yaml:"faster_whisper_script"`
	CPUThreads               int    `yaml:"cpu_threads"`
	Language                 string `yaml:"language"`
	RetryTimes               int    `yaml:"retry_times"`
}

type PathsConfig struct {
	OutputDir string `yaml:"output_dir"`
	CacheDir  string `yaml:"cache_dir"`
	VenvPath  string `yaml:"venv_path"`
}

type EnvConfig struct {
	UseHFMirror               bool   `yaml:"use_hf_mirror"`
	HFEndpoint                string `yaml:"hf_endpoint"`
	AutoInstall               bool   `yaml:"auto_install"`
	AutoInstallPythonPackages bool   `yaml:"auto_install_python_packages"`
	SkipChecks                bool   `yaml:"skip_checks"`
}

type LLMConfig struct {
	Enabled         bool   `yaml:"enabled"`
	APIKey          string `yaml:"api_key"`
	BaseURL         string `yaml:"base_url"`
	Model           string `yaml:"model"`
	ProcessedSuffix string `yaml:"processed_suffix"`
	TimeoutSeconds  int    `yaml:"timeout_seconds"`
	RetryTimes      int    `yaml:"retry_times"`
}

type DownloadConfig struct {
	RetryTimes int         `yaml:"retry_times"`
	YTDLP      YTDLPConfig `yaml:"yt_dlp"`
}

type YTDLPConfig struct {
	Impersonate          string             `yaml:"impersonate"`
	Proxy                string             `yaml:"proxy"`
	SocketTimeoutSeconds int                `yaml:"socket_timeout_seconds"`
	ConcurrentFragments  int                `yaml:"concurrent_fragments"`
	NoPlaylist           bool               `yaml:"no_playlist"`
	Cookies              YTDLPCookiesConfig `yaml:"cookies"`
}

type YTDLPCookiesConfig struct {
	Douyin  CookieConfig `yaml:"douyin"`
	TikTok  CookieConfig `yaml:"tiktok"`
	Default CookieConfig `yaml:"default"`
}

type CookieConfig struct {
	Mode            string `yaml:"mode"`
	File            string `yaml:"file"`
	Browser         string `yaml:"browser"`
	Profile         string `yaml:"profile"`
	BrowserFallback bool   `yaml:"browser_fallback"`
}

func Default() Config {
	return Config{
		ASR: ASRConfig{
			Provider:                 "auto",
			Model:                    "Qwen/Qwen3-ASR-0.6B",
			FasterWhisperModel:       "base",
			Qwen3ASRRSCommand:        "skills/video2md/qwen3_asr_rs/asr",
			Qwen3ASRRSModelDir:       "skills/video2md/qwen3_asr_rs/Qwen3-ASR-0.6B",
			FasterWhisperComputeType: "int8",
			FasterWhisperScript:      "scripts/transcribe_faster_whisper.py",
			Language:                 "auto",
			RetryTimes:               1,
		},
		Paths: PathsConfig{
			OutputDir: "./data/transcripts",
			CacheDir:  "./data/audio_cache",
			VenvPath:  "./.video2md_venv",
		},
		Env: EnvConfig{
			UseHFMirror:               true,
			HFEndpoint:                "https://hf-mirror.com",
			AutoInstall:               true,
			AutoInstallPythonPackages: true,
		},
		LLM: LLMConfig{
			Enabled:         true,
			ProcessedSuffix: "_optimized",
			TimeoutSeconds:  300,
			RetryTimes:      0,
		},
		Download: DownloadConfig{
			RetryTimes: 1,
			YTDLP: YTDLPConfig{
				Impersonate:          "chrome",
				SocketTimeoutSeconds: 30,
				ConcurrentFragments:  4,
				NoPlaylist:           true,
				Cookies: YTDLPCookiesConfig{
					Douyin:  CookieConfig{Mode: "none", Browser: "chrome"},
					TikTok:  CookieConfig{Mode: "none", Browser: "chrome"},
					Default: CookieConfig{Mode: "none"},
				},
			},
		},
	}
}

func (c Config) Validate() error {
	var errs []string

	if strings.TrimSpace(c.Paths.OutputDir) == "" {
		errs = append(errs, "paths.output_dir is required")
	}
	if strings.TrimSpace(c.Paths.CacheDir) == "" {
		errs = append(errs, "paths.cache_dir is required")
	}
	if c.Download.RetryTimes < 0 || c.Download.RetryTimes > 5 {
		errs = append(errs, "download.retry_times must be between 0 and 5")
	}
	if c.ASR.RetryTimes < 0 || c.ASR.RetryTimes > 5 {
		errs = append(errs, "asr.retry_times must be between 0 and 5")
	}
	provider := strings.ToLower(strings.TrimSpace(c.ASR.Provider))
	if provider != "" && provider != "auto" && provider != "mlx-qwen3-asr" && provider != "qwen3-asr-rs" && provider != "faster-whisper" {
		errs = append(errs, "asr.provider must be auto, mlx-qwen3-asr, qwen3-asr-rs, or faster-whisper")
	}
	if c.ASR.CPUThreads < 0 || c.ASR.CPUThreads > 128 {
		errs = append(errs, "asr.cpu_threads must be between 0 and 128")
	}
	if c.LLM.RetryTimes < 0 || c.LLM.RetryTimes > 5 {
		errs = append(errs, "llm.retry_times must be between 0 and 5")
	}
	if c.LLM.Enabled {
		if c.LLM.TimeoutSeconds < 30 || c.LLM.TimeoutSeconds > 600 {
			errs = append(errs, "llm.timeout_seconds must be between 30 and 600")
		}
	}
	if err := validateCookieConfig(c.Download.YTDLP.Cookies.Douyin, "douyin"); err != nil {
		errs = append(errs, err.Error())
	}
	if err := validateCookieConfig(c.Download.YTDLP.Cookies.TikTok, "tiktok"); err != nil {
		errs = append(errs, err.Error())
	}
	if err := validateCookieConfig(c.Download.YTDLP.Cookies.Default, "default"); err != nil {
		errs = append(errs, err.Error())
	}

	if len(errs) == 0 {
		return nil
	}
	return fmt.Errorf("config validation failed: %s", strings.Join(errs, "; "))
}

func validateCookieConfig(c CookieConfig, name string) error {
	mode := strings.ToLower(strings.TrimSpace(c.Mode))
	switch mode {
	case "", "none":
		return nil
	case "file":
		if strings.TrimSpace(c.File) == "" {
			return fmt.Errorf("download.yt_dlp.cookies.%s: file mode requires a non-empty file path", name)
		}
		return nil
	case "browser":
		if strings.TrimSpace(c.Browser) == "" {
			return fmt.Errorf("download.yt_dlp.cookies.%s: browser mode requires a non-empty browser name", name)
		}
		return nil
	default:
		return fmt.Errorf("download.yt_dlp.cookies.%s: unsupported mode %q (must be none, file, or browser)", name, c.Mode)
	}
}

func Load(path string) (Config, error) {
	loadDotenv(".env")
	loadDotenv(".env.local")

	cfg := Default()
	if strings.TrimSpace(path) != "" {
		raw, err := os.ReadFile(path)
		if err == nil {
			if err := yaml.Unmarshal(raw, &cfg); err != nil {
				return Config{}, err
			}
		} else if !os.IsNotExist(err) {
			return Config{}, err
		}
	}
	applyEnv(&cfg)
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// loadDotenv reads a .env-style file and sets environment variables that are
// not already set. This is a lightweight alternative to godotenv that avoids
// an external dependency. Lines must be in KEY=VALUE format; comments and
// blank lines are ignored. File not found is silently skipped.
func loadDotenv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Only set if not already present in the environment
		if idx := strings.IndexByte(line, '='); idx > 0 {
			key := strings.TrimSpace(line[:idx])
			value := strings.TrimSpace(line[idx+1:])
			if key != "" && os.Getenv(key) == "" {
				os.Setenv(key, value)
			}
		}
	}
}

func applyEnv(cfg *Config) {
	if v := os.Getenv("ASR_PROVIDER"); v != "" {
		cfg.ASR.Provider = v
	}
	if v := os.Getenv("ASR_MODEL"); v != "" {
		cfg.ASR.Model = v
	}
	if v := os.Getenv("ASR_QWEN3_ASR_RS_COMMAND"); v != "" {
		cfg.ASR.Qwen3ASRRSCommand = v
	}
	if v := os.Getenv("ASR_QWEN3_ASR_RS_MODEL_DIR"); v != "" {
		cfg.ASR.Qwen3ASRRSModelDir = v
	}
	if v := os.Getenv("ASR_FASTER_WHISPER_MODEL"); v != "" {
		cfg.ASR.FasterWhisperModel = v
	}
	if v := os.Getenv("ASR_FASTER_WHISPER_COMPUTE_TYPE"); v != "" {
		cfg.ASR.FasterWhisperComputeType = v
	}
	if v := os.Getenv("ASR_FASTER_WHISPER_SCRIPT"); v != "" {
		cfg.ASR.FasterWhisperScript = v
	}
	if v := os.Getenv("ASR_CPU_THREADS"); v != "" {
		cfg.ASR.CPUThreads = parseInt(v, cfg.ASR.CPUThreads)
	}
	if v := os.Getenv("ASR_LANGUAGE"); v != "" {
		cfg.ASR.Language = v
	}
	if v := os.Getenv("OUTPUT_DIR"); v != "" {
		cfg.Paths.OutputDir = v
	}
	if v := os.Getenv("CACHE_DIR"); v != "" {
		cfg.Paths.CacheDir = v
	}
	if v := os.Getenv("VENV_PATH"); v != "" {
		cfg.Paths.VenvPath = v
	}
	if v := os.Getenv("USE_HF_MIRROR"); v != "" {
		cfg.Env.UseHFMirror = parseBool(v, cfg.Env.UseHFMirror)
	}
	if v := os.Getenv("HF_ENDPOINT"); v != "" {
		cfg.Env.HFEndpoint = v
	}
	if v := os.Getenv("SKIP_CHECKS"); v != "" {
		cfg.Env.SkipChecks = parseBool(v, cfg.Env.SkipChecks)
	}
	if v := os.Getenv("ENABLE_LLM_PROCESS"); v != "" {
		cfg.LLM.Enabled = parseBool(v, cfg.LLM.Enabled)
	}
	if v := os.Getenv("LLM_API_KEY"); v != "" {
		cfg.LLM.APIKey = v
	}
	if v := os.Getenv("LLM_BASE_URL"); v != "" {
		cfg.LLM.BaseURL = v
	}
	if v := os.Getenv("LLM_MODEL"); v != "" {
		cfg.LLM.Model = v
	}
	if v := os.Getenv("YTDLP_IMPERSONATE"); v != "" {
		cfg.Download.YTDLP.Impersonate = v
	}
	if v := os.Getenv("YTDLP_PROXY"); v != "" {
		cfg.Download.YTDLP.Proxy = v
	}
	if v := os.Getenv("YTDLP_SOCKET_TIMEOUT_SECONDS"); v != "" {
		cfg.Download.YTDLP.SocketTimeoutSeconds = parseInt(v, cfg.Download.YTDLP.SocketTimeoutSeconds)
	}
	if v := os.Getenv("YTDLP_CONCURRENT_FRAGMENTS"); v != "" {
		cfg.Download.YTDLP.ConcurrentFragments = parseInt(v, cfg.Download.YTDLP.ConcurrentFragments)
	}
	applyCookieEnv(&cfg.Download.YTDLP.Cookies.Douyin, "DOUYIN")
	applyCookieEnv(&cfg.Download.YTDLP.Cookies.TikTok, "TIKTOK")
}

func applyCookieEnv(cookie *CookieConfig, prefix string) {
	modeSet := false
	if v := os.Getenv(prefix + "_COOKIE_MODE"); v != "" {
		cookie.Mode = v
		modeSet = true
	}
	if v := os.Getenv(prefix + "_COOKIE_FILE"); v != "" {
		cookie.File = v
		if !modeSet {
			cookie.Mode = "file"
		}
	}
	if v := os.Getenv(prefix + "_COOKIES_FROM_BROWSER"); v != "" {
		cookie.Browser = v
		if !modeSet && cookie.File == "" {
			cookie.Mode = "browser"
		}
	}
	if v := os.Getenv(prefix + "_BROWSER_PROFILE"); v != "" {
		cookie.Profile = v
	}
	if v := os.Getenv(prefix + "_BROWSER_FALLBACK"); v != "" {
		cookie.BrowserFallback = parseBool(v, cookie.BrowserFallback)
	}
}

func parseBool(value string, fallback bool) bool {
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func parseInt(value string, fallback int) int {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
