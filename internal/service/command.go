package service

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"video2md/pkg/logger"
)

func RunCommand(ctx context.Context, dir, name string, args ...string) error {
	output, err := CommandOutput(ctx, dir, name, args...)
	if err != nil {
		if strings.TrimSpace(output) != "" {
			return fmt.Errorf("%w: %s", err, strings.TrimSpace(output))
		}
		return err
	}
	return nil
}

func CommandOutput(ctx context.Context, dir, name string, args ...string) (string, error) {
	return commandOutput(ctx, dir, name, true, args...)
}

// CommandOutputSensitive captures command output for the caller but never
// copies it into logs. Use it for commands whose stdout/stderr may contain
// cookies, signed URLs, access tokens or other transient credentials.
func CommandOutputSensitive(ctx context.Context, dir, name string, args ...string) (string, error) {
	return commandOutput(ctx, dir, name, false, args...)
}

func commandOutput(ctx context.Context, dir, name string, logOutput bool, args ...string) (string, error) {
	started := time.Now()
	logger.FromContext(ctx).Info("command start", map[string]any{
		"command": name,
		"args":    redactCommandArgs(args),
		"dir":     dir,
	})
	cmd := exec.CommandContext(ctx, name, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = os.Environ()
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	output := buf.String()
	fields := map[string]any{
		"command":      name,
		"elapsed_ms":   time.Since(started).Milliseconds(),
		"output_bytes": len(output),
	}
	if err != nil {
		fields["error"] = err.Error()
		if logOutput && strings.TrimSpace(output) != "" {
			fields["output_tail"] = outputTail(output)
		}
		logger.FromContext(ctx).Error("command error", fields)
		return output, err
	}
	if logOutput && strings.TrimSpace(output) != "" {
		fields["output_tail"] = outputTail(output)
	}
	logger.FromContext(ctx).Info("command end", fields)
	return output, nil
}

func RunCommandStreaming(ctx context.Context, dir, name string, args ...string) (string, error) {
	started := time.Now()
	log := logger.FromContext(ctx)
	log.Info("command start", map[string]any{
		"command": name,
		"args":    redactCommandArgs(args),
		"dir":     dir,
		"mode":    "stream",
	})

	cmd := exec.CommandContext(ctx, name, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = os.Environ()

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}

	var buf bytes.Buffer
	var mu sync.Mutex
	var wg sync.WaitGroup
	consume := func(stream string, r io.Reader) {
		defer wg.Done()
		scanner := bufio.NewScanner(r)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for scanner.Scan() {
			line := scanner.Text()
			mu.Lock()
			buf.WriteString(line)
			buf.WriteByte('\n')
			mu.Unlock()
			if strings.TrimSpace(line) != "" {
				log.Info("command output", map[string]any{
					"command": name,
					"stream":  stream,
					"line":    line,
				})
			}
		}
		if err := scanner.Err(); err != nil {
			log.Warn("command output scan error", map[string]any{
				"command": name,
				"stream":  stream,
				"error":   err.Error(),
			})
		}
	}

	wg.Add(2)
	go consume("stdout", stdout)
	go consume("stderr", stderr)

	err = cmd.Wait()
	wg.Wait()

	output := buf.String()
	fields := map[string]any{
		"command":      name,
		"elapsed_ms":   time.Since(started).Milliseconds(),
		"output_bytes": len(output),
	}
	if strings.TrimSpace(output) != "" {
		fields["output_tail"] = outputTail(output)
	}
	if err != nil {
		fields["error"] = err.Error()
		log.Error("command error", fields)
		return output, err
	}
	log.Info("command end", fields)
	return output, nil
}

func outputTail(output string) string {
	output = strings.TrimSpace(output)
	const max = 4096
	if len(output) <= max {
		return output
	}
	return output[len(output)-max:]
}

func VenvBinary(venvPath, name string) string {
	if strings.TrimSpace(venvPath) == "" {
		return ""
	}
	path := filepath.Join(venvPath, "bin", name)
	if FileExists(path) {
		return path
	}
	return ""
}

// PythonModuleCommand builds a command that runs a Python module from the
// configured virtual environment. Running modules through the environment's
// Python interpreter avoids console-script shebangs becoming invalid when a
// virtual environment is moved or renamed.
func PythonModuleCommand(venvPath, module, fallback string, args ...string) (string, []string) {
	if python := VenvBinary(venvPath, "python"); python != "" {
		moduleArgs := make([]string, 0, len(args)+2)
		moduleArgs = append(moduleArgs, "-m", module)
		moduleArgs = append(moduleArgs, args...)
		return python, moduleArgs
	}
	return fallback, args
}

func CheckPythonVersion(ctx context.Context, binary string) error {
	return RunCommand(ctx, "", binary, "-c", "import sys; sys.exit(0 if sys.version_info >= (3, 10) else 1)")
}
