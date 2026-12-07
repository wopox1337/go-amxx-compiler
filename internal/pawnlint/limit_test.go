package pawnlint

import (
	"errors"
	"reflect"
	"testing"
)

func TestAnalyzeWithLimit(t *testing.T) {
	e, err := New(Config{Rules: map[RuleID]Severity{LiteralFormat: Warning, TODOComment: Warning}})
	if err != nil {
		t.Fatal(err)
	}
	files := []File{
		{Path: "sdk/notify.inc", Source: []byte("// pawnlint-format 1 2\nnative notify(const text[], any:...);\n")},
		{Path: "plugin.sma", Source: []byte("#include \"sdk/notify.inc\"\npublic example() { notify(\"%d\"); }\n// TODO: lower priority\n")},
		{Path: "other.sma", Source: []byte("// pawnlint-disable-next-line not.a.rule -- typo\n")},
		{Path: "todo.sma", Source: []byte("// TODO: independent file\n")},
	}
	all, err := e.Analyze(files...)
	if err != nil || len(all) != 3 {
		t.Fatalf("ordinary analysis: %+v %v", all, err)
	}
	got, err := e.AnalyzeWithLimit(3, files...)
	if err != nil || !reflect.DeepEqual(got, all) {
		t.Fatalf("bounded analysis changed complete report: %+v %v", got, err)
	}
	for _, limit := range []int{0, 1, 2} {
		got, err := e.AnalyzeWithLimit(limit, files...)
		if !errors.Is(err, ErrFindingLimit) || got != nil {
			t.Fatalf("limit %d: want error and no partial report; got %+v %v", limit, got, err)
		}
	}
	many := File{Path: "many.sma", Source: []byte("// TODO: first\n// TODO: second\n")}
	if got, err := e.AnalyzeWithLimit(1, many); !errors.Is(err, ErrFindingLimit) || got != nil {
		t.Fatalf("repeated findings in one rule exceeded limit: %+v %v", got, err)
	}
	got, err = e.AnalyzeWithLimit(0, files[0])
	if err != nil || len(got) != 0 {
		t.Fatalf("empty report with zero budget: %+v %v", got, err)
	}
}
