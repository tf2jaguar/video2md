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
