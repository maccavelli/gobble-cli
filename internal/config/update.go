package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/maccavelli/gobble-cli/internal/fsaccess"
	"github.com/maccavelli/gobble-cli/internal/fsx"
)

// Init writes Template() to file, creating its directory; an existing file
// is an error (0018-MADR D9).
func Init(file string) (err error) {
	release, err := lockSettings(file)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, release()) }()
	switch _, err := os.Stat(file); {
	case err == nil:
		return fmt.Errorf("%s already exists; gobble config update adds the settings it lacks", file)
	case !errors.Is(err, fs.ErrNotExist):
		return fsaccess.Explain(file, fsaccess.Read, err) // 0092-MADR K5c
	}
	return fsaccess.ExplainOS(file, fsaccess.Create, fsx.WriteFileMode(file, Template(), 0o644))
}

// Update adds the template's blocks for keys the file lacks, active or
// commented-out, without changing an existing line (D9). It returns the
// keys it added and a "+"-prefixed listing of the lines; with dryRun it
// writes nothing.
func Update(file string, dryRun bool) (added []string, preview []byte, err error) {
	release, err := lockSettings(file)
	if err != nil {
		return nil, nil, err
	}
	defer func() { err = errors.Join(err, release()) }()
	data, err := fsx.ReadRegularFile(file, fsx.ConfigLimit)
	if err != nil {
		return nil, nil, err
	}
	out, added, preview, err := grow(file, data)
	if err != nil || len(added) == 0 || dryRun {
		return added, preview, err
	}
	return added, preview, fsx.WriteFileMode(file, out, 0o644)
}

// ruler is a section's ruler line in the template.
var ruler = regexp.MustCompile(`^# -+$`)

// tmplBlock is a run of the template's non-blank lines holding keys: its
// prose and its commented key lines.
type tmplBlock struct {
	section int
	text    []string
	keys    []tmplKey         // leaf keys, in order
	groups  map[string]string // each group's commented line, by path
}

type tmplKey struct {
	path string
	line string // its commented line, as the template writes it
}

// templateLayout splits the template into its section headings (ruler,
// title, ruler) and its key blocks.
func templateLayout() (headings [][]string, blocks []tmplBlock) {
	var run []string
	var stack []string
	flush := func() {
		switch {
		case len(run) == 3 && ruler.MatchString(run[0]) && ruler.MatchString(run[2]):
			headings = append(headings, run)
		case len(run) > 0:
			b := tmplBlock{section: len(headings) - 1, text: run, groups: map[string]string{}}
			for _, line := range run {
				ind, key, rest, ok := commentedKey(line)
				if !ok || ind%2 != 0 || ind/2 > len(stack) {
					continue
				}
				stack = append(stack[:ind/2], key)
				if strings.TrimSpace(rest) != "" {
					b.keys = append(b.keys, tmplKey{path: strings.Join(stack, "."), line: line})
				} else {
					b.groups[strings.Join(stack, ".")] = line
				}
			}
			if len(b.keys) > 0 {
				blocks = append(blocks, b)
			}
		}
		run = nil
	}
	for line := range strings.SplitSeq(strings.TrimRight(string(Template()), "\n"), "\n") {
		if strings.TrimSpace(line) == "" {
			flush()
			continue
		}
		run = append(run, line)
	}
	flush()
	return headings, blocks
}

// activeKey is an uncommented key line, as far as its name and indentation:
// the name plain, "double-quoted" or 'single-quoted', and spaces allowed
// before the colon (0076-MADR R323). A quoted name holding an escape, or
// any character a settings key cannot hold, is no settings key: unread.
var activeKey = regexp.MustCompile(`^( *)(?:"([A-Za-z][A-Za-z0-9_-]*)"|'([A-Za-z][A-Za-z0-9_-]*)'|([A-Za-z][A-Za-z0-9_-]*)) *:`)

// keyLines is the 0-based last line each key occupies in the file, active
// or commented-out, by path. Paths are built from the key lines above by
// indentation, two spaces a level.
func keyLines(l *lines) map[string]int {
	out := map[string]int{}
	var stack []string
	for i, line := range l.text {
		ind, key, ok := 0, "", false
		if m := activeKey.FindStringSubmatch(line); m != nil {
			ind, key, ok = len(m[1]), m[2]+m[3]+m[4], true // one of the three is the name
		} else if cind, ckey, _, cok := commentedKey(line); cok {
			ind, key, ok = cind, ckey, true
		}
		if !ok || ind%2 != 0 || ind/2 > len(stack) {
			continue
		}
		stack = append(stack[:ind/2], key)
		out[strings.Join(stack, ".")] = i
	}
	return out
}

// insertion is lines to put before the file's line at; a block is set off
// by blank lines, a single key line is not. Insertions at one point go in
// rank order, then in the order they were made (0076-MADR R318).
type insertion struct {
	at, order int
	text      []string
	block     bool
	rank      int
}

// The ranks of insertions at one point: a key or group line that follows
// the line above, then whole blocks, then a line that leads the file's
// line at.
const (
	rankFollows = iota
	rankBlock
	rankLeads
)

// grow computes Update's result: the new file, the keys added and the
// preview, and checks that every old line is kept, in order, and that the
// settings read as before.
func grow(file string, data []byte) ([]byte, []string, []byte, error) {
	root, ds := Parse(file, data)
	if root == nil {
		return nil, nil, nil, diagnosticsError(ds)
	}
	l := splitLines(data)
	first := keyLines(l) // each path's own line, which a line placed before it precedes (R322)
	present := maps.Clone(first)
	for _, k := range Keys {
		steps, err := lookup(root, k.Path)
		if err != nil {
			continue
		}
		// The YAML's own key lines too, for a key or group line the line
		// scanner cannot read, such as an escaped one (R322, R323).
		segs := strings.Split(k.Path, ".")
		for i, s := range steps {
			path := strings.Join(segs[:i+1], ".")
			first[path], present[path] = s.key.Line-1, s.key.Line-1
		}
		if len(steps) == len(segs) { // a leaf's last line, its value's
			s := steps[len(steps)-1]
			present[k.Path] = lastLine(l, s.key, s.value) - 1
		}
	}
	headings, blocks := templateLayout()
	var ins []insertion
	var added []string
	pos := map[string]int{} // a key's insertion point, once it has one
	after := func(path string) (int, bool) {
		if at, ok := pos[path]; ok {
			return at, true
		}
		if line, ok := present[path]; ok {
			return line + 1, true
		}
		return 0, false
	}
	add := func(i insertion) {
		i.order = len(ins)
		ins = append(ins, i)
	}
	headed := map[int]bool{}
	for bi, b := range blocks {
		var missing []tmplKey
		for _, k := range b.keys {
			if _, ok := present[k.path]; !ok {
				missing = append(missing, k)
			}
		}
		if len(missing) == 0 {
			continue
		}
		for _, k := range missing {
			added = append(added, k.path)
		}
		if len(missing) < len(b.keys) {
			p := partial{block: b, after: after, first: first, pos: pos, led: map[string]bool{}, add: add}
			for ki, k := range b.keys {
				if !slices.Contains(missing, k) {
					continue
				}
				if path, ok := p.placeKey(ki); !ok {
					return nil, nil, nil, unsafeEdit(file, path)
				}
			}
			continue
		}
		at, ok := blockPoint(blocks, bi, after)
		if !ok {
			at, ok = headingPoint(l, headings[b.section])
		}
		if !ok {
			at = len(l.text)
			if !headed[b.section] {
				add(insertion{at: at, text: headings[b.section], block: true, rank: rankBlock})
				headed[b.section] = true
			}
		}
		add(insertion{at: at, text: b.text, block: true, rank: rankBlock})
		for _, k := range b.keys {
			pos[k.path] = at
		}
	}
	if len(ins) == 0 {
		return data, nil, nil, nil
	}
	out, preview := place(l, ins)
	if !keepsEveryLine(data, out) || !readsSame(file, root, out) {
		return nil, nil, nil, fmt.Errorf("%s: the update could not be applied safely; the file is unchanged", file)
	}
	return out, added, preview, nil
}

// partial places the missing keys of a partly present block.
type partial struct {
	block tmplBlock
	after func(string) (int, bool)
	first map[string]int // each path's own line in the file, its key's (R322)
	pos   map[string]int
	led   map[string]bool // an inserted line that leads the file's line at its point
	add   func(insertion)
}

// point is where a line goes: before the file's line at. lead marks a
// line placed before a later key's, which goes after any whole block
// added at the same point; any other follows the line above, and goes
// before them (0076-MADR R318).
type point struct {
	at   int
	lead bool
}

// insert adds line for path at pt.
func (p partial) insert(path, line string, pt point) {
	rank := rankFollows
	if pt.lead {
		rank = rankLeads
	}
	p.add(insertion{at: pt.at, text: []string{line}, rank: rank})
	p.pos[path], p.led[path] = pt.at, pt.lead
}

// placeKey inserts the block's key ki, and first its group's line when the
// file has none (0076-MADR R313, R314). It returns the path it could not
// place.
func (p partial) placeKey(ki int) (string, bool) {
	k := p.block.keys[ki]
	group := groupOf(k.path)
	p.placeGroup(group)
	pt, ok := p.siblingPoint(ki, group)
	if !ok {
		return k.path, false
	}
	p.insert(k.path, k.line, pt)
	return "", true
}

// placeGroup inserts the template's line for group when the file has none,
// where a key of its parent group would go (R314). A group it cannot place
// leaves its key without an anchor, which placeKey refuses.
func (p partial) placeGroup(group string) {
	if group == "" {
		return
	}
	if _, ok := p.after(group); ok {
		return
	}
	first := slices.IndexFunc(p.block.keys, func(k tmplKey) bool { return strings.HasPrefix(k.path, group+".") })
	if pt, ok := p.siblingPoint(first, groupOf(group)); ok {
		p.insert(group, p.block.groups[group], pt)
	}
}

// groupOf is the group a dotted path sits in, "" at the top.
func groupOf(path string) string {
	if group, _, ok := strings.CutLast(path, "."); ok {
		return group
	}
	return ""
}

// siblingPoint is where the block's key ki goes, inside group: after its
// nearest earlier key in the group, or else before its nearest later one
// there, or else after the group's own line (0076-MADR R313, R314). A
// neighbour inside a nested group of group stands for that whole child:
// after the child's last line, or before its own (R319).
func (p partial) siblingPoint(ki int, group string) (point, bool) {
	keys := p.block.keys
	in := func(path string) bool { return group == "" || strings.HasPrefix(path, group+".") }
	for j := ki - 1; j >= 0; j-- {
		if !in(keys[j].path) {
			continue
		}
		if _, ok := p.after(keys[j].path); ok {
			return p.endOf(childOf(group, keys[j].path)), true
		}
	}
	for j := ki + 1; j < len(keys); j++ {
		if !in(keys[j].path) {
			continue
		}
		if line, ok := p.first[childOf(group, keys[j].path)]; ok {
			return point{at: line, lead: true}, true
		}
	}
	if group != "" {
		at, ok := p.after(group)
		return point{at: at, lead: p.led[group]}, ok
	}
	return point{}, false
}

// endOf is the point after c's last line: c's own for a key, the last of
// its keys' for a nested group (R319). It leads when that line does.
func (p partial) endOf(c string) point {
	at, _ := p.after(c)
	end := point{at: at, lead: p.led[c]}
	for _, k := range p.block.keys {
		if !strings.HasPrefix(k.path, c+".") {
			continue
		}
		// A key past c's own line follows: one inserted leading a line
		// leads a neighbour in c, whose line ends later still.
		if at, ok := p.after(k.path); ok && at > end.at {
			end = point{at: at}
		}
	}
	return end
}

// childOf is the path directly under group that holds path: path itself,
// or the nested group it sits in (R319).
func childOf(group, path string) string {
	rest := path
	if group != "" {
		rest = strings.TrimPrefix(path, group+".")
	}
	head, _, _ := strings.Cut(rest, ".")
	if group == "" {
		return head
	}
	return group + "." + head
}

// blockPoint is after the nearest earlier block of the same section that
// the file has.
func blockPoint(blocks []tmplBlock, bi int, after func(string) (int, bool)) (int, bool) {
	for j := bi - 1; j >= 0 && blocks[j].section == blocks[bi].section; j-- {
		best, found := 0, false
		for _, k := range blocks[j].keys {
			if at, ok := after(k.path); ok {
				best, found = max(best, at), true
			}
		}
		if found {
			return best, true
		}
	}
	return 0, false
}

// headingPoint is after the section's heading in the file: its title line
// with a ruler below it.
func headingPoint(l *lines, heading []string) (int, bool) {
	for i := 0; i+1 < len(l.text); i++ {
		if l.text[i] == heading[1] && ruler.MatchString(l.text[i+1]) {
			return i + 2, true
		}
	}
	return 0, false
}

// place inserts each group of insertions before its line, blocks set off
// by one blank line each side, and returns the file and the preview.
func place(l *lines, ins []insertion) ([]byte, []byte) {
	groups := map[int][]insertion{}
	for _, i := range ins {
		groups[i.at] = append(groups[i.at], i)
	}
	var ops []op
	var preview bytes.Buffer
	for _, at := range slices.Sorted(maps.Keys(groups)) {
		here := groups[at]
		slices.SortStableFunc(here, func(a, b insertion) int { return a.rank - b.rank }) // R318
		var text []string
		block := false
		for _, i := range here {
			if block && !i.block {
				text = append(text, "") // a leading line after a block starts its own
				block = false
			}
			if i.block {
				text = append(text, "")
				block = true
			}
			text = append(text, i.text...)
		}
		if block && at < len(l.text) && strings.TrimSpace(l.text[at]) != "" {
			text = append(text, "")
		}
		for _, t := range text {
			preview.WriteString("+" + t + "\n")
		}
		ops = append(ops, op{from: at, to: at, text: text})
	}
	l.apply(ops)
	return l.bytes(), preview.Bytes()
}

// keepsEveryLine reports whether every line of old is in out, in order.
func keepsEveryLine(old, out []byte) bool {
	a, b := splitLines(old), splitLines(out)
	j := 0
	for i, t := range a.text {
		for j < len(b.text) && (b.text[j] != t || (b.eol[j] != a.eol[i] && i != len(a.text)-1)) {
			j++
		}
		if j == len(b.text) {
			return false
		}
		j++
	}
	return true
}

// readsSame reports whether out holds the same settings as root.
func readsSame(file string, root *yaml.Node, out []byte) bool {
	r, _ := Parse(file, out)
	return r != nil && maps.Equal(flatten(root), flatten(r))
}
