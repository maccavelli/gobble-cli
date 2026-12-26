package acpserver

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/session/jsonl"
)

// goldenDir holds the two session files gobble v0.13.0 wrote for E5, their
// names kept; PROVENANCE.txt there names the tag, the fixture, the command and
// each file's sha256 (0089-PLAN "E5's golden").
const goldenDir = "testdata/minion/TestMinionEntries_0089/v0_13_0_file"

// v0130Spawn is the custom type of the spawn entry in a file v0.13.0 wrote,
// as that file spells it, independent of today's constant.
const v0130Spawn = "gobble.minion"

// TestMinionEntries_0089: a file v0.13.0 wrote reads unchanged through
// today's code, and one it left unended, as a killed process leaves it,
// is reconciled (0089-MADR E5, BR130).
func TestMinionEntries_0089(t *testing.T) {
	t.Run("v0_13_0_file", func(t *testing.T) {
		entriesV0130File(t)
		t.Run("crash_prefix_reconciled", entriesV0130CrashPrefix)
	})
}

// goldenStore copies the golden's session files into a new directory and
// returns a flat session/jsonl store over it, as v0.13.0 wrote them. With cut
// set, the copy of the root's file s1 ends after its first spawn entry, the
// line a killed process would have written last.
func goldenStore(t *testing.T, cut bool) *jsonl.Store {
	t.Helper()
	dir := t.TempDir()
	files, err := filepath.Glob(filepath.Join(goldenDir, "*.jsonl"))
	if err != nil || len(files) != 2 {
		t.Fatalf("[E5] the golden's session files: %v, %v; want two", files, err)
	}
	for _, src := range files {
		b, err := os.ReadFile(src)
		if err != nil {
			t.Fatalf("[E5] read %s: %v", src, err)
		}
		if cut && strings.HasSuffix(src, "_s1.jsonl") {
			b = cutAfterSpawn(t, b)
		}
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(src)), b, 0o600); err != nil {
			t.Fatalf("[E5] copy %s: %v", src, err)
		}
	}
	return jsonl.New(dir, jsonl.Options{Flat: true})
}

// cutAfterSpawn is file b up to and including its first spawn entry's line.
func cutAfterSpawn(t *testing.T, b []byte) []byte {
	t.Helper()
	lines := strings.SplitAfter(string(b), "\n")
	for i, line := range lines {
		var e struct {
			Type       string `json:"type"`
			CustomType string `json:"customType"`
		}
		if jsonx.Unmarshal([]byte(line), &e) == nil && e.Type == "custom" && e.CustomType == v0130Spawn {
			return []byte(strings.Join(lines[:i+1], ""))
		}
	}
	t.Fatal("[E5,BR130] the golden's root file has no spawn entry")
	return nil
}

// entriesV0130File: the golden read through session/jsonl and today's entry
// types: the root's file holds one spawn of s2, its roll-up, whose mark is
// s2's last entry and whose cost is s2's messages', and its end, completed;
// no spawn is unended; s2's file is a minion's, its first entry naming its
// parent and call. A reload and a prompt write no second end (0089-MADR E5).
func entriesV0130File(t *testing.T) {
	st := goldenStore(t, false)
	h, root, skipped, err := st.Read(t.Context(), "s1")
	if err != nil || skipped != 0 || h.Version != 3 {
		t.Fatalf("[E5] the root's file: version %d, %d line(s) skipped, %v; want version 3, none skipped", h.Version, skipped, err)
	}
	spawns := customs[minionSpawn](root, customMinion)
	if len(spawns) != 1 || spawns[0].Session != "s2" || spawns[0].Parent != "s1" || spawns[0].Call != "c1" || spawns[0].Agent != "general" {
		t.Errorf("[E5] the root's spawn entries %+v, want one: s2 under s1, call c1, agent general", spawns)
	}
	if open := unended(root); len(open) != 0 {
		t.Errorf("[E5] the root's file has %d unended spawn(s), want none", len(open))
	}
	mh, mine, _, err := st.Read(t.Context(), "s2")
	if err != nil || len(mine) == 0 {
		t.Fatalf("[E5] s2's file: %d entries, %v", len(mine), err)
	}
	if !mh.Minion() || mh.ParentSession != "s1" {
		t.Errorf("[E5] s2's header: minion %v, parent %q; want a minion of s1", mh.Minion(), mh.ParentSession)
	}
	firsts := customs[minionFirst](mine[:1], customMinion)
	if len(firsts) != 1 || firsts[0].ParentSession != "s1" || firsts[0].ParentCall != "c1" || firsts[0].Depth != 1 {
		t.Errorf("[E5] s2's first entry %+v, want its parent s1, call c1, depth 1", firsts)
	}
	ups := rollUpsOf(root, "s2")
	if len(ups) != 1 || ups[0].Usage == nil {
		t.Fatalf("[E5] the root's file holds %d roll-up(s) of s2, want one", len(ups))
	}
	if m, _ := markOf(ups[0]); m.UpTo != mine[len(mine)-1].ID {
		t.Errorf("[E5] s2's roll-up mark is upTo %q, want s2's last entry %q", m.UpTo, mine[len(mine)-1].ID)
	}
	if want := ownCost(mine); !near(ups[0].Usage.Cost.Total, want) {
		t.Errorf("[E5] s2's roll-up costs %v, want s2's messages' %v", ups[0].Usage.Cost.Total, want)
	}
	if got := endStatuses(root, "s2"); !slices.Equal(got, []string{"completed"}) {
		t.Errorf("[E5] the root's file holds the end(s) %q of s2, want one, completed", got)
	}
	_, c := reopened(t, "E5", st, &syncBuffer{})
	loadRoot(t, "E5", c, t.TempDir())
	if _, err := prompt(t, c, "s1", "next"); err != nil {
		t.Fatalf("[E5] the loaded root's prompt: %v", err)
	}
	if got := endStatuses(storedEntries(t, st, "s1"), "s2"); !slices.Equal(got, []string{"completed"}) {
		t.Errorf("[E5] after a reload and a prompt the root's file holds the end(s) %q of s2, want its one, completed", got)
	}
}

// entriesV0130CrashPrefix: the golden's root file cut after its spawn entry,
// as a killed v0.13.0 process leaves it; today's reconcile, at the root's
// next live prompt, ends s2 interrupted, its roll-up read from s2's v0.13.0
// file (0089-MADR BR130, E5, L10).
func entriesV0130CrashPrefix(t *testing.T) {
	st := goldenStore(t, true)
	if open := unended(storedEntries(t, st, "s1")); len(open) != 1 || open[0].Session != "s2" {
		t.Fatalf("[E5,BR130] the cut root file has the unended spawn(s) %+v, want s2's alone", open)
	}
	_, c := reopened(t, "BR130", st, &syncBuffer{})
	loadRoot(t, "BR130", c, t.TempDir())
	if _, err := prompt(t, c, "s1", "next"); err != nil {
		t.Fatalf("[E5,BR130] the loaded root's prompt: %v", err)
	}
	root := storedEntries(t, st, "s1")
	got := endStatuses(root, "s2")
	if len(got) == 0 {
		t.Fatal("[E5,BR130] the v0.13.0 spawn s2 was not ended")
	}
	if !slices.Equal(got, []string{statusInterrupted}) {
		t.Errorf("[E5,BR130] the root's file holds the end(s) %q of s2, want one, interrupted", got)
	}
	mine := storedEntries(t, st, "s2")
	ups := rollUpsOf(root, "s2")
	if len(ups) != 1 || ups[0].Usage == nil {
		t.Fatalf("[E5,BR130] the root's file holds %d roll-up(s) of s2, want one", len(ups))
	}
	if want := sessionTotals(mine); ups[0].Usage.Input != want.input || ups[0].Usage.Output != want.output || want.input == 0 {
		t.Errorf("[E5,BR130] s2's roll-up counts %d in and %d out, want %d and %d, read from its v0.13.0 file",
			ups[0].Usage.Input, ups[0].Usage.Output, want.input, want.output)
	}
	if want := ownCost(mine); !near(ups[0].Usage.Cost.Total, want) {
		t.Errorf("[E5,BR130] s2's roll-up costs %v, want its v0.13.0 file's messages' %v", ups[0].Usage.Cost.Total, want)
	}
}
