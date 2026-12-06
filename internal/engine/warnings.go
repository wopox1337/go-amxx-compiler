package engine

import (
	"strconv"
	"strings"

	libc "github.com/wopox1337/go-amxx-compiler/internal/cabi"
)

type warningMask = [len(coreState{}.warndisable)]byte

type warningPragmas struct {
	defaults warningMask
	stack    []warningMask
}

func warning_options(tls *compilerContext, restore int32) {
	if restore == 0 {
		tls.warnings.defaults = tls.state.warndisable
		return
	}
	tls.state.warndisable = tls.warnings.defaults
	tls.warnings.stack = tls.warnings.stack[:0]
}

func warning_pragma(tls *compilerContext, arguments uintptr) {
	if problem := applyWarningPragma(tls, strings.Fields(libc.GoString(arguments))); problem != "" {
		message := compilerString(tls, problem)
		defer libc.Xfree(tls.TLS, message)
		args := tls.Alloc(16)
		defer tls.Free(16)
		error1(tls, 89, libc.VaList(args, message))
	}
}

func applyWarningPragma(tls *compilerContext, args []string) string {
	if len(args) == 1 {
		switch args[0] {
		case "push":
			tls.warnings.stack = append(tls.warnings.stack, tls.state.warndisable)
			return ""
		case "pop":
			last := len(tls.warnings.stack) - 1
			if last < 0 {
				return "pop has no matching push"
			}
			tls.state.warndisable = tls.warnings.stack[last]
			tls.warnings.stack = tls.warnings.stack[:last]
			return ""
		}
	}
	if len(args) == 2 && (args[0] == "disable" || args[0] == "enable") {
		number, err := strconv.ParseInt(args[1], 10, 32)
		enable := int32(0)
		if args[0] == "enable" {
			enable = 1
		}
		if err != nil || pc_enablewarning(tls, int32(number), enable) == 0 {
			return "unknown warning number " + strconv.Quote(args[1])
		}
		return ""
	}
	return "expected push, pop, disable <warning number>, or enable <warning number>"
}
