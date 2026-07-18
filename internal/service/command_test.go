package service

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPythonModuleCommandUsesVenvPython(t *testing.T) {
	venvPath := t.TempDir()
	python := filepath.Join(venvPath, "bin", "python")
	if err := os.MkdirAll(filepath.Dir(python), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(python, []byte("test"), 0o755); err != nil {
		t.Fatal(err)
	}

	name, args := PythonModuleCommand(venvPath, "yt_dlp", "yt-dlp", "--version")
	if name != python {
		t.Fatalf("name = %q, want %q", name, python)
	}
	wantArgs := []string{"-m", "yt_dlp", "--version"}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Fatalf("args = %#v, want %#v", args, wantArgs)
	}
}

func TestPythonModuleCommandFallsBackWithoutVenv(t *testing.T) {
	name, args := PythonModuleCommand("", "yt_dlp", "yt-dlp", "--version")
	if name != "yt-dlp" {
		t.Fatalf("name = %q, want yt-dlp", name)
	}
	wantArgs := []string{"--version"}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Fatalf("args = %#v, want %#v", args, wantArgs)
	}
}

func TestRedactCommandArgs(t *testing.T) {
	args := []string{
		"--cookies", "/Users/example/douyin.txt",
		"--proxy=https://user:password@example.com:443",
		"--cookies-from-browser", "chrome:Default",
		"https://example.com/video",
	}
	got := redactCommandArgs(args)
	want := []string{
		"--cookies", "<redacted-cookie-file>",
		"--proxy=<redacted-proxy>",
		"--cookies-from-browser", "<redacted-browser-profile>",
		"https://example.com/video",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("redacted args = %#v, want %#v", got, want)
	}
	if args[1] != "/Users/example/douyin.txt" {
		t.Fatal("redaction mutated original args")
	}
}
