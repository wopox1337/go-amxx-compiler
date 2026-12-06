package batch

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Mode selects the compiler artifact.
type Mode uint8

const (
	Plugin Mode = iota
	Assembly
	Listing
)

func artifactName(source string, mode Mode) string {
	name := filepath.Base(source)
	ext := [...]string{".amxx", ".asm", ".lst"}[mode]
	return strings.TrimSuffix(name, filepath.Ext(name)) + ext
}

type Options struct {
	Directory, Output, Prefix string
	Includes, Extra           []string
	Debug, Compact            string
	WarningsAsErrors          bool
	Mode                      Mode
}

type Job struct {
	Directory string
	Source    string
	Target    string
	options   Options
}

func (o Options) Plan(sources []string) ([]Job, error) {
	if len(sources) == 0 {
		return nil, errors.New("select at least one source file")
	}
	if o.Mode > Listing {
		return nil, errors.New("invalid output mode")
	}
	for _, arg := range o.Extra {
		// The driver owns the output location, mode and working directory.
		if strings.HasPrefix(arg, "-o") || strings.HasPrefix(arg, "-a") ||
			strings.HasPrefix(arg, "-l") || strings.HasPrefix(arg, "-D") ||
			strings.HasPrefix(arg, "/") || strings.HasPrefix(arg, "@") ||
			!strings.HasPrefix(arg, "-") && !strings.Contains(arg, "=") {
			return nil, fmt.Errorf("unsupported extra argument %q", arg)
		}
	}
	directory, err := filepath.Abs(o.Directory)
	if err != nil {
		return nil, err
	}
	targetDir := o.Output
	if targetDir == "" {
		targetDir = "compiled"
	}
	targetDir = absoluteFrom(directory, targetDir)

	set := make(map[string]string, len(sources))
	jobs := make([]Job, 0, len(sources))
	for _, name := range sources {
		source := absoluteFrom(directory, name)
		if !IsFile(source) {
			return nil, fmt.Errorf("source file not found: %s", source)
		}
		target := filepath.Join(targetDir, artifactName(source, o.Mode))
		key := strings.ToLower(target)
		if conflict, ok := set[key]; ok {
			return nil, fmt.Errorf("%s and %s would write the same output", conflict, source)
		}
		set[key] = source
		jobs = append(jobs, Job{Directory: directory, Source: source, Target: target, options: o})
	}
	return jobs, nil
}

// Build stages the artifact on the destination filesystem. A failing or
// canceled worker cannot replace an existing plugin with a partial output.
func (j Job) Build(ctx context.Context, executable string) ProcessResult {
	if err := ctx.Err(); err != nil {
		return ProcessResult{Err: err}
	}
	dir := filepath.Dir(j.Target)
	if err := os.MkdirAll(dir, 0o777); err != nil {
		return ProcessResult{Err: err}
	}
	staging, err := os.MkdirTemp(dir, ".compile-*")
	if err != nil {
		return ProcessResult{Err: err}
	}
	defer os.RemoveAll(staging)
	output := filepath.Join(staging, filepath.Base(j.Target))
	result := RunProcess(ctx, executable, j.Directory, j.arguments(output)...)
	if result.Err == nil && result.ExitCode == 0 {
		result.Err = ctx.Err()
		if result.Err == nil {
			result.Err = os.Rename(output, j.Target)
		}
	}
	return result
}

func (j Job) arguments(output string) []string {
	source := j.Source
	if relative, err := filepath.Rel(j.Directory, source); err == nil && !strings.HasPrefix(relative, "-") && !strings.HasPrefix(relative, "@") {
		source = relative
	}
	args := []string{WorkerFlag, source}
	o := j.options
	for _, dir := range o.Includes {
		args = append(args, "-i"+dir)
	}
	if o.Prefix != "" {
		args = append(args, "-p"+o.Prefix)
	}
	if o.Debug != "" {
		args = append(args, "-d"+o.Debug)
	}
	if o.Compact != "" {
		args = append(args, "-C"+o.Compact)
	}
	if o.WarningsAsErrors {
		args = append(args, "-E")
	}
	args = append(args, o.Extra...)
	switch o.Mode {
	case Assembly:
		args = append(args, "-a")
	case Listing:
		args = append(args, "-l")
	}
	return append(args, "-o"+output)
}

func absoluteFrom(base, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(base, path)
}
