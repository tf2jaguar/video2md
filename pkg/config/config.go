package config

import (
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
	Model    string `yaml:"model"`
	Language string `yaml:"language"`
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
}

type LLMConfig struct {
	Enabled         bool   `yaml:"enabled"`
	APIKey          string `yaml:"api_key"`
	BaseURL         string `yaml:"base_url"`
	Model           string `yaml:"model"`
	ProcessedSuffix string `yaml:"processed_suffix"`
	TimeoutSeconds  int    `yaml:"timeout_seconds"`
}

type DownloadConfig struct {
	RetryTimes int `yaml:"retry_times"`
}

func Default() Config {
	return Config{
		ASR: ASRConfig{
			Model:    "Qwen/Qwen3-ASR-0.6B",
			Language: "auto",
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
		},
		Download: DownloadConfig{
			RetryTimes: 1,
		},
	}
}

func Load(path string) (Config, error) {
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
	return cfg, nil
}

func applyEnv(cfg *Config) {
	if v := os.Getenv("ASR_MODEL"); v != "" {
		cfg.ASR.Model = v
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
}

func parseBool(value string, fallback bool) bool {
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}
