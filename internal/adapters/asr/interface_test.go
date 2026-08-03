package asr

import (
	"context"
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

func TestSelectProviderUsesExplicitProvider(t *testing.T) {
	cfg := config.Default()
	cfg.ASR.Provider = ProviderFasterWhisper
	got, err := SelectProvider(context.Background(), cfg)
	if err != nil {
		t.Fatalf("SelectProvider() error = %v", err)
	}
	if got != ProviderFasterWhisper {
		t.Fatalf("SelectProvider() = %q, want %q", got, ProviderFasterWhisper)
	}
}

func TestSelectAutoProviderUsesHostOS(t *testing.T) {
	tests := []struct {
		goos string
		want string
	}{
		{goos: "darwin", want: ProviderMLX},
		{goos: "linux", want: ProviderQwen3ASRRS},
		{goos: "windows", want: ProviderFasterWhisper},
	}
	for _, tt := range tests {
		t.Run(tt.goos, func(t *testing.T) {
			if got := selectAutoProvider(tt.goos); got != tt.want {
				t.Fatalf("selectAutoProvider(%q) = %q, want %q", tt.goos, got, tt.want)
			}
		})
	}
}
