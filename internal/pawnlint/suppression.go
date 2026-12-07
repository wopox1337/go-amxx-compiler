package pawnlint

import (
	"fmt"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

const (
	disableNextLine = "pawnlint-disable-next-line"
	disableFile     = "pawnlint-disable-file"
)

func (c *Context) suppressed(span syntax.Span) bool {
	return c.fileMute[c.rule] || c.muted[c.position(span.Start).Line][c.rule]
}

func (c *Context) readSuppressions(known map[RuleID]bool, out *[]Finding) {
	src := c.Tree.Lexed.Source
	header := true
	for _, t := range c.Tree.Lexed.Items {
		// File directives are only valid before code or preprocessor
		// directives. A continued physical line isn't a safe header.
		if !t.Kind.IsTrivia() || t.Kind == syntax.LineContinuation {
			header = false
		}
		if t.Kind != syntax.LineComment || !c.eligible(t.Span) {
			continue
		}
		pos := c.position(t.Start)
		prefix := string(src[t.Start-pos.Column+1 : t.Start])
		if strings.Trim(strings.TrimPrefix(prefix, "\ufeff"), " \t") != "" {
			continue
		}
		value := strings.TrimSpace(string(src[t.Start+2 : t.End]))
		fields := strings.Fields(value)
		if len(fields) == 0 || (fields[0] != disableNextLine && fields[0] != disableFile) {
			continue
		}
		directive := fields[0]
		list, reason, _ := strings.Cut(strings.TrimSpace(strings.TrimPrefix(value, directive)), "--")
		list = strings.TrimSpace(list)
		ids := map[RuleID]bool{}
		msg := ""
		if directive == disableFile && !header {
			msg = disableFile + " must appear in the leading comment header before code or preprocessor directives"
		} else if list == "" || strings.TrimSpace(reason) == "" {
			msg = "expected rule IDs and a reason: // " + directive + " category.rule -- reason"
		} else {
			for _, name := range strings.Split(list, ",") {
				id := RuleID(strings.TrimSpace(name))
				if !known[id] {
					msg = fmt.Sprintf("unknown suppression rule %q", id)
					break
				}
				if ids[id] {
					msg = fmt.Sprintf("duplicate suppression rule %q", id)
					break
				}
				ids[id] = true
			}
		}
		if msg != "" {
			if out != nil {
				if !c.reserveFinding() {
					return
				}
				*out = append(*out, c.finding(SuppressionDiagnostic, Warning, t.Span, msg))
			}
		} else if directive == disableFile {
			if c.fileMute == nil {
				c.fileMute = map[RuleID]bool{}
			}
			for id := range ids {
				c.fileMute[id] = true
			}
		} else {
			c.muted[pos.Line+1] = ids
		}
	}
}
