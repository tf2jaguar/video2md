package graph

import (
	"fmt"
	"time"

	"video2md/pkg/config"
)

type Platform string

const (
	PlatformYouTube  Platform = "youtube"
	PlatformLocal    Platform = "local"
	PlatformDouyin   Platform = "douyin"
	PlatformTikTok   Platform = "tiktok"
	PlatformBilibili Platform = "bilibili"
	PlatformUnknown  Platform = "unknown"
)

type Input struct {
	Source string
}

type Task struct {
	Platform     Platform
	ResourceID   string
	CanonicalURL string
	Title        string
}

type AudioState struct {
	CacheHit         bool
	AudioReady       bool
	AudioPath        string
	IntermediatePath string
	Language         string
	Metadata         Metadata
}

type Metadata struct {
	ID       string
	Title    string
	Uploader string
	Duration float64
	Language string
	Webpage  string
}

type TranscriptionState struct {
	CacheHit bool
	TextPath string
	Text     string
}

type OptimizationState struct {
	CacheHit     bool
	MarkdownPath string
}

type OutputState struct {
	CompletedAt time.Time
}

type Context struct {
	TraceID       string
	Input         Input
	Config        config.Config
	Task          Task
	Audio         AudioState
	Transcription TranscriptionState
	Optimization  OptimizationState
	Output        OutputState
	Warnings      []string
}

func (c *Context) Clone() *Context {
	if c == nil {
		return &Context{}
	}
	next := *c
	next.Warnings = append([]string(nil), c.Warnings...)
	return &next
}

func (c *Context) AddWarning(format string, args ...any) {
	c.Warnings = append(c.Warnings, fmt.Sprintf(format, args...))
}

func (c *Context) GetTraceID() string {
	if c == nil {
		return ""
	}
	return c.TraceID
}

func NewTraceID() string {
	return fmt.Sprintf("video2md-%d", time.Now().UnixNano())
}
