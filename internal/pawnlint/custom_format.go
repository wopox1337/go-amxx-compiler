package pawnlint

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/syntax"
)

const formatNativeDirective = "pawnlint-format"

type formatSlots struct {
	firstFormat, firstArgument int // Zero-based source argument indices.
}

// A standalone directive on the previous physical line describes an ordinary
// native declaration. Never guess based on a string literal or any:... alone.
func (c *Context) localFormatContracts() map[syntax.Span]formatSlots {
	if !bytes.Contains(c.Tree.Lexed.Source, []byte(formatNativeDirective)) {
		return nil
	}
	lines := map[int]formatSlots{}
	for _, item := range c.Tree.Lexed.Items {
		if item.Kind != syntax.LineComment || !c.eligible(item.Span) {
			continue
		}
		pos := c.position(item.Start)
		prefix := string(c.Tree.Lexed.Source[item.Start-pos.Column+1 : item.Start])
		if strings.Trim(strings.TrimPrefix(prefix, "\ufeff"), " \t") != "" {
			continue
		}
		args := strings.Fields(strings.TrimPrefix(c.sourceWord(item), "//"))
		if len(args) != 3 || args[0] != formatNativeDirective {
			continue
		}
		format, e1 := strconv.Atoi(args[1])
		start, e2 := strconv.Atoi(args[2])
		if e1 == nil && e2 == nil && format >= 1 && start > format {
			lines[pos.Line+1] = formatSlots{format - 1, start - 1}
		}
	}
	contracts := map[syntax.Span]formatSlots{}
	for _, decl := range c.Tree.Root.Children {
		if decl.Kind != syntax.FunctionNode || !c.Definite(decl.Span) {
			continue
		}
		tokens := c.significant(decl)
		if len(tokens) < 2 || c.sourceWord(tokens[0]) != "native" || tokens[1].Kind != syntax.Identifier {
			continue
		}
		slots, ok := lines[c.position(tokens[0].Start).Line]
		if !ok {
			continue
		}
		var params *syntax.Node
		for _, child := range decl.Children {
			if child.Kind == syntax.ParametersNode {
				params = child
			}
		}
		if params == nil || tokens[1].End > params.Start {
			continue
		}
		// Accept only a plain native name as the token immediately before
		// the formals; do not model aliases, return tags, or overrides yet.
		validDecl := true
		for _, t := range tokens[2:] {
			validDecl = validDecl && t.Start >= params.End && c.sourceWord(t) == ";"
		}
		if !validDecl {
			continue
		}
		var formals []*syntax.Node
		for _, child := range params.Children {
			if child.Kind == syntax.ParameterNode {
				formals = append(formals, child)
			}
		}
		if len(formals) < 2 || slots.firstArgument != len(formals)-1 || slots.firstFormat >= slots.firstArgument {
			continue
		}
		last := c.significant(formals[len(formals)-1])
		if !((len(last) == 1 && c.sourceWord(last[0]) == "...") ||
			(len(last) == 3 && c.sourceWord(last[0]) == "any" && c.sourceWord(last[1]) == ":" && c.sourceWord(last[2]) == "...")) {
			continue
		}
		formal := formals[slots.firstFormat]
		word := c.significant(formal)
		if len(word) == 2 && c.sourceWord(word[0]) == "const" {
			word = word[1:]
		}
		if len(word) != 1 || word[0].Kind != syntax.Identifier {
			continue
		}
		var array bool
		for _, child := range formal.Children {
			if child.Kind == syntax.IndexNode {
				if array || len(c.significant(child)) != 2 {
					array = false
					break
				}
				array = true
			} else if child.Kind != syntax.TokenNode {
				array = false
				break
			}
		}
		if array {
			contracts[tokens[1].Span] = slots
		}
	}
	return contracts
}
