package cli

import (
	"context"
	"strings"
	"testing"

	"github.com/maccavelli/gobble-cli/llm/provider"
)

// An interrupt after the guards and before the save keeps nothing: the
// outcome holds no download, the current document is the one before the
// refresh, and gobble models refresh's words for it name the cancel
// (0077-MADR M2, M3; the owner's "Keep nothing from an interrupted download
// (Recommended)").
func TestInterruptedRefreshKeepsNothing_0077(t *testing.T) {
	r := newDataRun(t, triggerReply())
	before := provider.CurrentModelData()
	t.Cleanup(func() { provider.SetCurrentModelData(before) })
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	old := modelDataGuarded
	modelDataGuarded = cancel // the interrupt lands once the download passed the guards
	t.Cleanup(func() { modelDataGuarded = old })
	out := r.e.refreshModelData(ctx, modelDataCommand, false)
	if out.Result != attemptCanceled {
		t.Fatalf("result %s; want canceled", out.Result)
	}
	if out.Data != nil {
		t.Errorf("the outcome holds the download %p; want none", out.Data)
	}
	if got := provider.CurrentModelData(); got != before {
		t.Errorf("the current document is %p; want the one before the refresh, %p", got, before)
	}
	if _, err := refreshWords(out); err == nil || !strings.Contains(err.Error(), ": canceled; ") {
		t.Errorf("refreshWords: %v; want the canceled line", err)
	}
}
