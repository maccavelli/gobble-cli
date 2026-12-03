package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/maccavelli/gobble-cli/internal/config"
)

// acpserver's minion defaults are what this generator writes from the
// settings template's defaults, so the two have one source; a list key
// with a default it cannot write is refused (0076-MADR R334).
func TestMinionDefaultsGenerated_0076(t *testing.T) {
	t.Run("committed", func(t *testing.T) {
		want, err := render(config.Defaults().Subagents)
		if err != nil {
			t.Fatalf("[R334] render: %v", err)
		}
		got, err := os.ReadFile(filepath.Join("..", "..", "..", "acpserver", "subagentdefaults_gen.go"))
		if err != nil {
			t.Fatalf("[R334] %v", err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("[R334] acpserver/subagentdefaults_gen.go is stale: run go run ./internal/config/genminion; it should be:\n%s", want)
		}
	})
	t.Run("list_default_refused", func(t *testing.T) {
		d := config.Defaults().Subagents
		d.Resources = []string{"db"}
		if _, err := render(d); err == nil || !strings.Contains(err.Error(), "list") {
			t.Errorf("[R334] a list key's default was dropped: %v", err)
		}
	})
}
