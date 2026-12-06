package batch

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/wopox1337/go-amxx-compiler/internal/console"
)

type Legacy struct {
	Executable, Directory string
	Input                 io.Reader
	Stdout, Stderr        io.Writer
	Terminal              bool
}

func (l Legacy) runUnix(ctx context.Context, sources []string) int {
	if len(sources) == 0 {
		names, err := Discover(l.Directory, false, false)
		if err != nil {
			fmt.Fprintln(l.Stderr, err)
			return 1
		}
		for _, name := range names {
			sources = append(sources, filepath.Base(name))
		}
		if len(sources) == 0 {
			sources = []string{"*.sma"}
		}
	}
	if err := os.Mkdir(filepath.Join(l.Directory, "compiled"), 0o777); err != nil && !errors.Is(err, os.ErrExist) {
		fmt.Fprintln(l.Stderr, err)
		return 1
	}
	log, err := os.CreateTemp("", "amxx-compile-*.log")
	if err != nil {
		fmt.Fprintln(l.Stderr, err)
		return 1
	}
	defer os.Remove(log.Name())
	defer log.Close()

	compiler := filepath.Join(l.Directory, CompilerName())
	for _, name := range sources {
		fmt.Fprintf(l.Stdout, "Compiling %s ...", name)
		destination := filepath.Join("compiled", artifactName(name, Plugin))
		result := RunProcess(ctx, compiler, l.Directory, name, "-o"+destination)
		fmt.Fprint(l.Stderr, result.Stderr)
		if result.Err != nil {
			if ctx.Err() != nil {
				return 130
			}
			fmt.Fprintln(l.Stderr, result.Err)
		}
		if _, err := log.WriteString(result.Stdout); err != nil {
			fmt.Fprintln(l.Stderr, err)
			return 1
		}
		fmt.Fprintln(l.Stdout, "done")
	}
	if err := log.Close(); err != nil {
		fmt.Fprintln(l.Stderr, err)
		return 1
	}
	if err := ShowLog(ctx, log.Name(), l.Directory, l.Input, l.Stdout, l.Stderr, l.Terminal); err != nil {
		if ctx.Err() != nil {
			return 130
		}
		fmt.Fprintln(l.Stderr, err)
		return 1
	}
	return 0
}

type ageCache interface {
	age(string) int32
	set(string, int32)
}

func (l Legacy) runWindows(ctx context.Context, sources []string, cache ageCache) int {
	out := console.TextWriter{Writer: l.Stdout}
	fmt.Fprint(out, "//AMXXPC compile.exe\n// by the AMX Mod X Dev Team\n\n")
	exit := func() int {
		fmt.Fprint(out, "\nPress enter to exit ...")
		_, _ = bufio.NewReader(l.Input).ReadString('\n')
		return 0
	}

	dir := filepath.Dir(l.Executable)
	compiler := filepath.Join(dir, CompilerName())
	if !IsFile(compiler) {
		fmt.Fprintf(out, "// Could not find %s\n", CompilerName())
		return exit()
	}
	_ = os.Mkdir(filepath.Join(dir, "compiled"), 0o777)
	if len(sources) == 0 {
		names, _ := Discover(l.Directory, true, true)
		for _, name := range names {
			sources = append(sources, filepath.Base(name))
		}
		if len(sources) == 0 {
			fmt.Fprintln(out, "// No file found.")
		}
	}

	for _, name := range sources {
		original := absoluteFrom(l.Directory, name)
		if !IsFile(original) {
			fmt.Fprint(out, "\n// File not found.\n")
			continue
		}
		basename := filepath.Base(name)
		fmt.Fprintf(out, "\n//// %s\n", basename)
		destination := filepath.Join(filepath.Dir(name), "compiled", artifactName(name, Plugin))
		if IsFile(absoluteFrom(l.Directory, destination)) && cache.age(basename) == dosAge(original) {
			fmt.Fprint(out, "// Already compiled.\n// ----------------------------------------\n")
			continue
		}
		source := name
		if basename == name {
			source = filepath.Join(dir, basename)
		}
		result := RunProcess(ctx, compiler, l.Directory, source, "-o"+destination)
		if result.Err != nil {
			if ctx.Err() != nil {
				return 130
			}
			fmt.Fprintln(out, "// Internal error.")
			return exit()
		}
		report := strings.ReplaceAll(result.Stdout, "\r\n", "\n")
		lines := strings.Split(strings.TrimSuffix(report, "\n"), "\n")
		for _, line := range lines[min(3, len(lines)):] {
			fmt.Fprintln(out, "// "+line)
		}
		seconds := float64(result.Duration.Round(10*time.Millisecond)) / float64(time.Second)
		fmt.Fprintf(out, "//\n// Compilation Time: %s sec\n// ----------------------------------------\n", strconv.FormatFloat(seconds, 'f', -1, 64))
		cache.set(basename, dosAge(original))
	}
	return exit()
}

func dosAge(path string) int32 {
	info, err := os.Stat(path)
	if err != nil {
		return -1
	}
	t := info.ModTime().Local()
	year := t.Year() - 1980
	if year < 0 || year > 127 {
		return -1
	}
	return int32(year<<25 | int(t.Month())<<21 | t.Day()<<16 | t.Hour()<<11 | t.Minute()<<5 | t.Second()/2)
}
