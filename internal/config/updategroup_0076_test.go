package config

import (
	"bytes"
	"cmp"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// A key restored to a nested group stays inside it, though its nearest
// earlier sibling is outside the group; a group whose keys are all gone
// gets them back under its own line (0076-MADR R313).
func TestUpdateNestedGroupKey_0076(t *testing.T) {
	for _, c := range []struct{ lines, paths []string }{
		{[]string{`#     root: ""`}, []string{"subagents.worktree.root"}},
		{[]string{"#     max: 40"}, []string{"subagents.tasks.max"}},
		{[]string{"#   lockWaitMs: 120000"}, []string{"subagents.lockWaitMs"}},
		{
			[]string{`#     root: ""`, "#     include: []", "#     keepDays: 7"},
			[]string{"subagents.worktree.root", "subagents.worktree.include", "subagents.worktree.keepDays"},
		},
	} {
		lines := strings.Split(string(Template()), "\n")
		for _, l := range c.lines {
			i := slices.Index(lines, l)
			if i < 0 {
				t.Fatalf("[R313] the template has no line %q", l)
			}
			lines = slices.Delete(lines, i, i+1)
		}
		// Not runUpdate, whose untagged t.Fatal would stop the subtests below.
		file, _ := writeSettings(t, []byte(strings.Join(lines, "\n")))
		added, _, err := Update(file, false)
		if err != nil {
			t.Errorf("[R313] without %q: %v", c.lines, err)
			continue
		}
		out, err := os.ReadFile(file)
		if err != nil {
			t.Errorf("[R313] %v", err)
			continue
		}
		if !bytes.Equal(out, Template()) || !slices.Equal(added, c.paths) {
			t.Errorf("[R313] without %q: added %v; the restored file differs from the template", c.lines, added)
		}
	}
	t.Run("no_group_line", testUpdateNoGroupLine)
	t.Run("literal_files", func(t *testing.T) {
		// R314's example, at the end of the file, where whole blocks go: a
		// refusal is a group line not inserted, R314's; a key out of place
		// is R318's.
		updateTwice(t, update{row: "R318", refused: "R314", text: "subagents:\n  maxDepth: 1\n", root: "subagents"})
		updateTwice(t, update{row: "R318", text: "retry:\n  enabled: true\n", root: "retry"})
		// A whole block and a leading key at one point: the block first,
		// then a blank line, then the key before its sibling.
		lines := strings.Split(string(Template()), "\n")
		i := slices.Index(lines, "# Sessions")
		text := strings.Join(lines[i-1:i+2], "\n") + "\nfollowUpMode: all\n"
		out, _ := updateTwice(t, update{row: "R318", text: text})
		if want := "# defaultThinkingLevel: default\n\n# steeringMode: one-at-a-time\nfollowUpMode: all\n"; !strings.Contains(string(out), want) {
			t.Errorf("[R318] update of %q: want %q in:\n%s", text, want, out)
		}
	})
	t.Run("multiline_neighbour", testUpdateMultilineNeighbour)
	t.Run("quoted_neighbour", testUpdateQuotedNeighbour)
	t.Run("quoted_group", testUpdateQuotedGroup)
	t.Run("nested_neighbour", func(t *testing.T) {
		// Both nested groups have a line in each file, so no group line is
		// inserted (R314's case, kept apart).
		for _, text := range []string{
			"subagents:\n  worktree:\n    root: x\n  tasks:\n    max: 3\n" + nextSection,
			"subagents:\n  tasks:\n    perMinion: 2\n    max: 3\n  worktree:\n    root: x\n" + nextSection,
			"subagents:\n  resources: [a]\n  worktree:\n    root: x\n  tasks:\n    max: 3\n" + nextSection,
			"subagents:\n  worktree:\n    keepDays: 3\n    root: /x\n  tasks:\n    max: 3\n" + nextSection,
		} {
			out, _ := updateTwice(t, update{row: "R319", text: text, root: "subagents"})
			at := keyLines(splitLines(out))
			for _, child := range []string{"subagents.worktree", "subagents.tasks"} {
				first, last := at[child], at[child]
				for p, line := range at {
					if strings.HasPrefix(p, child+".") {
						last = max(last, line)
					}
				}
				for p, line := range at {
					if line > first && line <= last && !strings.HasPrefix(p, child+".") {
						t.Errorf("[R319] update of %q put %s (line %d) among %s's lines %d to %d:\n%s", text, p, line+1, child, first+1, last+1, out)
					}
				}
			}
		}
	})
}

// nextSection ends a case's file with a whole one-key block of a later
// section, so no whole block is added at the case's own points: that is
// R318's case, kept apart.
const nextSection = "externalEditor: vim\n"

// update is one updateTwice case: the row its placement asserts, the row a
// refused update is (row when empty), the file's text, and the group whose
// template keys must each have a line the line scanner reads ("" for every
// key, noLines for none: a file with a key only the YAML reads).
type update struct {
	row, refused, text, root string
}

// updateTwice runs gobble config update on u.text twice: the first run must
// give every key the template shows under u.root a line under its own
// path, and the second must add nothing (0076-MADR R318). It returns the
// updated file and its path.
func updateTwice(t *testing.T, u update) ([]byte, string) {
	t.Helper()
	file, _ := writeSettings(t, []byte(u.text))
	if _, _, err := Update(file, false); err != nil {
		t.Errorf("[%s] update of %q: %v", cmp.Or(u.refused, u.row), u.text, err)
		return nil, file
	}
	out, err := os.ReadFile(file)
	if err != nil {
		t.Errorf("[%s] %v", u.row, err)
		return nil, file
	}
	at := keyLines(splitLines(out))
	for _, k := range templateKeys(t, Template()) {
		if _, ok := at[k.path]; k.value != "" && u.root != noLines && (u.root == "" || strings.HasPrefix(k.path, u.root+".")) && !ok {
			t.Errorf("[%s] update of %q: %s has no line of its own path:\n%s", u.row, u.text, k.path, out)
		}
	}
	again, _, err := Update(file, false)
	if err != nil || len(again) != 0 {
		t.Errorf("[%s] a second update of %q added %v (%v); want nothing:\n%s", u.row, u.text, again, err, out)
	}
	return out, file
}

// A key placed before a neighbour whose value spans lines goes before the
// neighbour's own line, so the value stays whole and gobble config set
// still edits each restored key (0076-MADR R322). Every other key of each
// block is in the file, so no nested group or whole block takes part.
func testUpdateMultilineNeighbour(t *testing.T) {
	const minionsAfterModels = "  maxConcurrent: 4\n  maxDepth: 2\n  maxToolCalls: 50\n  budget: 0\n  isolation: auto\n" +
		"  worktree:\n    root: \"\"\n    include: []\n    keepDays: 7\n  lockWaitMs: 120000\n  resources: []\n" +
		"  tasks:\n    max: 40\n    perMinion: 5\n"
	for _, c := range []struct {
		text, root, path string
		want             any
		sets             map[string]string
	}{
		{"subagents:\n  models:\n    - openai/*\n    - claude/*\n" + minionsAfterModels + nextSection, "subagents", "subagents.models",
			[]string{"openai/*", "claude/*"}, map[string]string{"subagents.enabled": "false", "subagents.model": "openai/x"}},
		{"retry:\n  maxDelayMs:\n    60000\n  offlineWaitMs: 300000\n  retryAfterCut: true\n" + nextSection, "retry", "retry.maxDelayMs",
			int64(60000), map[string]string{"retry.enabled": "false", "retry.maxRetries": "2", "retry.baseDelayMs": "5"}},
		// At the top level no group line stands in for the neighbour, so
		// the key's point is its first line or nothing.
		{"followUpMode:\n  all\n" + nextSection, "", "followUpMode", "all", map[string]string{"steeringMode": "all"}},
	} {
		out, file := updateTwice(t, update{row: "R322", text: c.text, root: c.root})
		if want := "# steeringMode: one-at-a-time\nfollowUpMode:\n  all\n"; c.path == "followUpMode" && !strings.Contains(string(out), want) {
			t.Errorf("[R322] update of %q: want %q in:\n%s", c.text, want, out)
		}
		r, ds := resolveText(t, out)
		if v, _ := r.Settings.Value(c.path); !reflect.DeepEqual(v, c.want) || len(ds) != 0 {
			t.Errorf("[R322] update of %q: %s reads %#v with %v, want %#v:\n%s", c.text, c.path, v, ds, c.want, out)
		}
		for path, value := range c.sets {
			if err := Set(file, path, value); err != nil {
				t.Errorf("[R322] after the update of %q, config set %s %s: %v", c.text, path, value, err)
			}
		}
	}
}

// noLines is an update's root that checks no key's line: the second
// update's adding nothing says each key is there.
const noLines = "-"

// A group line written "key":, 'key': or key : is read as its key: its
// missing keys go under it, with no second line for the group, and a second
// update adds nothing (0076-MADR R323). The keys before the group are in
// each file, so R319's anchoring on a nested group takes no part.
func testUpdateQuotedGroup(t *testing.T) {
	const before = "subagents:\n  enabled: true\n  model: \"\"\n  models: []\n  maxConcurrent: 4\n  maxDepth: 2\n" +
		"  maxToolCalls: 50\n  budget: 0\n  isolation: auto\n  "
	const after = "\n    root: x\n  tasks:\n    max: 3\n" + nextSection
	for _, group := range []string{`"worktree":`, `'worktree':`, "worktree :"} {
		text := before + group + after
		out, _ := updateTwice(t, update{row: "R323", text: text, root: "subagents"})
		want := "  " + group + "\n    root: x\n#     include: []\n#     keepDays: 7\n#   lockWaitMs: 120000\n"
		if !strings.Contains(string(out), want) || strings.Contains(string(out), "#   worktree:") {
			t.Errorf("[R323] update of %q: want %q in it, and no second worktree line:\n%s", text, want, out)
		}
	}
	// An escaped group line only the YAML reads: its line from the YAML
	// still places the first update; the line scanner leaves it unread, so
	// a second update is not checked.
	group := `"wor\x6btree":`
	text := before + group + after
	file, _ := writeSettings(t, []byte(text))
	if _, _, err := Update(file, false); err != nil {
		t.Errorf("[R323] update of %q: %v", text, err)
		return
	}
	out, err := os.ReadFile(file)
	if err != nil {
		t.Errorf("[R323] %v", err)
		return
	}
	want := "  " + group + "\n    root: x\n#     include: []\n"
	if !strings.Contains(string(out), want) || strings.Contains(string(out), "#   worktree:") {
		t.Errorf("[R323] update of %q: want %q in it, and no second worktree line:\n%s", text, want, out)
	}
}

// A neighbour whose key the YAML reads but the line scanner does not (an
// escaped key; a quoted or spaced one the scanner reads, R323) anchors the
// key before it, as at ed9f596 (0076-MADR R322, amended).
func testUpdateQuotedNeighbour(t *testing.T) {
	for _, line := range []string{`"follow\x55pMode": all`, `"\x66ollowUpMode": all`} {
		out, file := updateTwice(t, update{row: "R322", text: line + "\n" + nextSection, root: noLines})
		if want := "# steeringMode: one-at-a-time\n" + line + "\n"; !strings.Contains(string(out), want) {
			t.Errorf("[R322] update of %q: want %q in:\n%s", line, want, out)
		}
		if err := Set(file, "steeringMode", "all"); err != nil {
			t.Errorf("[R322] after the update of %q, config set steeringMode all: %v", line, err)
		}
	}
}

// A partly present block without a nested group's line gets the line from
// the template, and the group's keys under it, every key in the template's
// order (0076-MADR R314).
func testUpdateNoGroupLine(t *testing.T) {
	// A group line placed before a later key leads it, and so do the
	// group's keys under it.
	text := "subagents:\n  resources: [a]\n  tasks:\n    max: 3\n" + nextSection
	out, _ := updateTwice(t, update{row: "R314", text: text, root: "subagents"})
	if want := "#   worktree:\n#     root: \"\"\n#     include: []\n#     keepDays: 7\n#   lockWaitMs: 120000\n  resources: [a]\n"; !strings.Contains(string(out), want) {
		t.Errorf("[R314] update of %q: want %q in:\n%s", text, want, out)
	}
	worktree := []string{"#   worktree:", `#     root: ""`, "#     include: []", "#     keepDays: 7"}
	tasks := []string{"#   tasks:", "#     max: 40", "#     perMinion: 5"}
	for _, c := range []struct {
		gone  []string
		added []string
	}{
		{worktree, []string{"subagents.worktree.root", "subagents.worktree.include", "subagents.worktree.keepDays"}},
		{tasks, []string{"subagents.tasks.max", "subagents.tasks.perMinion"}},
		{slices.Concat(worktree, tasks), []string{
			"subagents.worktree.root", "subagents.worktree.include", "subagents.worktree.keepDays",
			"subagents.tasks.max", "subagents.tasks.perMinion",
		}},
	} {
		lines := strings.Split(string(Template()), "\n")
		for _, l := range c.gone {
			i := slices.Index(lines, l)
			if i < 0 {
				t.Fatalf("[R314] the template has no line %q", l)
			}
			lines = slices.Delete(lines, i, i+1)
		}
		file, _ := writeSettings(t, []byte(strings.Join(lines, "\n")))
		added, _, err := Update(file, false)
		if err != nil {
			t.Errorf("[R314] without %q: %v; want the group line inserted", c.gone, err)
			continue
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("[R314] %v", err)
		}
		if !bytes.Equal(data, Template()) || !slices.Equal(added, c.added) {
			t.Errorf("[R314] without %q: added %v; the restored file differs from the template", c.gone, added)
		}
	}
}
