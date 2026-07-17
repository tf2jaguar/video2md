package downloader

import (
	"context"
	"os"
	"path/filepath"

	"video2md/internal/service"
	"video2md/pkg/config"
)

type Base struct {
	cfg config.Config
}

func NewBase(cfg config.Config) Base {
	return Base{cfg: cfg}
}

func (b Base) ytDLP(args ...string) (string, []string) {
	return service.PythonModuleCommand(b.cfg.Paths.VenvPath, "yt_dlp", "yt-dlp", args...)
}

func ensureParent(path string) error {
	return os.MkdirAll(filepath.Dir(path), 0o755)
}

func run(ctx context.Context, dir string, name string, args ...string) error {
	return service.RunCommand(ctx, dir, name, args...)
}
