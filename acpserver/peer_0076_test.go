package acpserver

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/tool"
	"github.com/maccavelli/gobble-cli/tool/builtin"
)

// filesOnly are the client capabilities of a client that offers its files
// and nothing else.
var filesOnly = acp.ClientCapabilities{Fs: acp.FileSystemCapabilities{ReadTextFile: true, WriteTextFile: true}}

// peerSide is one connection of TestTwoPeersKeepTheirCapabilities_0076: its
// client, whether it offers files, and the session it opened.
type peerSide struct {
	name   string
	fs     bool
	client *acptest.Client
	conn   *acptest.Conn
	cwd    string
	id     acp.SessionId
}

// Two connections on one Agent keep their own client capabilities: the outer
// one *Agent serves, and a second an endpoint serves with a peer of its own,
// as a minion link's agent side will be. One client offers its files and the
// other does not; each initializes, opens a session and has the model write
// a file, and each write goes by its own peer's offer: through fs/
// write_text_file to the client that offers files, to the disk for the one
// that does not. Both orders are run, so a capability set the second
// initialize overwrote shows on either side (0076-MADR R88, Q6; PLAN P2).
func TestTwoPeersKeepTheirCapabilities_0076(t *testing.T) {
	for _, tc := range []struct {
		name                string
		outerFs, endpointFs bool
	}{
		{"outer_offers_files", true, false},
		{"endpoint_offers_files", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sides := twoPeers(t, tc.outerFs, tc.endpointFs)
			for _, sd := range sides {
				if _, err := prompt(t, sd.conn, sd.id, "write "+sd.name); err != nil {
					t.Fatalf("[R88] %s: prompt: %v", sd.name, err)
				}
			}
			for _, sd := range sides {
				checkPeerWrite(t, sd)
			}
			checkOwnUpdates(t, sides)
		})
	}
}

// twoPeers starts one Agent with an outer connection and an endpoint's,
// each offering files or not, initializes both before either opens a
// session, and opens one session on each in a directory of its own. The
// model writes outer.txt on its first turn and endpoint.txt on its second.
func twoPeers(t *testing.T, outerFs, endpointFs bool) []*peerSide {
	t.Helper()
	model := llmtest.NewScript(
		llmtest.ToolCall("w1", "write", `{"path":"outer.txt","content":"outer\n"}`), llmtest.Text("ok"),
		llmtest.ToolCall("w2", "write", `{"path":"endpoint.txt","content":"endpoint\n"}`), llmtest.Text("ok"),
	)
	ag := New(Options{Version: "1.2.3", NewID: counterIDs(), Tools: []tool.Tool{builtin.Write()},
		Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return model, nil }})
	t.Cleanup(func() {
		if err := ag.Close(); err != nil {
			t.Error(err)
		}
	})
	sides := []*peerSide{{name: "outer", fs: outerFs}, {name: "endpoint", fs: endpointFs}}
	for _, sd := range sides {
		sd.client = &acptest.Client{Allow: true}
		if sd.fs {
			sd.client.Files = map[string]string{}
		}
	}
	// The outer connection is bound as every other test binds it; the
	// endpoint's peer is bound by the SDK's constructor, through
	// endpoint.SetAgentConnection.
	sides[0].conn = acptest.Connect(t, ag, sides[0].client)
	ag.SetConnection(sides[0].conn.Agent)
	sides[1].conn = acptest.Connect(t, &endpoint{a: ag, p: &peer{internal: true}}, sides[1].client)
	for _, sd := range sides {
		caps := acp.ClientCapabilities{}
		if sd.fs {
			caps = filesOnly
		}
		if _, err := sd.conn.Client.Initialize(t.Context(), acp.InitializeRequest{ProtocolVersion: acp.ProtocolVersionNumber,
			ClientCapabilities: caps, ClientInfo: &acp.Implementation{Name: "test-" + sd.name, Version: "0.0.0"}}); err != nil {
			t.Fatalf("[R88] %s: initialize: %v", sd.name, err)
		}
	}
	for _, sd := range sides {
		sd.cwd = t.TempDir()
		sd.id = newSession(t, sd.conn, sd.cwd, nil).SessionId
	}
	return sides
}

// checkPeerWrite checks that side sd's write went by its own peer's offer:
// to its client's files, and not the disk, when it offers files; to the
// disk, its client never asked, when it does not.
func checkPeerWrite(t *testing.T, sd *peerSide) {
	t.Helper()
	path := filepath.Join(sd.cwd, sd.name+".txt")
	want := sd.name + "\n"
	disk, diskErr := os.ReadFile(path)
	if !sd.fs {
		if got := sd.client.FileCalls(); len(got) != 0 {
			t.Errorf("[R88] %s offers no files: its client was asked %v, want nothing", sd.name, got)
		}
		if diskErr != nil || string(disk) != want {
			t.Errorf("[R88] %s offers no files: %s on disk %q, %v; want %q", sd.name, path, disk, diskErr, want)
		}
		return
	}
	if got := sd.client.FileCalls(); !slices.Equal(got, []string{"write " + path}) {
		t.Errorf("[R88] %s offers files: its client's file calls %v, want one write of %s", sd.name, got, path)
	}
	if got := sd.client.Files[path]; got != want {
		t.Errorf("[R88] %s offers files: its client holds %q, want %q", sd.name, got, want)
	}
	if !os.IsNotExist(diskErr) {
		t.Errorf("[R88] %s offers files: %s on disk (%q, %v), want none", sd.name, path, disk, diskErr)
	}
}

// checkOwnUpdates checks that each session's updates went to its own peer's
// client alone.
func checkOwnUpdates(t *testing.T, sides []*peerSide) {
	t.Helper()
	for i, sd := range sides {
		other := sides[1-i]
		for _, n := range sd.client.Updates() {
			if n.SessionId == other.id {
				t.Errorf("[R88] %s's client got an update of %s's session %s", sd.name, other.name, other.id)
				break
			}
		}
	}
}
