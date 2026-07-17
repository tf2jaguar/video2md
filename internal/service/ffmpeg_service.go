package service

import "context"

func ExtractMP3(ctx context.Context, inputPath, outputPath string) error {
	return RunCommand(ctx, "", "ffmpeg", "-y", "-i", inputPath, "-vn", "-codec:a", "libmp3lame", outputPath)
}
