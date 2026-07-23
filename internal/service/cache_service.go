package service

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"video2md/internal/graph"
)

type CacheService struct {
	cacheDir  string
	outputDir string
}

func NewCacheService(cacheDir, outputDir string) CacheService {
	return CacheService{cacheDir: cacheDir, outputDir: outputDir}
}

func PlatformPrefix(platform string) string {
	switch strings.ToLower(strings.TrimSpace(platform)) {
	case "youtube":
		return "ytb"
	case "douyin":
		return "dy"
	default:
		return platform
	}
}

func (s CacheService) AudioPath(platform, id string) string {
	return filepath.Join(s.cacheDir, PlatformPrefix(platform)+"_"+id+".mp3")
}

func (s CacheService) MetadataPath(platform, id string) string {
	return filepath.Join(s.cacheDir, PlatformPrefix(platform)+"_"+id+".metadata.json")
}

func (s CacheService) TranscriptPath(platform, id string) string {
	return filepath.Join(s.outputDir, PlatformPrefix(platform)+"_"+id+".txt")
}

func (s CacheService) OptimizedPath(platform, id, suffix string) string {
	if suffix == "" {
		suffix = "_optimized"
	}
	return filepath.Join(s.outputDir, PlatformPrefix(platform)+"_"+id+suffix+".md")
}

func (s CacheService) OptimizedIndexPath(platform, id string) string {
	return filepath.Join(s.cacheDir, PlatformPrefix(platform)+"_"+id+".optimized.json")
}

func (s CacheService) CachedOptimizedPath(platform, id string) string {
	raw, err := os.ReadFile(s.OptimizedIndexPath(platform, id))
	if err != nil {
		return ""
	}
	var index struct {
		Filename string `json:"filename"`
	}
	if json.Unmarshal(raw, &index) != nil || index.Filename == "" || filepath.Base(index.Filename) != index.Filename {
		return ""
	}
	path := filepath.Join(s.outputDir, index.Filename)
	if !NonEmptyFileExists(path) {
		return ""
	}
	return path
}

// FinalizeOptimizedMarkdown renames the temporary output to the resource-ID-
// and title-based filename exposed to users, then records the cache mapping.
func (s CacheService) FinalizeOptimizedMarkdown(platform, id, temporaryPath string) (string, error) {
	raw, err := os.ReadFile(temporaryPath)
	if err != nil {
		return temporaryPath, err
	}
	title := MarkdownTitle(string(raw))
	if title == "" {
		return temporaryPath, fmt.Errorf("LLM output has no level-one Markdown title")
	}

	prefix := PlatformPrefix(platform)
	filenamePrefix := prefix + "_" + id + "_"
	titleMaxBytes := 220 - len([]byte(filenamePrefix)) - len(".md")
	filename := filenamePrefix + sanitizeFilename(title, titleMaxBytes) + ".md"
	finalPath := filepath.Join(s.outputDir, filename)
	if finalPath != temporaryPath {
		if err := os.Rename(temporaryPath, finalPath); err != nil {
			return temporaryPath, err
		}
	}

	if err := os.MkdirAll(s.cacheDir, 0o755); err != nil {
		return finalPath, err
	}
	index, err := json.Marshal(struct {
		Filename string `json:"filename"`
	}{Filename: filename})
	if err != nil {
		return finalPath, err
	}
	if err := os.WriteFile(s.OptimizedIndexPath(platform, id), index, 0o644); err != nil {
		return finalPath, err
	}
	return finalPath, nil
}

func MarkdownTitle(markdown string) string {
	for _, line := range strings.Split(markdown, "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
		if !strings.HasPrefix(line, "# ") {
			continue
		}
		title := strings.TrimSpace(strings.TrimPrefix(line, "# "))
		title = strings.TrimSpace(strings.TrimRight(title, "#"))
		if title != "" {
			return title
		}
	}
	return ""
}

func sanitizeFilename(name string, maxBytes int) string {
	var b strings.Builder
	lastWasReplacement := false
	for _, r := range strings.TrimSpace(name) {
		invalid := unicode.IsControl(r) || strings.ContainsRune(`/\\:*?"<>|`, r)
		if invalid {
			if !lastWasReplacement {
				b.WriteRune('-')
				lastWasReplacement = true
			}
			continue
		}
		b.WriteRune(r)
		lastWasReplacement = false
	}
	cleaned := strings.Trim(b.String(), " .-")
	for len([]byte(cleaned)) > maxBytes {
		_, size := utf8.DecodeLastRuneInString(cleaned)
		cleaned = cleaned[:len(cleaned)-size]
	}
	cleaned = strings.TrimRight(cleaned, " .")
	if cleaned == "" {
		return "untitled"
	}
	return cleaned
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
