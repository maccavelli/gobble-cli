package acpext_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/maccavelli/gobble-cli/acpext"
)

// Requests is the frozen table gobble advertises: 0002-PLAN Phase 7's
// sixteen, 0005-PLAN F5-1's two, F5-2's one, 0022-PLAN P3's one and
// 0076-PLAN P3's one (pass 2, the owner's ruling), sorted.
func TestRequests(t *testing.T) {
	frozen := []string{
		"_gobble/abort_retry", "_gobble/cancel_minion", "_gobble/clear_queue", "_gobble/clone", "_gobble/compact", "_gobble/follow_up", "_gobble/fork",
		"_gobble/get_entries", "_gobble/get_fork_messages", "_gobble/get_last_assistant_text", "_gobble/get_messages",
		"_gobble/get_session_stats", "_gobble/get_state", "_gobble/set_auto_compaction", "_gobble/set_auto_retry", "_gobble/set_follow_up_mode",
		"_gobble/set_personality", "_gobble/set_session_name", "_gobble/set_steering_mode", "_gobble/steer", "_gobble/usage",
	}
	checkFrozen(t, "Requests()", acpext.Requests(), frozen)
}

// Notifications are gobble's four, sorted: 0076-PLAN P3 (pass 2, the
// owner's ruling) adds _gobble/turn_waiting.
func TestNotifications(t *testing.T) {
	want := []string{"_gobble/compaction", "_gobble/personality", "_gobble/retry", "_gobble/turn_waiting"}
	checkFrozen(t, "Notifications()", acpext.Notifications(), want)
}

// minionRows are the rows of 0076-MADR the minion methods' entries assert,
// so that a failure over one begins with its row (0076-PLAN "Row tags").
var minionRows = map[string]string{"_gobble/cancel_minion": "[R280] ", "_gobble/turn_waiting": "[R143] "}

// checkFrozen fails once for each frozen name the list lacks, tagged with
// its row when it has one; with none lacking, once for a list that differs.
func checkFrozen(t *testing.T, what string, got, want []string) {
	t.Helper()
	if slices.Equal(got, want) {
		return
	}
	lacking := false
	for _, w := range want {
		if !slices.Contains(got, w) {
			lacking = true
			t.Errorf("%s%s lacks %q: it is %q", minionRows[w], what, w, got)
		}
	}
	if !lacking {
		t.Errorf("%s = %q, want the frozen %q", what, got, want)
	}
}

// Both lists are sorted, distinct, disjoint and in gobble's namespace, and
// each call returns a slice of its own.
func TestNameLists(t *testing.T) {
	for _, list := range [][]string{acpext.Requests(), acpext.Notifications()} {
		if !slices.IsSorted(list) || len(slices.Compact(slices.Clone(list))) != len(list) {
			t.Errorf("%q is not sorted and distinct", list)
		}
		for _, m := range list {
			if !strings.HasPrefix(m, "_gobble/") {
				t.Errorf("%q is outside _gobble/", m)
			}
		}
	}
	for _, m := range acpext.Notifications() {
		if slices.Contains(acpext.Requests(), m) {
			t.Errorf("%s is both a request and a notification", m)
		}
	}
	r := acpext.Requests()
	r[0] = "changed"
	if acpext.Requests()[0] == "changed" {
		t.Error("Requests() returned a shared slice")
	}
}
