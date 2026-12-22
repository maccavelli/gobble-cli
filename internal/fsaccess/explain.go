package fsaccess

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// What gobble was doing when the file refused it (0092-MADR D1). Replace is a
// write through a temporary file and a rename, which on Windows another
// program holding the target refuses with "access denied" (0092-MADR F18).
const (
	Read    = "read"
	Write   = "write"
	Create  = "create"
	Lock    = "lock"
	List    = "list"
	Replace = "replace"
)

// Cause is why a file refused gobble, in the words of 0092-MADR D1.
type Cause int

// The causes. Denied, Owner, OwnerUnknown and ReadOnly are permission or
// ownership causes, which name a fix; the others name none (0092-MADR X7).
const (
	// CauseOther is any other error; the message gives the system's text.
	CauseOther Cause = iota
	// CauseDenied is access denied on a path the user owns.
	CauseDenied
	// CauseOwner is a path another account owns.
	CauseOwner
	// CauseOwnerUnknown is access denied on a path whose owner cannot be read
	// (Windows: the user lacks READ_CONTROL).
	CauseOwnerUnknown
	// CauseReadOnly is a file with the Windows read-only attribute.
	CauseReadOnly
	// CauseReadOnlyFS is a file system mounted or set read-only.
	CauseReadOnlyFS
	// CauseDiskFull is a disk with no space left.
	CauseDiskFull
	// CauseHeld is a file another program holds open (0092-MADR F18, K1g).
	CauseHeld
)

// Permission reports whether c is a permission or ownership cause, the only
// causes whose message names a command (0092-MADR X7).
func (c Cause) Permission() bool {
	switch c {
	case CauseDenied, CauseOwner, CauseOwnerUnknown, CauseReadOnly:
		return true
	default:
		return false
	}
}

// The doctor command the fix text names (0092-MADR D6, X12).
const (
	doctorFix   = "gobble doctor permissions --fix"
	doctorCheck = "gobble doctor permissions"
	asAdmin     = "from an administrator terminal opened as your own account (Run as administrator)"
	// outsideLinkFix is the fix for a symlink whose target, or the directory
	// above a dangling target, lies outside gobble's folders: no command
	// (0092-MADR SL2).
	outsideLinkFix = "the link points outside gobble's folders: remove it, or point it at a path inside them"
	// outsidePath follows the path in the fix for a path no registered role
	// directory holds, a link or not: no command (0092-MADR SL4).
	outsidePath = " is outside gobble's folders, so gobble gives no command for it"
)

// outsidePathFix is the fix for path when no registered role directory holds
// it: the path named, no command (0092-MADR SL4).
func outsidePathFix(path string) string { return path + outsidePath }

// Error is a file-access error explained: it names the path, the action, the
// cause and the fix, and wraps the original error so errors.Is and errors.As
// still match it (0092-MADR X13). It never holds a file's contents (X8).
type Error struct {
	// Path is the file or directory gobble was using.
	Path string
	// Action is what gobble was doing: Read, Write, Create, Lock, List or
	// Replace.
	Action string
	// Cause is why it was refused.
	Cause Cause
	// Owner is the owner's account name, or its SID or uid, when it was read
	// and is not the user; "" otherwise.
	Owner string
	// OwnerOf is the path whose owner was read, when it is not Path: the
	// target of a symlink at Path, or the nearest existing directory above a
	// path that does not exist.
	OwnerOf string
	// Target is what a symlink at Path resolves to, when the owner check
	// followed one (Unix, 0092-MADR SL1); "" otherwise.
	Target string
	// Fix is the command or step that repairs the cause, or "".
	Fix string
	// Err is the original error.
	Err error
}

// Error is the one-line message: the action and the path, the cause, and the
// fix when there is one.
func (e *Error) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "cannot %s %s: %s", e.Action, e.Path, e.causeText())
	if e.Fix != "" {
		b.WriteString("; ")
		b.WriteString(e.Fix)
	}
	return b.String()
}

// Unwrap is the original error.
func (e *Error) Unwrap() error { return e.Err }

func (e *Error) causeText() string {
	switch e.Cause {
	case CauseDenied:
		return "access denied"
	case CauseOwner:
		if e.Target != "" {
			if e.OwnerOf == e.Target {
				return fmt.Sprintf("access denied: it links to %s, which is owned by %s, not by you", e.Target, e.Owner)
			}
			return fmt.Sprintf("access denied: it links to %s; %s is owned by %s, not by you", e.Target, e.OwnerOf, e.Owner)
		}
		if e.OwnerOf != "" && e.OwnerOf != e.Path {
			return fmt.Sprintf("access denied: %s is owned by %s, not by you", e.OwnerOf, e.Owner)
		}
		return fmt.Sprintf("owned by %s, not by you", e.Owner)
	case CauseOwnerUnknown:
		return "access denied, and its owner cannot be read (likely cause: gobble ran as administrator once)"
	case CauseReadOnly:
		return "the file is read-only"
	case CauseReadOnlyFS:
		return "the file system is read-only"
	case CauseDiskFull:
		return "the disk is full"
	case CauseHeld:
		return "another program may be holding it"
	default:
		return osText(e.Err)
	}
}

// osText is err's own text without the path an *fs.PathError repeats.
func osText(err error) string {
	if pe, ok := errors.AsType[*fs.PathError](err); ok && pe.Err != nil {
		return pe.Err.Error()
	}
	if le, ok := errors.AsType[*os.LinkError](err); ok && le.Err != nil {
		return le.Err.Error()
	}
	if err == nil {
		return "unknown error"
	}
	return err.Error()
}

// facts is what the owner lookup read about a path: a seam a test replaces
// (0092-PLAN P1 step 2).
type facts struct {
	// at is the path inspected: the path itself, or the nearest existing
	// directory above it.
	at string
	// ownerKnown is false when the owner could not be read.
	ownerKnown bool
	// owner is the owner's account name, or its SID or uid.
	owner string
	// ownerIsUser is true when the owner is the token's user.
	ownerIsUser bool
	// readOnly is the Windows read-only attribute on a file.
	readOnly bool
	// target is what a symlink at the path resolves to, when the lookup
	// followed one (Unix); "" otherwise.
	target string
}

// windowsOS is runtime.GOOS on Windows, whose fix text differs (0092-MADR D1).
const windowsOS = "windows"

// The seams: the owner lookup, the user's login name for Unix's chown, the
// system whose fix text is given and whose path case rule the reporter
// follows, and the resolution of symlinks before a scope check. A test
// replaces them.
var (
	inspect     = inspectPath
	currentUser = userName
	goos        = runtime.GOOS
	resolve     = resolvePath
)

var roles struct {
	sync.Mutex
	dirs []string
}

// SetRoleDirs records gobble's role directories. A Unix ownership fix names
// a command only for a path one of them holds, and names the role directory
// that holds it, both resolved (0092-MADR D1, SL3, SL4); until they are
// recorded, no path is held. Empty entries are ignored.
func SetRoleDirs(dirs ...string) {
	var clean []string
	for _, d := range dirs {
		if d != "" {
			clean = append(clean, filepath.Clean(d))
		}
	}
	roles.Lock()
	roles.dirs = clean
	roles.Unlock()
}

// resolvePath is p with every symlink on it resolved: filepath.EvalSymlinks
// of p, or, when p does not exist, of its deepest existing ancestor with the
// rest of p joined back (0092-MADR SL3). ok is false when p cannot be
// resolved: a link loop, a link on the way that leads nowhere, or a
// component that cannot be read. Such a path is never inside gobble's
// folders. With pastDenied, a component the user may not search is walked
// past like an absent one, its ancestor resolved: gobble's own access
// stopped there too, so the part it could reach is what holds the path
// (0092-MADR SL4, for the held check only).
func resolvePath(p string, pastDenied bool) (string, bool) {
	p = filepath.Clean(p)
	var rest []string
	for {
		r, err := filepath.EvalSymlinks(p)
		if err == nil {
			return filepath.Join(append([]string{r}, rest...)...), true
		}
		denied := pastDenied && errors.Is(err, fs.ErrPermission)
		if !denied && !errors.Is(err, fs.ErrNotExist) {
			return "", false
		}
		if _, lerr := os.Lstat(p); !denied && !errors.Is(lerr, fs.ErrNotExist) {
			// p is there as a name, a link that leads nowhere, or cannot be
			// read: what lies past it is unknown.
			return "", false
		}
		parent := filepath.Dir(p)
		if parent == p {
			return "", false
		}
		rest = append([]string{filepath.Base(p)}, rest...)
		p = parent
	}
}

// scopeFor is the deepest registered role directory, resolved, that holds
// resolved, a resolved path; ok is false when none does (0092-MADR SL3,
// SL4).
func scopeFor(resolved string) (string, bool) {
	roles.Lock()
	dirs := roles.dirs
	roles.Unlock()
	best := ""
	for _, d := range dirs {
		rd, ok := resolve(d, false)
		if ok && under(resolved, rd) && len(rd) > len(best) {
			best = rd
		}
	}
	return best, best != ""
}

// heldBy is the resolved role directory that holds path's own entry: its
// directory resolved, past a component the user may not search, and its name
// kept, so a link at path is not followed here. ok is false when no
// registered role directory holds it (0092-MADR SL4).
func heldBy(path string) (string, bool) {
	path = filepath.Clean(path)
	dir, ok := resolve(filepath.Dir(path), true)
	if !ok {
		return "", false
	}
	return scopeFor(filepath.Join(dir, filepath.Base(path)))
}

// under reports whether path is dir or below it, component by component:
// dir followed by a separator begins path, so a sibling that shares dir's
// name as a prefix is not below it. Both are clean (0092-MADR SL3).
func under(path, dir string) bool {
	if path == dir {
		return true
	}
	if !strings.HasSuffix(dir, string(filepath.Separator)) {
		dir += string(filepath.Separator)
	}
	return strings.HasPrefix(path, dir)
}

// Explain wraps err, a failure to act on path, with D1's text: the path, the
// action, the cause in words and, for a permission or ownership cause, the
// fix. It returns nil for a nil err. An err that already holds an *Error, as
// itself, wrapped or joined, is returned as it is, so a caller's wrapping
// and the other errors of a join keep their text and still match errors.Is
// (0092-MADR X13). It never reads the file's contents.
func Explain(path, action string, err error) error {
	if err == nil {
		return nil
	}
	if _, ok := errors.AsType[*Error](err); ok {
		return err
	}
	e := &Error{Path: path, Action: action, Err: err}
	classify(e)
	e.Fix = fix(e)
	return e
}

// classify sets e's cause, and its owner when the lookup read one.
func classify(e *Error) {
	switch {
	case isDiskFull(e.Err):
		e.Cause = CauseDiskFull
		return
	case isReadOnlyFS(e.Err):
		e.Cause = CauseReadOnlyFS
		return
	case isHeld(e.Err):
		e.Cause = CauseHeld
		return
	case !errors.Is(e.Err, fs.ErrPermission):
		e.Cause = CauseOther
		return
	}
	f := inspect(e.Path)
	switch {
	case !f.ownerKnown && goos == windowsOS:
		e.Cause = CauseOwnerUnknown
	case f.ownerKnown && !f.ownerIsUser:
		e.Cause = CauseOwner
		e.Owner = f.owner
		e.OwnerOf = f.at
		e.Target = f.target
	case f.readOnly:
		e.Cause = CauseReadOnly
	case e.Action == Replace && goos == windowsOS:
		// A replace whose target the user owns: another program holding it
		// is refused with access denied too (0092-MADR F18, D1).
		e.Cause = CauseHeld
	default:
		e.Cause = CauseDenied
	}
}

// fix is the step that repairs e's cause, or "" (0092-MADR D1 as restated by
// X12).
func fix(e *Error) string {
	if !e.Cause.Permission() {
		return ""
	}
	if goos == windowsOS {
		if e.Cause == CauseOwner || e.Cause == CauseOwnerUnknown {
			return `run "` + doctorFix + `" ` + asAdmin
		}
		return `run "` + doctorFix + `"`
	}
	if e.Cause == CauseOwner {
		user := shellWord(currentUser())
		// No command for a path no registered role directory holds, a link
		// or not (0092-MADR SL4).
		role, held := heldBy(e.Path)
		if e.Target != "" {
			// A link to another account's file: the fix names the path whose
			// owner was read, the link's target or the directory above a
			// dangling one, not the role directory, and is not recursive
			// (0092-MADR SL1). It never names a path outside gobble's folders,
			// where a chown would hand a system folder to the user: the link is
			// to be removed or repointed (0092-MADR SL2). Both sides are
			// resolved first, so a folder link on the way cannot lead out
			// unseen, and the command names the resolved path (0092-MADR SL3).
			if !held {
				return outsidePathFix(e.Path)
			}
			at, inside := resolve(e.OwnerOf, false)
			if inside {
				_, inside = scopeFor(at)
			}
			if !inside {
				return outsideLinkFix
			}
			return `run sudo chown ` + user + ` ` + shellQuote(at) + `, then "` + doctorCheck + `" to check`
		}
		if !held {
			return outsidePathFix(e.Path)
		}
		return `run sudo chown -R ` + user + ` ` + shellQuote(role) + `, then "` + doctorCheck + `" to check`
	}
	return `run "` + doctorFix + `"`
}

// shellQuote is s as one POSIX shell word: single-quoted, each single quote
// in s closing the word, escaped with a backslash and reopening it, so a
// pasted command runs nothing the path holds (0092-MADR X14).
func shellQuote(s string) string {
	return `'` + strings.ReplaceAll(s, `'`, `'\''`) + `'`
}

// shellWord is s bare when it holds only characters a shell leaves alone,
// else shellQuote(s): the user's login name, which is usually plain.
func shellWord(s string) string {
	if s == "" {
		return shellQuote(s)
	}
	for _, r := range s {
		if !plainShellRune(r) {
			return shellQuote(s)
		}
	}
	return s
}

// plainShellRune reports a rune a POSIX shell gives no meaning in a word:
// an ASCII letter or digit, or one of ._-+@.
func plainShellRune(r rune) bool {
	switch {
	case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		return true
	default:
		return strings.ContainsRune("._-+@", r)
	}
}
