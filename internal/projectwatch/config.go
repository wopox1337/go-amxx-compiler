package projectwatch

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/wopox1337/go-amxx-compiler/compiler"
)

const maxConfigBytes = 1 << 20

// Config defines directory roots relative to the config file, a poll
// interval, debounce duration, and the Pawn translation units to watch.
type Config struct {
	Workspace string   `json:"workspace"`
	SDK       string   `json:"sdk"`
	Poll      string   `json:"poll"`
	Debounce  string   `json:"debounce"`
	Timestamp string   `json:"timestamp"`
	Targets   []Target `json:"targets"`
}

// Target exposes virtual compiler options, not raw CLI flags.
type Target struct {
	Name             string              `json:"name"`
	Source           string              `json:"source"`
	IncludeDirs      []string            `json:"include_dirs"`
	Output           compiler.OutputKind `json:"output"`
	Debug            string              `json:"debug"`
	Compact          bool                `json:"compact"`
	WarningsAsErrors bool                `json:"warnings_as_errors"`
	Defines          map[string]int32    `json:"defines"`
}

type Plan struct {
	Workspace, SDK string
	Poll, Debounce time.Duration
	Targets        []TranslationUnit
}

type TranslationUnit struct {
	Name    string
	Request compiler.Request
}

// Load reads and validates a single, bounded JSON config object.
func Load(r io.Reader) (Plan, error) {
	raw, err := io.ReadAll(io.LimitReader(r, maxConfigBytes+1))
	if err != nil {
		return Plan{}, err
	}
	if len(raw) > maxConfigBytes {
		return Plan{}, errors.New("watch config exceeds 1 MiB")
	}
	var cfg Config
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return Plan{}, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return Plan{}, errors.New("watch config must contain only one JSON object")
	}
	return cfg.plan()
}

var identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,62}$`)

func virtualPath(s string) bool {
	return fs.ValidPath(s) && len(s) <= 250 &&
		!strings.ContainsAny(s, "\\\x00\r\n:\"=") && s != ".pawn-sdk" && !strings.HasPrefix(s, ".pawn-sdk/")
}

func (cfg Config) plan() (Plan, error) {
	plan := Plan{Workspace: cfg.Workspace, SDK: cfg.SDK, Poll: 250 * time.Millisecond, Debounce: 200 * time.Millisecond}
	if plan.Workspace == "" {
		plan.Workspace = "."
	}
	if !virtualPath(plan.Workspace) || plan.SDK != "" && !virtualPath(plan.SDK) {
		return Plan{}, errors.New("workspace and sdk must be relative slash-separated directory paths without traversal")
	}
	for _, item := range []struct {
		value, name string
		out         *time.Duration
		minimum     time.Duration
	}{
		{cfg.Poll, "poll", &plan.Poll, 10 * time.Millisecond},
		{cfg.Debounce, "debounce", &plan.Debounce, 0},
	} {
		if item.value == "" {
			continue
		}
		value, err := time.ParseDuration(item.value)
		if err != nil || value < item.minimum || value > 10*time.Minute {
			return Plan{}, fmt.Errorf("%s must be a duration from %s to 10m", item.name, item.minimum)
		}
		*item.out = value
	}
	var timestamp *time.Time
	if cfg.Timestamp != "" {
		parsed, err := time.Parse(time.RFC3339, cfg.Timestamp)
		if err != nil {
			return Plan{}, fmt.Errorf("timestamp: %w", err)
		}
		timestamp = &parsed
	}
	if len(cfg.Targets) < 1 || len(cfg.Targets) > 256 {
		return Plan{}, errors.New("watch config needs between 1 and 256 targets")
	}
	seen := map[string]bool{}
	for _, t := range cfg.Targets {
		if !identifier.MatchString(t.Name) || seen[t.Name] {
			return Plan{}, fmt.Errorf("invalid or duplicate target name %q", t.Name)
		}
		seen[t.Name] = true
		if ext := path.Ext(t.Source); !virtualPath(t.Source) || len(ext) < 2 || ext == path.Base(t.Source) {
			return Plan{}, fmt.Errorf("target %s source must be a relative filename with an extension", t.Name)
		}
		for _, dir := range t.IncludeDirs {
			if !virtualPath(dir) {
				return Plan{}, fmt.Errorf("target %s has invalid include directory %q", t.Name, dir)
			}
		}
		for name := range t.Defines {
			if !identifier.MatchString(name) {
				return Plan{}, fmt.Errorf("target %s has invalid constant name %q", t.Name, name)
			}
		}
		var debug compiler.DebugLevel
		switch t.Debug {
		case "", "default":
			debug = compiler.DebugDefault
		case "none":
			debug = compiler.DebugNone
		case "checks":
			debug = compiler.DebugChecks
		case "symbols":
			debug = compiler.DebugSymbols
		case "no-optimize":
			debug = compiler.DebugNoOptimize
		default:
			return Plan{}, fmt.Errorf("target %s has invalid debug mode %q", t.Name, t.Debug)
		}
		switch t.Output {
		case "", compiler.AMXX, compiler.Assembly, compiler.Listing:
		default:
			return Plan{}, fmt.Errorf("target %s has invalid output %q", t.Name, t.Output)
		}
		plan.Targets = append(plan.Targets, TranslationUnit{t.Name, compiler.Request{
			SourcePath: t.Source, IncludeDirs: t.IncludeDirs, Debug: debug, Output: t.Output,
			Timestamp: timestamp, Compact: t.Compact, WarningsAsErrors: t.WarningsAsErrors, Defines: t.Defines,
		}})
	}
	return plan, nil
}
