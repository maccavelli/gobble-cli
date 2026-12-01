package llmtest_test

import (
	"context"
	"errors"
	"testing"

	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
)

func TestRouter(t *testing.T) {
	parent, minion := llmtest.NewScript(llmtest.Text("parent")), llmtest.NewScript(llmtest.Text("minion"))
	r := llmtest.NewRouter(map[string]*llmtest.Script{"s-1": parent, "s-2": minion})
	if r.For("s-1") != llm.Provider(parent) || r.For("s-2") != llm.Provider(minion) {
		t.Fatal("For does not give each session its own script")
	}
	for _, err := range r.For("s-9").Stream(context.Background(), &llm.Request{}) {
		if !errors.Is(err, llmtest.ErrExhausted) {
			t.Errorf("an unscripted session's first event: %v, want ErrExhausted", err)
		}
		break
	}
}
