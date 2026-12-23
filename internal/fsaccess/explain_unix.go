//go:build unix

package fsaccess

import (
	"errors"
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"syscall"
)

// maxLinks bounds the symlinks inspectPath follows, as the kernel's own
// limit does, so a loop ends.
const maxLinks = 40

// inspectPath reads the owner of path, or, when path does not exist or its
// directory cannot be searched, of the nearest directory above it that can
// be read. A symlink is followed to its target, whose owner is the one that
// refuses gobble, and target says where it led (0092-MADR SL1). A mode-only
// fault is the user's own entry (0092-MADR D1). A ".." in path or in a
// link's target is taken as the system takes it, after the components
// before it are resolved; when one of those cannot be resolved, no owner is
// read (0092-MADR SL5).
func inspectPath(path string) facts {
	p, ok := physical(path, false)
	if !ok {
		return facts{at: path}
	}
	target, walked := "", false
	for hops := 0; ; {
		fi, err := os.Lstat(p)
		if err == nil && fi.Mode()&fs.ModeSymlink != 0 && hops < maxLinks {
			if dest, rerr := os.Readlink(p); rerr == nil {
				if !filepath.IsAbs(dest) {
					// Not filepath.Join, which cleans a ".." lexically.
					dest = filepath.Dir(p) + string(filepath.Separator) + dest
				}
				next, ok := physical(dest, false)
				if !ok {
					if walked {
						return facts{at: filepath.Clean(dest), target: target}
					}
					return facts{at: filepath.Clean(dest), target: filepath.Clean(dest)}
				}
				p = next
				if !walked {
					// A link on the path itself, not a directory met while
					// walking up from a path that does not exist.
					target = p
				}
				hops++
				continue
			}
		}
		if err == nil {
			st, ok := fi.Sys().(*syscall.Stat_t)
			if !ok {
				return facts{at: p, target: target}
			}
			uid := int(st.Uid)
			return facts{at: p, target: target, ownerKnown: true, owner: uidName(uid), ownerIsUser: uid == os.Getuid()}
		}
		if !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, fs.ErrPermission) {
			return facts{at: p, target: target}
		}
		parent := filepath.Dir(p)
		if parent == p {
			return facts{at: p, target: target}
		}
		p, walked = parent, true
	}
}

// uidName is the account name of uid, or "uid <n>" when it does not resolve.
func uidName(uid int) string {
	id := strconv.Itoa(uid)
	if u, err := user.LookupId(id); err == nil && u.Username != "" {
		return u.Username
	}
	return "uid " + id
}

// userName is the login name sudo chown is given: the user's name, or its
// uid when it does not resolve.
func userName() string {
	if u, err := user.Current(); err == nil && u.Username != "" {
		return u.Username
	}
	return strconv.Itoa(os.Getuid())
}

// isDiskFull reports a disk with no space left.
func isDiskFull(err error) bool { return errors.Is(err, syscall.ENOSPC) }

// isReadOnlyFS reports a read-only file system.
func isReadOnlyFS(err error) bool { return errors.Is(err, syscall.EROFS) }

// isHeld is false: a Unix file another program holds open does not refuse
// gobble.
func isHeld(error) bool { return false }
