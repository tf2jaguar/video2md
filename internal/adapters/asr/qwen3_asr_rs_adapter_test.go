package asr

import "testing"

func TestQwen3ASRRSOutputParsing(t *testing.T) {
	text, err := qwen3ASRRSText("Language: Chinese\nText: 你好，世界\n")
	if err != nil {
		t.Fatalf("qwen3ASRRSText() error = %v", err)
	}
	if text != "你好，世界" {
		t.Fatalf("qwen3ASRRSText() = %q", text)
	}
	if _, err := qwen3ASRRSText("Language: Chinese\n"); err == nil {
		t.Fatal("qwen3ASRRSText() error = nil, want error")
	}
}

func TestQwen3ASRRSLanguage(t *testing.T) {
	for input, want := range map[string]string{
		"auto": "",
		"zh":   "chinese",
		"en":   "english",
		"ja":   "ja",
	} {
		if got := qwen3ASRRSLanguage(input); got != want {
			t.Errorf("qwen3ASRRSLanguage(%q) = %q, want %q", input, got, want)
		}
	}
}
