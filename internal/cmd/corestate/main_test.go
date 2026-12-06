package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const lexerTranslation = `package engine
var _pushed int32
var _lextok int32
var _lexval cell
var _lexstr [4096]int8
var _lexnewline int32
var __func__ = [1]int8{'x'}
func lexer(tls *libc.TLS) {
	_pushed = 0
	_lextok = 17
	_lexval = 42
	_lexstr[0] = 97
	_lexnewline = 1
	_ = &__func__
}
`

func convertFixture(t *testing.T, source string) (string, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "translation.go")
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	err := convert(path)
	result, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatal(readErr)
	}
	return string(result), err
}

func TestCoreStateMovesOnlyKnownUnderscoreLexerScratch(t *testing.T) {
	out, err := convertFixture(t, lexerTranslation)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range lexerScratchGlobals {
		if strings.Contains(out, "var "+name+" ") || !strings.Contains(out, "tls.state."+name) {
			t.Errorf("%s was not moved into the invocation", name)
		}
	}
	if !strings.Contains(out, "var __func__ =") || !strings.Contains(out, "_ = &__func__") {
		t.Fatal("translation helper table should stay shared")
	}
}

func TestCoreStateRequiresExclusiveInvocationLexerScratch(t *testing.T) {
	for _, source := range []string{
		strings.ReplaceAll(lexerTranslation, "_pushed", "_unexpected"),
		lexerTranslation + "func elsewhere() { _pushed = 1 }\n",
		lexerTranslation + "var current = &_pushed\n",
	} {
		if out, err := convertFixture(t, source); err == nil || !strings.Contains(err.Error(), "_pushed") || out != source {
			t.Fatalf("unexpected generator result for unavailable _pushed: %v", err)
		}
	}
}
