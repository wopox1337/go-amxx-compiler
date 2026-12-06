package engine

import (
	"testing"
	"unsafe"

	libc "github.com/wopox1337/go-amxx-compiler/internal/cabi"
)

func TestLexerLookaheadBelongsToInvocation(t *testing.T) {
	prepare := func(token, value int32, letter byte) *compilerContext {
		ctx := &compilerContext{TLS: libc.NewTLS(), state: initialCoreState()}
		t.Cleanup(ctx.Close)
		lexinit(ctx)
		ctx.state._lextok = token
		ctx.state._lexval = cell(value)
		ctx.state._lexnewline = 1
		libc.GoBytes(uintptr(unsafe.Pointer(&ctx.state._lexstr[0])), 1)[0] = letter
		lexpush(ctx)
		return ctx
	}
	first := prepare(int32('a'), 17, 'a')
	second := prepare(int32('b'), 23, 'b')

	read := func(ctx *compilerContext, wantToken, wantValue int32, wantSymbol string) uintptr {
		t.Helper()
		var value cell
		var text uintptr
		got := lex__ccgo_gp(ctx, unsafe.Pointer(&value), unsafe.Pointer(&text))
		if got != wantToken || value != cell(wantValue) || libc.GoString(text) != wantSymbol || ctx.state._lexnewline != 1 {
			t.Fatalf("got token %d, value %d, symbol %q, newline %d", got, value, libc.GoString(text), ctx.state._lexnewline)
		}
		if ctx.state._pushed != 0 {
			t.Fatal("lookahead token should be consumed")
		}
		return text
	}
	firstText := read(first, 'a', 17, "a")
	secondText := read(second, 'b', 23, "b")
	if firstText == secondText || libc.GoString(firstText) != "a" {
		t.Fatal("invocations should not share their token text buffer")
	}
}
