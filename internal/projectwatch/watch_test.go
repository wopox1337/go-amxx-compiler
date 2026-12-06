package projectwatch

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

const config = `{
 "workspace":".","sdk":"vendor/sdk","poll":"40ms","debounce":"100ms","timestamp":"2024-01-02T03:04:05Z",
 "targets":[
  {"name":"a","source":"src/a.sma","include_dirs":["priority"]},
  {"name":"b","source":"src/b.sma","include_dirs":["priority"]}
 ]
}`

func TestConfigValidation(t *testing.T) {
	plan, err := Load(strings.NewReader(config))
	if err != nil || len(plan.Targets) != 2 || plan.Poll != 40*time.Millisecond ||
		plan.Debounce != 100*time.Millisecond || plan.Targets[0].Request.Timestamp == nil {
		t.Fatalf("invalid plan: %+v, %v", plan, err)
	}
	for _, raw := range []string{
		"", "null", "{}",
		`{"targets":[{"name":"skip","source":"../../x.sma"}]}`,
		`{"workspace":"../path","targets":[{"name":"skip","source":"x.sma"}]}`,
		`{"targets":[{"name":"repeat","source":"a.sma"},{"name":"repeat","source":"b.sma"}]}`,
		`{"targets":[{"name":"bad","source":"x.sma","include_dirs":[".pawn-sdk/hidden"]}]}`,
		`{"targets":[{"name":"bad","source":"x.sma","output":"zip"}]}`,
		`{"targets":[{"name":"bad","source":"x.sma","outpt":"amxx"}]}`,
		`{"targets":[{"name":"bad","source":"x.sma","defines":{"a=b":1}}]}`,
		`{"targets":[{"name":"bad","source":"x.sma","debug":"-d9"}]}`,
		`{"targets":[{"name":"bad","source":"x.sma"}],"poll":"1ms"}`,
		`{"targets":[{"name":"bad","source":"x.sma"}],"debounce":"-1s"}`,
		`{"targets":[{"name":"bad","source":"x.sma"}],"timestamp":"now"}`,
		config + "{}",
	} {
		if _, err := Load(strings.NewReader(raw)); err == nil {
			t.Errorf("accepted invalid config %q", raw)
		}
	}
	if _, err := Load(strings.NewReader(strings.Repeat(" ", maxConfigBytes+1))); err == nil {
		t.Fatal("oversized config accepted")
	}
}

func TestWatchDebouncesAndRebuildsOnlyAffectedTargets(t *testing.T) {
	project := fstest.MapFS{
		"src/a.sma":          {Data: []byte("#include <entry>\npublic alpha() { return VALUE; }\n")},
		"src/b.sma":          {Data: []byte("public beta() { return 73; }\n")},
		"priority/entry.inc": {Data: []byte("#include <leaf>\n")},
	}
	sdk := fstest.MapFS{"leaf.inc": {Data: []byte("#define VALUE 11\n")}}
	build := clock(t, makeWatch(t, project, sdk))
	initial := build(0)
	if len(initial) != 2 || initial[0].Target != "a" || initial[1].Target != "b" || initial[0].Err != nil || initial[1].Err != nil {
		t.Fatalf("initial builds: %+v", initial)
	}
	sdk["leaf.inc"] = &fstest.MapFile{Data: []byte("#define VALUE 12\n")}
	assertQuiet(t, build(10))
	sdk["leaf.inc"] = &fstest.MapFile{Data: []byte("#define VALUE 13\n")} // same size and no mtime change
	assertQuiet(t, build(75))
	assertQuiet(t, build(150))
	updated := assertBuild(t, build(175), "a")
	if bytes.Equal(initial[0].Build.Result.Artifact.Bytes, updated.Build.Result.Artifact.Bytes) {
		t.Fatal("transitive SDK edit ineffective")
	}
	assertQuiet(t, build(210))
	project["build/a.amxx"] = &fstest.MapFile{Data: []byte("artifact from another command")}
	assertQuiet(t, build(240))
	assertQuiet(t, build(500))
	project["priority/leaf.inc"] = &fstest.MapFile{Data: []byte("#define VALUE 99\n")}
	assertQuiet(t, build(600))
	shadowed := assertBuild(t, build(700), "a")
	if bytes.Equal(updated.Build.Result.Artifact.Bytes, shadowed.Build.Result.Artifact.Bytes) {
		t.Fatal("new higher-priority include was not used")
	}
	sdk["leaf.inc"] = &fstest.MapFile{Data: []byte("#define VALUE 55\n")}
	assertQuiet(t, build(800))
	assertQuiet(t, build(1000)) // superseded SDK dependency no longer triggers
	delete(project, "priority/leaf.inc")
	assertQuiet(t, build(1100))
	assertBuild(t, build(1200), "a")
}

func TestWatchRecoversFromMissingIncludeWithoutRetryLoop(t *testing.T) {
	project := fstest.MapFS{
		"src/a.sma": {Data: []byte("#include <absent>\npublic alpha() { return VALUE; }\n")},
		"src/b.sma": {Data: []byte("public beta() { return 73; }\n")},
	}
	step := clock(t, makeWatch(t, project, fstest.MapFS{}))
	initial := step(0)
	if len(initial) != 2 || initial[0].Err == nil || initial[1].Err != nil {
		t.Fatalf("expected one failed target: %+v", initial)
	}
	assertQuiet(t, step(300))
	assertQuiet(t, step(500))
	project["priority/absent.inc"] = &fstest.MapFile{Data: []byte("#define VALUE 21\n")}
	assertQuiet(t, step(550))
	assertBuild(t, step(650), "a")
	assertQuiet(t, step(1000))
	project["priority/absent.inc"] = &fstest.MapFile{Data: []byte("#define VALUE 22\n")}
	assertQuiet(t, step(1100))
	project["priority/absent.inc"] = &fstest.MapFile{Data: []byte("#define VALUE 21\n")}
	assertQuiet(t, step(1140))
	assertQuiet(t, step(1400))
}

func TestCanceledWatch(t *testing.T) {
	watch := makeWatch(t, fstest.MapFS{}, fstest.MapFS{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	out, err := watch.Step(ctx, time.Unix(0, 0))
	if len(out) != 0 || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled step: %v, %v", out, err)
	}
}

func clock(t *testing.T, watch *Watcher) func(int) []Event {
	t.Helper()
	return func(ms int) []Event {
		t.Helper()
		events, err := watch.Step(context.Background(), time.Unix(1, 0).Add(time.Duration(ms)*time.Millisecond))
		if err != nil {
			t.Fatal(err)
		}
		return events
	}
}

func makeWatch(t *testing.T, project, sdk fstest.MapFS) *Watcher {
	t.Helper()
	plan, err := Load(strings.NewReader(config))
	if err != nil {
		t.Fatal(err)
	}
	watch, err := New(plan, "fixture", project, sdk)
	if err != nil {
		t.Fatal(err)
	}
	return watch
}

func assertQuiet(t *testing.T, events []Event) {
	t.Helper()
	if len(events) != 0 {
		t.Fatalf("unexpected builds: %+v", events)
	}
}

func assertBuild(t *testing.T, events []Event, name string) Event {
	t.Helper()
	if len(events) != 1 || events[0].Target != name || events[0].Err != nil || events[0].Build.Result.Artifact == nil {
		t.Fatalf("expected one successful build of %s: %+v", name, events)
	}
	return events[0]
}
