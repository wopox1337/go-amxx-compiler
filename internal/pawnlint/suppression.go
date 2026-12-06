package pawnlint

import (
	"fmt"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

const disableNextLine = "pawnlint-disable-next-line"

func (c *Context) readSuppressions(known map[RuleID]bool, out *[]Finding) {
	src := c.Tree.Lexed.Source
	for _, t := range c.Tree.Lexed.Items {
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
		if len(fields) == 0 || fields[0] != disableNextLine {
			continue
		}
		list, reason, _ := strings.Cut(strings.TrimSpace(strings.TrimPrefix(value, disableNextLine)), "--")
		list = strings.TrimSpace(list)
		ids := map[RuleID]bool{}
		msg := ""
		if list == "" || strings.TrimSpace(reason) == "" {
			msg = "expected rule IDs and a reason: // " + disableNextLine + " category.rule -- reason"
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
			*out = append(*out, c.finding(SuppressionDiagnostic, Warning, t.Span, msg))
		} else {
			c.muted[pos.Line+1] = ids
		}
	}
}
