package service

import (
	"encoding/json"
	"os"
	"path/filepath"

	"video2md/internal/graph"
)

type CacheService struct {
	cacheDir  string
	outputDir string
}

func NewCacheService(cacheDir, outputDir string) CacheService {
	return CacheService{cacheDir: cacheDir, outputDir: outputDir}
}

func (s CacheService) AudioPath(platform, id string) string {
	return filepath.Join(s.cacheDir, platform+"_"+id+".mp3")
}

func (s CacheService) MetadataPath(platform, id string) string {
	return filepath.Join(s.cacheDir, platform+"_"+id+".metadata.json")
}

func (s CacheService) TranscriptPath(platform, id string) string {
	return filepath.Join(s.outputDir, platform+"_"+id+".txt")
}

func (s CacheService) OptimizedPath(platform, id, suffix string) string {
	if suffix == "" {
		suffix = "_optimized"
	}
	return filepath.Join(s.outputDir, platform+"_"+id+suffix+".md")
}

func (s CacheService) ReadMetadata(platform, id string) (graph.Metadata, error) {
	raw, err := os.ReadFile(s.MetadataPath(platform, id))
	if err != nil {
		return graph.Metadata{}, err
	}
	var meta graph.Metadata
	if err := json.Unmarshal(raw, &meta); err != nil {
		return graph.Metadata{}, err
	}
	return meta, nil
}

func (s CacheService) WriteMetadata(platform, id string, meta graph.Metadata) error {
	if err := os.MkdirAll(s.cacheDir, 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.MetadataPath(platform, id), raw, 0o644)
}

func FileExists(path string) bool {
	if path == "" {
		return false
	}
	stat, err := os.Stat(path)
	return err == nil && !stat.IsDir()
}

func NonEmptyFileExists(path string) bool {
	if path == "" {
		return false
	}
	stat, err := os.Stat(path)
	return err == nil && !stat.IsDir() && stat.Size() > 0
}
