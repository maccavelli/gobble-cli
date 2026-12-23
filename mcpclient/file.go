package mcpclient

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"

	"github.com/maccavelli/gobble-cli/internal/filelock"
	"github.com/maccavelli/gobble-cli/internal/fsaccess"
	"github.com/maccavelli/gobble-cli/internal/fsx"
	"github.com/maccavelli/gobble-cli/jsonx"
)

// member is one name and value of a JSON object, in document order.
type member struct {
	name  string
	value jsontext.Value
}

var errNotObject = errors.New("not a JSON object")

// members are a JSON object's members in order. A repeated name, at any
// depth, is an error: no reader can tell which value was meant, and an edit
// would delete one (0039-MADR D3, Q6).
func members(b []byte) ([]member, error) {
	d := jsontext.NewDecoder(bytes.NewReader(b), jsonx.StrictOptions())
	tok, err := d.ReadToken()
	if err != nil {
		return nil, err
	}
	if tok.Kind() != '{' {
		return nil, errNotObject
	}
	var out []member
	for d.PeekKind() != '}' {
		tok, err := d.ReadToken()
		if err != nil {
			return nil, err
		}
		name := tok.String() // before the next read voids the token
		v, err := d.ReadValue()
		if err != nil {
			return nil, err
		}
		v = v.Clone() // the decoder reuses its buffer
		out = append(out, member{name: name, value: v})
	}
	if _, err := d.ReadToken(); err != nil {
		return nil, err
	}
	if _, err := d.ReadValue(); !errors.Is(err, io.EOF) {
		return nil, errors.New("unexpected data after the top-level object")
	}
	return out, nil
}

func find(ms []member, name string) (jsontext.Value, bool) {
	for _, m := range ms {
		if m.name == name {
			return m.value, true
		}
	}
	return nil, false
}

// object encodes members as one compact JSON object, in order.
func object(ms []member) (jsontext.Value, error) {
	var buf bytes.Buffer
	enc := jsontext.NewEncoder(&buf, jsonx.StrictOptions())
	if err := enc.WriteToken(jsontext.BeginObject); err != nil {
		return nil, err
	}
	for _, m := range ms {
		if err := enc.WriteToken(jsontext.String(m.name)); err != nil {
			return nil, err
		}
		if err := enc.WriteValue(m.value); err != nil {
			return nil, err
		}
	}
	if err := enc.WriteToken(jsontext.EndObject); err != nil {
		return nil, err
	}
	return bytes.TrimSpace(buf.Bytes()), nil
}

// Add adds a server entry to an mcp.json, creating the file when it is
// missing, as Pi's addMcpServerConfig does: an entry of the same name is
// replaced in place, and a new one goes last. The rest of the file is kept.
// replaced reports that an entry was replaced.
func Add(path, name string, entry jsontext.Value) (replaced bool, err error) {
	release, err := lockForEdit(path)
	if err != nil {
		return false, err
	}
	defer func() { err = errors.Join(err, release()) }()
	text, top, servers, err := readForEdit(path)
	if err != nil {
		return false, err
	}
	for i := range servers {
		if servers[i].name == name {
			servers[i].value, replaced = entry, true
		}
	}
	if !replaced {
		servers = append(servers, member{name: name, value: entry})
	}
	return replaced, writeEdit(path, text, top, servers)
}

// Remove removes a server entry from an mcp.json, keeping the rest of the
// file. It reports false, and writes nothing, when the file does not
// define the server.
func Remove(path, name string) (removed bool, err error) {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	release, err := lockForEdit(path)
	if err != nil {
		return false, err
	}
	defer func() { err = errors.Join(err, release()) }()
	text, top, servers, err := readForEdit(path)
	if err != nil {
		return false, err
	}
	i := slices.IndexFunc(servers, func(m member) bool { return m.name == name })
	if i < 0 {
		return false, nil
	}
	return true, writeEdit(path, text, top, slices.Delete(servers, i, i+1))
}

// lockForEdit takes mcp.json's edit lock, <path>.lock, creating its
// directory first, so a concurrent Add or Remove waits rather than losing an
// entry. It waits as filelock.EditPolicy says while another process holds
// it (0018-MADR D18; 0018-PLAN P7).
func lockForEdit(path string) (release func() error, err error) {
	// A refusal of the file system is D1's error naming the directory or the
	// lock; a lock another gobble holds keeps its text (0092-MADR K5c, L2, L3).
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fsaccess.Explain(filepath.Dir(path), fsaccess.Create, err)
	}
	release, err = filelock.Lock(context.Background(), path+".lock", filelock.EditPolicy)
	if err != nil {
		if explained := fsaccess.ExplainOS(path+".lock", fsaccess.Lock, err); isExplained(explained) {
			return nil, explained
		}
		return nil, fmt.Errorf("lock %s: %w", path, err)
	}
	return release, nil
}

// isExplained reports whether err holds D1's error.
func isExplained(err error) bool {
	_, ok := errors.AsType[*fsaccess.Error](err)
	return ok
}

// readForEdit reads an mcp.json for an edit; a missing file is empty.
func readForEdit(path string) (text []byte, top, servers []member, err error) {
	text, err = fsx.ReadRegularFile(path, fsx.ConfigLimit)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil, nil
	}
	if err != nil {
		return nil, nil, nil, fsaccess.Explain(path, fsaccess.Read, err) // 0092-MADR K5b
	}
	top, servers, err = parseFile(text)
	return text, top, servers, err
}

// indentation is Pi's: the first line's leading whitespace, else two
// spaces.
var indentation = regexp.MustCompile(`(?m)^([ \t]+)\S`)

// writeEdit writes the file back with servers as its mcpServers, in the
// file's own indentation and with a final newline, through fsx's atomic
// writer: beside the old file, synced, and renamed over it, so a failed
// write leaves the old one whole (0018-MADR D18).
func writeEdit(path string, text []byte, top, servers []member) error {
	obj, err := object(servers)
	if err != nil {
		return err
	}
	if i := slices.IndexFunc(top, func(m member) bool { return m.name == "mcpServers" }); i >= 0 {
		top[i].value = obj
	} else {
		top = append(top, member{name: "mcpServers", value: obj})
	}
	doc, err := object(top)
	if err != nil {
		return err
	}
	indent := "  "
	if m := indentation.FindSubmatch(text); m != nil {
		indent = string(m[1])
	}
	if err := doc.Indent(jsontext.WithIndent(indent)); err != nil {
		return err
	}
	// A new mcp.json is 0600: it can hold literal header and env values.
	if err := fsx.WriteFileMode(path, append(doc, '\n'), 0o600); err != nil {
		if explained := fsaccess.ExplainOS(path, fsaccess.Write, err); isExplained(explained) {
			return explained // 0092-MADR K5c
		}
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
