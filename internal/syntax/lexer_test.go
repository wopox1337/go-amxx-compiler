package syntax

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func assertPartition(t *testing.T, r Result) {
	t.Helper()
	var rebuilt []byte
	start := 0
	for _, item := range r.Items[:len(r.Items)-1] {
		if item.Start != start || item.End <= item.Start || item.End > len(r.Source) || item.Kind == EOF {
			t.Fatalf("gap, overlap or invalid span at %d: %+v", start, item)
		}
		rebuilt = append(rebuilt, r.Bytes(item.Span)...)
		start = item.End
	}
	eof := Item{Span: Span{len(r.Source), len(r.Source)}, Kind: EOF}
	if last := r.Items[len(r.Items)-1]; last != eof || !bytes.Equal(rebuilt, r.Source) {
		t.Fatalf("EOF %+v or rebuilt source is wrong", last)
	}
	for _, diag := range r.Diagnostics {
		if diag.Start < 0 || diag.Start >= diag.End || diag.End > len(r.Source) {
			t.Fatalf("invalid diagnostic span %+v", diag)
		}
	}
	start = 0
	for _, directive := range r.Directives {
		if directive.Start < start || directive.Start >= directive.End || directive.End > len(r.Source) {
			t.Fatalf("invalid directive span %+v", directive)
		}
		start = directive.End
	}
}

func TestPawnDialectFilesRoundTrip(t *testing.T) {
	root := "../compat/testdata/dialect"
	for _, name := range []string{"caret_optional.sma", "dialect_values.inc", "escape_and_include.sma", "missing_semicolon.sma"} {
		t.Run(name, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(root, name))
			if err != nil {
				t.Fatal(err)
			}
			result := Lex(name, source, Options{})
			assertPartition(t, result)
			if result.Name != name {
				t.Fatalf("source name = %q", result.Name)
			}
			for _, diagnostic := range result.Diagnostics {
				if diagnostic.Code != UncertainEscape {
					t.Errorf("unexpected lexical diagnostic %s: %q", diagnostic.Code, result.Bytes(diagnostic.Span))
				}
			}
		})
	}
}

func TestPawnDialectRawByteRanges(t *testing.T) {
	data, err := os.ReadFile("../compat/testdata/dialect/raw-ranges.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		SourceHex  string
		Partitions []struct {
			Start, End int
			Hex        string
		}
		EOF [2]int
	}
	if err := json.Unmarshal(data, &golden); err != nil {
		t.Fatal(err)
	}
	raw, err := hex.DecodeString(golden.SourceHex)
	if err != nil {
		t.Fatal(err)
	}
	result := Lex("raw", raw, Options{})
	assertPartition(t, result)
	for _, reference := range golden.Partitions {
		span := Span{reference.Start, reference.End}
		match := false
		for _, item := range result.Items {
			match = match || item.Span == span
		}
		if !match || hex.EncodeToString(result.Bytes(span)) != reference.Hex {
			t.Errorf("missing golden span %+v (%q)", span, reference.Hex)
		}
	}
	eof := result.Items[len(result.Items)-1]
	if eof.Span != (Span{golden.EOF[0], golden.EOF[1]}) || !reflect.DeepEqual(result.LineStarts, []int{0, 8}) {
		t.Fatalf("EOF = %+v, line starts = %v", eof, result.LineStarts)
	}
	wantKinds := []Kind{BOM, Identifier, Unknown, LineBreak, Identifier, Unknown, EOF}
	for i, item := range result.Items {
		if item.Kind != wantKinds[i] {
			t.Errorf("item %d: kind = %d, want %d", i, item.Kind, wantKinds[i])
		}
	}
}

type spelling struct {
	kind  Kind
	text  string
	flags Flags
}

func significant(r Result) []spelling {
	var result []spelling
	for _, item := range r.Items {
		if item.Kind >= DirectiveMarker {
			result = append(result, spelling{item.Kind, string(r.Bytes(item.Span)), item.Flags})
		}
	}
	return result
}

func TestTokenSpellings(t *testing.T) {
	input := []byte(`float Float:value _:x @public @ standalone! a>>>=1_000 0b1_0 0xA_F -1.2e-3 7..9 .5 6. 2e3 'x' a::b ... Case case sleep state + +`)
	r := Lex("words.sma", input, Options{})
	assertPartition(t, r)
	want := []spelling{
		{Identifier, "float", 0}, {Identifier, "Float", 0}, {Punctuation, ":", 0}, {Identifier, "value", 0},
		{Placeholder, "_", 0}, {Punctuation, ":", 0}, {Identifier, "x", 0},
		{Identifier, "@public", 0}, {Operator, "@", 0}, {Identifier, "standalone", 0}, {Operator, "!", 0},
		{Identifier, "a", 0}, {Operator, ">>>=", 0}, {Integer, "1_000", 0},
		{Integer, "0b1_0", 0}, {Integer, "0xA_F", 0}, {Operator, "-", 0}, {Rational, "1.2e-3", 0},
		{Integer, "7", 0}, {Operator, "..", 0}, {Integer, "9", 0},
		{Punctuation, ".", 0}, {Integer, "5", 0}, {Integer, "6", 0}, {Punctuation, ".", 0},
		{Unknown, "2e3", Malformed}, {Character, "'x'", 0}, {Identifier, "a", 0}, {Operator, "::", 0},
		{Identifier, "b", 0}, {Operator, "...", 0}, {Identifier, "Case", 0}, {Keyword, "case", 0},
		{Keyword, "sleep", 0}, {Keyword, "state", 0}, {Operator, "+", 0}, {Operator, "+", 0},
	}
	if got := significant(r); !reflect.DeepEqual(got, want) {
		t.Fatalf("tokens:\n%#v\nwant:\n%#v", got, want)
	}
}

func TestDirectiveRangesAndPhysicalTrivia(t *testing.T) {
	input := []byte(" #define PICK(%1) \\ \r\n     ((%1) + 1)\r\n/* next */ #if PICK(0)\r\n// retained\r\n#endif")
	r := Lex("directives.sma", input, Options{})
	assertPartition(t, r)
	if len(r.Directives) != 3 || r.Directives[0].Name != "define" || !r.Directives[0].Continued ||
		r.Directives[1].Name != "if" || r.Directives[2].Name != "endif" {
		t.Fatalf("directives = %+v", r.Directives)
	}
	want := " #define PICK(%1) \\ \r\n     ((%1) + 1)\r\n"
	if got := string(r.Bytes(r.Directives[0].Span)); got != want[1:] {
		t.Errorf("directive span raw %q, want %q", got, want[1:])
	}
	var trivia []spelling
	for _, item := range r.Items {
		switch item.Kind {
		case LineBreak, LineContinuation, LineComment, BlockComment:
			trivia = append(trivia, spelling{item.Kind, string(r.Bytes(item.Span)), item.Flags})
		}
	}
	wantTrivia := []spelling{{LineContinuation, "\\ \r\n", 0}, {LineBreak, "\r\n", 0}, {BlockComment, "/* next */", 0}, {LineBreak, "\r\n", 0}, {LineComment, "// retained", 0}, {LineBreak, "\r\n", 0}}
	if !reflect.DeepEqual(trivia, wantTrivia) {
		t.Fatalf("trivia = %#v", trivia)
	}
}

func stringsIn(r Result) []spelling {
	var found []spelling
	for _, item := range r.Items {
		if item.Kind == String {
			found = append(found, spelling{item.Kind, string(r.Bytes(item.Span)), item.Flags})
		}
	}
	return found
}

func TestQuoteModesAndUncertainty(t *testing.T) {
	source := []byte(`"quoted ^" // not a comment" !"packed" ^"raw" !^"both" ^!"also"
#pragma /* trivia */ ctrlchar 0x5C
"a\"b"
#if FLAG
#pragma ctrlchar 94
#endif
"still sliced by the last known mode"
#pragma ctrlchar
"restored ^"quote"
#include <other>
"uncertain"
#pragma ctrlchar 94 // now known
"certain"`)
	r := Lex("modes.sma", source, Options{})
	assertPartition(t, r)
	want := []spelling{
		{String, `"quoted ^" // not a comment"`, 0}, {String, `!"packed"`, Packed}, {String, `^"raw"`, Raw},
		{String, `!^"both"`, Raw | Packed}, {String, `^!"also"`, Raw | Packed}, {String, `"a\"b"`, 0},
		{String, `"still sliced by the last known mode"`, Uncertain}, {String, `"restored ^"quote"`, 0},
		{String, `"uncertain"`, Uncertain}, {String, `"certain"`, 0},
	}
	if got := stringsIn(r); !reflect.DeepEqual(got, want) {
		t.Fatalf("strings = %#v, want %#v", got, want)
	}
	if len(r.Diagnostics) != 2 || r.Diagnostics[0].Code != UncertainEscape || r.Diagnostics[1].Code != UncertainEscape {
		t.Errorf("diagnostics = %+v", r.Diagnostics)
	}
}

func TestCtrlcharResetUsesInvocationMode(t *testing.T) {
	source := []byte(`"a\"b"
#pragma ctrlchar 94
"a^"b"
#pragma ctrlchar
"a\"b"`)
	r := Lex("invocation.sma", source, Options{InitialEscape: '\\'})
	assertPartition(t, r)
	want := []spelling{{String, `"a\"b"`, 0}, {String, `"a^"b"`, 0}, {String, `"a\"b"`, 0}}
	if got := stringsIn(r); !reflect.DeepEqual(got, want) || len(r.Diagnostics) != 0 {
		t.Fatalf("strings = %#v, diagnostics = %+v", got, r.Diagnostics)
	}
}

func TestUnterminatedInputRecoversAtPhysicalBoundaries(t *testing.T) {
	input := []byte("\"unfinished\r\nnew 'x\n#unknown nonsense\rpublic f() {}\x00/* open")
	r := Lex("incomplete", input, Options{})
	assertPartition(t, r)
	var codes []DiagnosticCode
	for _, d := range r.Diagnostics {
		codes = append(codes, d.Code)
	}
	want := []DiagnosticCode{UnterminatedQuote, UnterminatedQuote, UnknownByte, UnterminatedBlock}
	if !reflect.DeepEqual(codes, want) {
		t.Errorf("diagnostics = %v", codes)
	}
	if len(r.Directives) != 1 || r.Directives[0].Name != "unknown" {
		t.Errorf("directive recovery = %+v", r.Directives)
	}
}

func FuzzLexerPartitionsSource(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte("/* partial"))
	f.Add([]byte("\xef\xbb\xbf\xff\r\n#foo \\\r\n   a"))
	f.Add([]byte("#pragma ctrlchar 92\n\"hello\"\n#include <other>"))
	f.Fuzz(func(t *testing.T, source []byte) {
		if len(source) > 256<<10 {
			t.Skip()
		}
		assertPartition(t, Lex("edit", source, Options{}))
	})
}

func TestUnknownEscapeFlagsTheWholeAffectedRegion(t *testing.T) {
	// Even an item provisionally seen as code could belong to a literal under
	// the unseen include's settings. Don't permit a formatter to edit it.
	r := Lex("uncertain", []byte("#include <mode>\n#unknown trailing\nnew text[] = \"a\\\"b\"\n#pragma ctrlchar\nnew clean"), Options{})
	assertPartition(t, r)
	var affected, clean bool
	for _, item := range r.Items {
		switch string(r.Bytes(item.Span)) {
		case "trailing":
			affected = true
			if item.Flags&Uncertain == 0 {
				t.Errorf("provisional code is not flagged: %+v", item)
			}
		case "clean":
			clean = true
			if item.Flags&Uncertain != 0 {
				t.Errorf("definitely active reset did not clear uncertainty: %+v", item)
			}
		}
	}
	if !affected || !clean {
		t.Fatal("missing expected tokens")
	}
}
