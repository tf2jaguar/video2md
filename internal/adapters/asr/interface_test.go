package asr

import (
	"testing"

	"video2md/pkg/config"
)

func TestResolveProviderExplicit(t *testing.T) {
	tests := []struct {
		name     string
		provider string
		want     string
		wantErr  bool
	}{
		{name: "MLX", provider: ProviderMLX, want: ProviderMLX},
		{name: "qwen3-asr-rs", provider: ProviderQwen3ASRRS, want: ProviderQwen3ASRRS},
		{name: "faster whisper", provider: ProviderFasterWhisper, want: ProviderFasterWhisper},
		{name: "invalid", provider: "unknown", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.Default()
			cfg.ASR.Provider = tt.provider
			got, err := ResolveProvider(cfg)
			if tt.wantErr {
				if err == nil {
					t.Fatal("ResolveProvider() error = nil, want an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("ResolveProvider() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("ResolveProvider() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFasterWhisperRequested(t *testing.T) {
	cfg := config.Default()
	if fasterWhisperRequested(cfg) {
		t.Fatal("fasterWhisperRequested(default) = true, want false")
	}
	cfg.ASR.Model = "faster-whisper/base"
	if !fasterWhisperRequested(cfg) {
		t.Fatal("fasterWhisperRequested(faster-whisper model) = false, want true")
	}
}
