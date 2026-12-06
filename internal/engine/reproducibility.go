package engine

import (
	"fmt"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	libc "github.com/wopox1337/go-amxx-compiler/internal/cabi"
)

// Reproducibility controls environment-dependent values embedded in artifacts.
// Its zero value preserves the historical compiler behavior.
type Reproducibility struct {
	Timestamp *time.Time
	Paths     []PathPrefix
}

// PathPrefix replaces a filesystem path prefix in embedded file names, not in
// file lookups or diagnostics. From is an absolute host path; To is a logical,
// slash-separated path (or empty to strip the prefix).
type PathPrefix struct {
	From string
	To   string
}

// ParseEpoch accepts SOURCE_DATE_EPOCH values representable by the compiler's
// four-digit date format, using UTC rather than the host's local time zone.
func ParseEpoch(value string) (time.Time, error) {
	n, err := strconv.ParseUint(value, 10, 64)
	if err != nil || n > 253402300799 {
		return time.Time{}, fmt.Errorf("expected integer seconds from 0 to 253402300799")
	}
	return time.Unix(int64(n), 0).UTC(), nil
}

// ParsePathPrefix resolves relative source prefixes against the invocation cwd.
func ParsePathPrefix(value string) (PathPrefix, error) {
	from, to, ok := strings.Cut(value, "=")
	if !ok || from == "" || strings.ContainsAny(from, "\x00\r\n") || strings.ContainsAny(to, "\\\x00\r\n") {
		return PathPrefix{}, fmt.Errorf("expected FROM=TO with a nonempty source prefix and a slash-separated destination")
	}
	abs, err := filepath.Abs(from)
	if err != nil {
		return PathPrefix{}, err
	}
	return PathPrefix{From: abs, To: to}, nil
}

func (tls *compilerContext) artifactName(name string) (string, bool) {
	if tls.input != nil && name != "" {
		// Embedded paths in virtual mode already refer to the caller's tree,
		// not to the current working directory.
		return path.Clean(strings.ReplaceAll(name, "\\", "/")), true
	}
	maps := tls.reproducibility.Paths
	if len(maps) == 0 || name == "" {
		return name, false
	}
	if name == tls.temporarySource {
		return "<pawn-input>", true
	}
	abs, err := filepath.Abs(tls.hostPath(name))
	if err != nil {
		return name, false
	}
	var winner *PathPrefix
	var suffix string
	for i := range maps {
		prefix := &maps[i]
		rel, err := filepath.Rel(prefix.From, abs)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		if winner == nil || len(prefix.From) >= len(winner.From) {
			winner, suffix = prefix, filepath.ToSlash(rel)
		}
	}
	if winner == nil {
		return name, false
	}
	return path.Join(winner.To, suffix), true
}

func mappedSourceMacro(tls *compilerContext, value uintptr, stripPath int32) bool {
	// After #include the C core passes the spelling from the directive (e.g.
	// "helper.inc"). Map the resolved name, but keep the historical spelling
	// when no rule applies.
	if stripPath == 0 {
		value = tls.state.inpfname
	}
	return mappedFileMacro(tls, "__FILE__", value)
}

func mappedFileMacro(tls *compilerContext, macro string, value uintptr) bool {
	name, mapped := tls.artifactName(libc.GoString(value))
	if mapped {
		escape := byte(tls.state.sc_ctrlchar)
		if tls.state.sc_status == statIDLE {
			escape = byte(tls.state.sc_ctrlchar_org)
		}
		if escape != 0 {
			esc := string([]byte{escape})
			name = strings.NewReplacer(esc, esc+esc, `"`, esc+`"`).Replace(name)
		}
		defineString(tls, macro, `"`+name+`"`)
	}
	return mapped
}

func writeListingPath(tls *compilerContext, value uintptr) {
	name, mapped := tls.artifactName(libc.GoString(value))
	if !mapped {
		pc_writeasm(tls, tls.state.outf, value)
		return
	}
	mappedName := compilerString(tls, name)
	defer libc.Xfree(tls.TLS, mappedName)
	pc_writeasm(tls, tls.state.outf, mappedName)
}
