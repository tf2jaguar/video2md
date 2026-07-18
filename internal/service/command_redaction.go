package service

import "strings"

var sensitiveCommandFlags = map[string]string{
	"--cookies":              "<redacted-cookie-file>",
	"--cookies-from-browser": "<redacted-browser-profile>",
	"--proxy":                "<redacted-proxy>",
	"--username":             "<redacted>",
	"--password":             "<redacted>",
	"--video-password":       "<redacted>",
	"--add-header":           "<redacted-header>",
}

func redactCommandArgs(args []string) []string {
	redacted := append([]string(nil), args...)
	for i := 0; i < len(redacted); i++ {
		arg := redacted[i]
		if replacement, ok := sensitiveCommandFlags[arg]; ok {
			if i+1 < len(redacted) {
				redacted[i+1] = replacement
				i++
			}
			continue
		}
		for flag, replacement := range sensitiveCommandFlags {
			if strings.HasPrefix(arg, flag+"=") {
				redacted[i] = flag + "=" + replacement
				break
			}
		}
	}
	return redacted
}
