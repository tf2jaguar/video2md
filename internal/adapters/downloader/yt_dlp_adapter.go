package downloader

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"video2md/internal/graph"
	"video2md/internal/service"
	"video2md/pkg/config"
)

type commandOutputFunc func(context.Context, string, string, ...string) (string, error)

type YTDLP struct {
	Base
	commandOutput commandOutputFunc
}

type ytDLPInfo struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Uploader     string  `json:"uploader"`
	Channel      string  `json:"channel"`
	Duration     float64 `json:"duration"`
	Language     string  `json:"language"`
	WebpageURL   string  `json:"webpage_url"`
	OriginalURL  string  `json:"original_url"`
	Extractor    string  `json:"extractor"`
	ExtractorKey string  `json:"extractor_key"`
	IsLive       bool    `json:"is_live"`
}

type FreshCookiesError struct {
	Platform graph.Platform
}

func (e FreshCookiesError) Error() string {
	return fmt.Sprintf("%s requires fresh browser cookies; open the target in the configured browser or refresh the cookie file", e.Platform)
}

type PermanentError struct {
	Err error
}

func (e PermanentError) Error() string { return e.Err.Error() }
func (e PermanentError) Unwrap() error { return e.Err }

func IsFreshCookiesError(err error) bool {
	var target FreshCookiesError
	return errors.As(err, &target)
}

func IsPermanentError(err error) bool {
	var target PermanentError
	return errors.As(err, &target) || IsFreshCookiesError(err)
}

func NewYTDLP(cfg config.Config) *YTDLP {
	return &YTDLP{
		Base:          NewBase(cfg),
		commandOutput: service.CommandOutputSensitive,
	}
}

func (d *YTDLP) Resolve(ctx context.Context, req Request) (ResolvedMedia, error) {
	operation := []string{
		"--dump-single-json",
		"--skip-download",
		"--quiet",
		"--no-warnings",
	}
	output, err := d.execute(ctx, req.Platform, operation, req.Source, false)
	if err != nil {
		return ResolvedMedia{}, err
	}
	var raw ytDLPInfo
	if err := json.Unmarshal([]byte(strings.TrimSpace(output)), &raw); err != nil {
		return ResolvedMedia{}, fmt.Errorf("parse yt-dlp metadata JSON: %w", err)
	}
	platform := platformFromExtractor(raw.ExtractorKey, raw.Extractor, req.Platform)
	resourceID := strings.TrimSpace(raw.ID)
	if resourceID == "" {
		resourceID = service.StableID(req.Source)
	}
	canonicalURL := firstNonEmpty(raw.WebpageURL, raw.OriginalURL, req.Source)
	metadata := graph.Metadata{
		ID:       resourceID,
		Title:    firstNonEmpty(raw.Title, raw.Description, resourceID),
		Uploader: firstNonEmpty(raw.Uploader, raw.Channel),
		Duration: raw.Duration,
		Language: raw.Language,
		Webpage:  canonicalURL,
	}
	return ResolvedMedia{
		Platform:     platform,
		ResourceID:   resourceID,
		CanonicalURL: canonicalURL,
		Metadata:     metadata,
	}, nil
}

func (d *YTDLP) FetchAudio(ctx context.Context, req Request) (AudioResult, error) {
	if err := ensureParent(req.TargetPath); err != nil {
		return AudioResult{}, err
	}
	base := strings.TrimSuffix(req.TargetPath, filepath.Ext(req.TargetPath))
	operation := []string{
		"-f", "bestaudio/best",
		"-x",
		"--audio-format", "mp3",
		"--audio-quality", "0",
		"-o", base + ".%(ext)s",
	}
	if req.Platform == graph.PlatformDouyin {
		operation = append(operation, "--keep-video", "--force-overwrites")
	}
	if _, err := d.execute(ctx, req.Platform, operation, req.Source, true); err != nil {
		return AudioResult{}, err
	}
	if !service.NonEmptyFileExists(req.TargetPath) {
		return AudioResult{}, fmt.Errorf("yt-dlp finished but audio file was not created: %s", req.TargetPath)
	}
	return AudioResult{AudioPath: req.TargetPath, Metadata: req.Metadata}, nil
}

func (d *YTDLP) FetchVideo(ctx context.Context, req Request) (VideoResult, error) {
	if err := ensureParent(req.TargetPath); err != nil {
		return VideoResult{}, err
	}
	base := strings.TrimSuffix(req.TargetPath, filepath.Ext(req.TargetPath))
	template := base + ".download.%(ext)s"
	operation := []string{
		"-f", "bestvideo*+bestaudio/best",
		"--merge-output-format", "mp4",
		"-o", template,
	}
	if _, err := d.execute(ctx, req.Platform, operation, req.Source, true); err != nil {
		return VideoResult{}, err
	}
	matches, err := filepath.Glob(base + ".download.*")
	if err != nil || len(matches) == 0 {
		return VideoResult{}, fmt.Errorf("downloaded video file not found")
	}
	return VideoResult{VideoPath: matches[0], Metadata: req.Metadata}, nil
}

func (d *YTDLP) execute(ctx context.Context, platform graph.Platform, operation []string, source string, downloading bool) (string, error) {
	variants, browserMode, err := d.policyVariants(platform, downloading)
	if err != nil {
		return "", PermanentError{Err: err}
	}
	var lastOutput string
	var lastErr error
	for variantIndex, policyArgs := range variants {
		attempts := 1
		if browserMode[variantIndex] {
			attempts = 2
		}
		runPolicy := func(argsForPolicy []string) (string, error) {
			var output string
			var runErr error
			for attempt := 0; attempt < attempts; attempt++ {
				args := make([]string, 0, len(argsForPolicy)+len(operation)+1)
				args = append(args, argsForPolicy...)
				args = append(args, operation...)
				args = append(args, source)
				name, commandArgs := d.ytDLP(args...)
				output, runErr = d.commandOutput(ctx, "", name, commandArgs...)
				if runErr == nil {
					return output, nil
				}
				classified := classifyYTDLPError(platform, output, runErr)
				if !IsFreshCookiesError(classified) {
					return output, classified
				}
				runErr = classified
			}
			return output, runErr
		}

		lastOutput, lastErr = runPolicy(policyArgs)
		if lastErr == nil {
			return lastOutput, nil
		}
		if hasOption(policyArgs, "--impersonate") && isImpersonationTransportError(lastOutput, lastErr) {
			lastOutput, lastErr = runPolicy(removeOptionWithValue(policyArgs, "--impersonate"))
			if lastErr == nil {
				return lastOutput, nil
			}
		}
		if !IsFreshCookiesError(lastErr) {
			return lastOutput, lastErr
		}
	}
	return lastOutput, lastErr
}

func isImpersonationTransportError(output string, err error) bool {
	message := strings.ToLower(output + " " + err.Error())
	return strings.Contains(message, "curl: (35)") ||
		strings.Contains(message, "tls connect error") ||
		strings.Contains(message, "openssl_internal:invalid library")
}

func hasOption(args []string, option string) bool {
	for _, arg := range args {
		if arg == option || strings.HasPrefix(arg, option+"=") {
			return true
		}
	}
	return false
}

func removeOptionWithValue(args []string, option string) []string {
	result := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		if args[i] == option {
			i++
			continue
		}
		if strings.HasPrefix(args[i], option+"=") {
			continue
		}
		result = append(result, args[i])
	}
	return result
}

func (d *YTDLP) policyVariants(platform graph.Platform, downloading bool) ([][]string, []bool, error) {
	common := d.commonPolicyArgs(platform, downloading)
	cookie := d.cookieConfig(platform)
	primary, primaryBrowser, err := cookieArgs(cookie)
	if err != nil {
		return nil, nil, err
	}
	variants := [][]string{append(append([]string(nil), common...), primary...)}
	browserModes := []bool{primaryBrowser}
	if cookie.BrowserFallback && strings.EqualFold(cookie.Mode, "file") && strings.TrimSpace(cookie.Browser) != "" {
		fallback := cookie
		fallback.Mode = "browser"
		args, isBrowser, err := cookieArgs(fallback)
		if err != nil {
			return nil, nil, err
		}
		variants = append(variants, append(append([]string(nil), common...), args...))
		browserModes = append(browserModes, isBrowser)
	}
	return variants, browserModes, nil
}

func (d *YTDLP) commonPolicyArgs(platform graph.Platform, downloading bool) []string {
	cfg := d.cfg.Download.YTDLP
	args := make([]string, 0, 16)
	if cfg.NoPlaylist {
		args = append(args, "--no-playlist")
	}
	if cfg.SocketTimeoutSeconds > 0 {
		args = append(args, "--socket-timeout", strconv.Itoa(cfg.SocketTimeoutSeconds))
	}
	if cfg.Proxy != "" {
		args = append(args, "--proxy", cfg.Proxy)
	}
	if downloading {
		args = append(args, "--no-progress")
		if cfg.ConcurrentFragments > 0 {
			args = append(args, "--concurrent-fragments", strconv.Itoa(cfg.ConcurrentFragments))
		}
	}
	if platform == graph.PlatformDouyin || platform == graph.PlatformTikTok {
		if cfg.Impersonate != "" {
			args = append(args, "--impersonate", cfg.Impersonate)
		}
	}
	if platform == graph.PlatformDouyin {
		args = append(args, "--referer", "https://www.douyin.com/")
	}
	return args
}

func (d *YTDLP) cookieConfig(platform graph.Platform) config.CookieConfig {
	switch platform {
	case graph.PlatformDouyin:
		return d.cfg.Download.YTDLP.Cookies.Douyin
	case graph.PlatformTikTok:
		return d.cfg.Download.YTDLP.Cookies.TikTok
	default:
		return d.cfg.Download.YTDLP.Cookies.Default
	}
}

func cookieArgs(cookie config.CookieConfig) ([]string, bool, error) {
	switch strings.ToLower(strings.TrimSpace(cookie.Mode)) {
	case "", "none":
		return nil, false, nil
	case "file":
		if strings.TrimSpace(cookie.File) == "" {
			return nil, false, fmt.Errorf("cookie mode file requires a cookie file path")
		}
		return []string{"--cookies", cookie.File}, false, nil
	case "browser":
		browser := strings.TrimSpace(cookie.Browser)
		if browser == "" {
			return nil, false, fmt.Errorf("cookie mode browser requires a browser name")
		}
		if profile := strings.TrimSpace(cookie.Profile); profile != "" {
			browser += ":" + profile
		}
		return []string{"--cookies-from-browser", browser}, true, nil
	default:
		return nil, false, fmt.Errorf("unsupported cookie mode: %s", cookie.Mode)
	}
}

func classifyYTDLPError(platform graph.Platform, output string, commandErr error) error {
	message := strings.ToLower(output + " " + commandErr.Error())
	if platform == graph.PlatformDouyin && (strings.Contains(message, "fresh cookies") ||
		strings.Contains(message, "cookies are needed") ||
		strings.Contains(message, "failed to parse json") ||
		strings.Contains(message, "web detail json")) {
		return FreshCookiesError{Platform: platform}
	}
	permanentMarkers := []string{
		"unsupported url",
		"drm protected",
		"private video",
		"login required",
		"sign in to confirm",
		"not available in your country",
		"geo-restricted",
		"could not find chrome cookies database",
		"could not find firefox cookies database",
		"failed to decrypt cookies",
		"could not copy chrome cookie database",
	}
	for _, marker := range permanentMarkers {
		if strings.Contains(message, marker) {
			return PermanentError{Err: fmt.Errorf("yt-dlp: %s", outputSummary(output, commandErr))}
		}
	}
	return fmt.Errorf("yt-dlp: %s", outputSummary(output, commandErr))
}

func outputSummary(output string, commandErr error) string {
	text := sanitizeYTDLPOutput(strings.TrimSpace(output))
	const max = 2000
	if len(text) > max {
		text = text[len(text)-max:]
	}
	if text == "" {
		return commandErr.Error()
	}
	return text
}

var (
	jsonCookieRE  = regexp.MustCompile(`(?i)("cookies"\s*:\s*")[^"]*`)
	cookieValueRE = regexp.MustCompile(`(?i)\b(?:sid_tt|sessionid|ttwid|s_v_web_id|cookie)=([^;\s"}]+)`)
	signedURLRE   = regexp.MustCompile(`https?://[^\s"']+\?[^\s"']+`)
)

func sanitizeYTDLPOutput(output string) string {
	output = jsonCookieRE.ReplaceAllString(output, `${1}<redacted>`)
	output = cookieValueRE.ReplaceAllStringFunc(output, func(value string) string {
		if index := strings.IndexByte(value, '='); index >= 0 {
			return value[:index+1] + "<redacted>"
		}
		return "<redacted>"
	})
	output = signedURLRE.ReplaceAllStringFunc(output, func(value string) string {
		if index := strings.IndexByte(value, '?'); index >= 0 {
			return value[:index] + "?<redacted>"
		}
		return value
	})
	return output
}

var platformSlugRE = regexp.MustCompile(`[^a-z0-9]+`)

func platformFromExtractor(key, extractor string, fallback graph.Platform) graph.Platform {
	value := strings.ToLower(firstNonEmpty(key, extractor))
	switch {
	case strings.Contains(value, "youtube"):
		return graph.PlatformYouTube
	case strings.Contains(value, "douyin"):
		return graph.PlatformDouyin
	case strings.Contains(value, "tiktok"):
		return graph.PlatformTikTok
	case strings.Contains(value, "bilibili"):
		return graph.PlatformBilibili
	}
	slug := strings.Trim(platformSlugRE.ReplaceAllString(value, "_"), "_")
	if slug == "" {
		return fallback
	}
	return graph.Platform(slug)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func (d *YTDLP) CacheRequirement(platform graph.Platform) CacheRequirement {
	if platform == graph.PlatformDouyin {
		return CacheWithVideo
	}
	return CacheSingleFile
}

func (d *YTDLP) FallbackSource(req Request) string {
	return ""
}
