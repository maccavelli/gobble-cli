package subagent

import (
	"context"
	"encoding/json/jsontext"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/tool"
)

var update = flag.Bool("update", false, "rewrite testdata/*.golden")

// golden compares got with testdata/<name>.golden, which -update rewrites.
func golden(t *testing.T, row, name, got string) {
	t.Helper()
	file := filepath.Join("testdata", name+".golden")
	if *update {
		if err := os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("[%s] %v (run with -update to write it)", row, err)
	}
	if got != string(want) {
		t.Errorf("[%s] %s differs from its golden:\ngot:\n%s\nwant:\n%s", row, name, got, want)
	}
}

func testOptions() Options {
	return Options{MaxConcurrent: 4, MaxToolCalls: 50, MaxDepth: 2, TasksPerMinion: 5}
}

func TestMinionToolSpec_0076(t *testing.T) {
	spec := NewTool(nil, &Registry{}, testOptions()).Spec()
	if spec.Name != "minion" {
		t.Errorf("[R1] name = %q, want minion", spec.Name)
	}
	if spec.Kind != tool.KindOther || spec.Exposure != tool.ExposureHidden {
		t.Errorf("[R142] kind %q, exposure %q; want other, hidden", spec.Kind, spec.Exposure)
	}
	// The golden is the PLAN's schema ("The minion tool"), as written there.
	want, err := os.ReadFile(filepath.Join("testdata", "minion_tool_spec.golden"))
	if err != nil {
		t.Fatal(err)
	}
	var got, wantValue any
	if err := jsonx.Unmarshal(spec.InputSchema, &got); err != nil {
		t.Fatalf("[R231] schema: %v", err)
	}
	if err := jsonx.Unmarshal(want, &wantValue); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, wantValue) {
		t.Errorf("[R231] the schema is not the PLAN's:\n got: %s\nwant: %s", spec.InputSchema, want)
	}
}

func TestMinionDescriptionText_0076(t *testing.T) {
	t.Run("root", func(t *testing.T) {
		golden(t, "R15", "minion_description_root", NewTool(nil, &Registry{}, testOptions()).Spec().Description+"\n")
	})
	t.Run("can_nest", func(t *testing.T) {
		o := testOptions()
		o.CanNest, o.Depth = true, 1
		golden(t, "R15", "minion_description_can_nest", NewTool(nil, &Registry{}, o).Spec().Description+"\n")
	})
	t.Run("does_not_use_for", func(t *testing.T) {
		d := NewTool(nil, nil, testOptions()).Spec().Description
		for _, want := range []string{
			"Do not use it for:\n\n- a quick, targeted change or a lookup of a known file: do it yourself;",
			"- two writers on the same files without `paths` or a task plan.",
		} {
			if !strings.Contains(d, want) {
				t.Errorf("[R15] the description lacks %q", want)
			}
		}
	})
}

func runMinion(t *testing.T, args string) tool.Result {
	t.Helper()
	res, err := NewTool(nil, &Registry{}, testOptions()).Run(context.Background(), tool.Call{Name: "minion", Args: jsontext.Value(args)}, tool.Env{})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestMinionTool_0076(t *testing.T) {
	t.Run("unknown_agent", func(t *testing.T) {
		res := runMinion(t, `{"agent":"reviewer","description":"review it","prompt":"review a.go"}`)
		if want := "Unknown agent reviewer. Agents: explore, general."; !res.IsError || res.Text() != want {
			t.Errorf("[R12] result %q (error %v), want the error %q", res.Text(), res.IsError, want)
		}
	})
	t.Run("not_built", func(t *testing.T) {
		for _, c := range []struct{ row, args, want string }{
			{"R298", `{"agent":"explore","description":"d","prompt":"p","model":"a/m","background":false}`, "running a minion is not built yet"},
			{"R231", `{"description":"d","prompt":"p","resume":"s-1"}`, "resume is not built yet"},
			{"R231", `{"description":"d","prompt":"p","isolation":"shared"}`, "isolation is not built yet"},
			{"R231", `{"description":"d","prompt":"p","paths":["a/**"]}`, "paths is not built yet"},
			{"R231", `{"description":"d","tasks":true}`, "tasks is not built yet"},
			{"R231", `{"description":"d","prompt":"p","schema":{"type":"object"}}`, "schema is not built yet"},
			{"R231", `{"description":"d"}`, "prompt is required unless tasks is true"},
		} {
			if res := runMinion(t, c.args); !res.IsError || res.Text() != c.want {
				t.Errorf("[%s] %s: result %q (error %v), want the error %q", c.row, c.args, res.Text(), res.IsError, c.want)
			}
		}
	})
	// A background run is P6's: background omitted, which is true, or
	// true, is refused (R342).
	t.Run("background_not_built", func(t *testing.T) {
		for _, args := range []string{`{"description":"d","prompt":"p"}`, `{"description":"d","prompt":"p","background":true}`} {
			if res := runMinion(t, args); !res.IsError || res.Text() != "background is not built yet" {
				t.Errorf("[R342] %s: result %q (error %v), want the error %q", args, res.Text(), res.IsError, "background is not built yet")
			}
		}
	})
}

func TestBuiltinMinions_0076(t *testing.T) {
	var reg Registry
	general, ok := reg.lookup("general")
	if !ok || general.Tools != nil || general.Model != "" || general.Mode != "" || general.OmitContext || general.small {
		t.Errorf("[R44] general = %+v (found %v), want the parent's tools and the inherited model", general, ok)
	}
	explore, ok := reg.lookup("explore")
	if !ok || strings.Join(explore.Tools, ",") != "read,grep,find,tree" || explore.Mode != "plan" || !explore.OmitContext {
		t.Errorf("[R44] explore = %+v (found %v), want read, grep, find and tree, mode plan, omitContext", explore, ok)
	}
	if !explore.small || explore.Model != "" {
		t.Errorf("[R292] explore: small %v, model %q; want smallModel's, else inherited", explore.small, explore.Model)
	}
	for _, s := range []Spec{general, explore} {
		if s.Source != (Source{Kind: "built-in"}) {
			t.Errorf("[R293] %s's source = %+v, want built-in with no path", s.Name, s.Source)
		}
	}
	if names := []string{reg.all()[0].Name, reg.all()[1].Name}; strings.Join(names, ",") != "general,explore" || len(reg.all()) != 2 {
		t.Errorf("[R44] the zero registry holds %d agents, first %v; want general, explore", len(reg.all()), names)
	}
}
