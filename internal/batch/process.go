// Package batch discovers Pawn sources and runs compiler jobs.
package batch

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const WorkerFlag = "--amxxpc-worker"

// ProcessResult holds the captured streams and status of a compiler process.
// Err is reserved for cancellation and failures to invoke the compiler.
type ProcessResult struct {
	Stdout, Stderr string
	Duration       time.Duration
	ExitCode       int
	Err            error
}

func RunProcess(ctx context.Context, executable, directory string, args ...string) ProcessResult {
	start := time.Now()
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Dir = directory
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	result := ProcessResult{Stdout: stdout.String(), Stderr: stderr.String(), Duration: time.Since(start)}
	var exit *exec.ExitError
	switch {
	case ctx.Err() != nil:
		result.Err = ctx.Err()
	case errors.As(err, &exit):
		result.ExitCode = exit.ExitCode()
	default:
		result.Err = err
	}
	return result
}

// Discover finds regular Pawn files in one directory. The caller chooses
// whether to include dotfiles and whether to fold extension case.
func Discover(directory string, hidden, foldCase bool) ([]string, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, entry := range entries {
		name := entry.Name()
		ext := filepath.Ext(name)
		if foldCase {
			ext = strings.ToLower(ext)
		}
		if ext != ".sma" || !hidden && strings.HasPrefix(name, ".") {
			continue
		}
		path := filepath.Join(directory, name)
		if IsFile(path) {
			files = append(files, path)
		}
	}
	return files, nil
}

func IsFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func CompilerName() string {
	if runtime.GOOS == "windows" {
		return "amxxpc.exe"
	}
	return "amxxpc"
}

// ShowLog opens the legacy Unix pager on a terminal and emits its input on a
// redirected stream. The latter also serves as a fallback without less.
func ShowLog(ctx context.Context, path, directory string, input io.Reader, stdout, stderr io.Writer, terminal bool) error {
	if terminal {
		if pager, err := exec.LookPath("less"); err == nil {
			cmd := exec.CommandContext(ctx, pager, path)
			cmd.Dir, cmd.Stdin, cmd.Stdout, cmd.Stderr = directory, input, stdout, stderr
			return cmd.Run()
		}
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = io.Copy(stdout, file)
	return err
}
