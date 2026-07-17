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
