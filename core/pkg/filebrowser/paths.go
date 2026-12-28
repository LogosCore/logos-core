package filebrowser

import (
	"regexp"
	"strings"

	"github.com/logoscore/logos-core/core/pkg/models"
)

// Paths as hosts write them: "/" and below on Unix; a drive ("C:\") and below
// on Windows; or an SMB network server ("\\server") and its shares
// ("\\server\share\...") across any platform, where case does not tell paths
// apart.

var (
	driveRoot  = regexp.MustCompile(`^[A-Za-z]:\\$`)
	bareDrive  = regexp.MustCompile(`^[A-Za-z]:$`)
	serverRoot = regexp.MustCompile(`^\\\\[^\\/?:*<>|"]+$`)
)

// SMBHost extracts the lowercased server host from a UNC path ("\\server" or
// "\\server\share\..."). Local Win32 device/extended prefixes ("\\?\" and
// "\\.\") return false.
func SMBHost(path string) (string, bool) {
	p := strings.TrimSpace(path)
	if !strings.HasPrefix(p, `\\`) {
		return "", false
	}
	rest := strings.ReplaceAll(p[2:], "/", `\`)
	host, _, _ := strings.Cut(rest, `\`)
	host = strings.TrimSpace(host)
	if host == "" || host == "." || host == ".." || host == "?" {
		return "", false
	}
	return strings.ToLower(host), true
}

// SMBScope normalizes a UNC path to either "\\<host>" or "\\<host>\<share>"
// for operation-level credential binding. Returns the lowercased host,
// lowercased pathKey, canonical path, and ok.
func SMBScope(path string) (host, pathKey, canonical string, ok bool) {
	h, valid := SMBHost(path)
	if !valid {
		return "", "", "", false
	}
	rest := strings.ReplaceAll(strings.TrimSpace(path)[2:], "/", `\`)
	var parts []string
	for _, seg := range strings.Split(rest, `\`) {
		if seg != "" {
			parts = append(parts, seg)
		}
	}
	if len(parts) == 0 {
		return "", "", "", false
	}
	if len(parts) == 1 {
		canonical = `\\` + parts[0]
		return h, `\\` + h, canonical, true
	}
	canonical = `\\` + parts[0] + `\` + parts[1]
	return h, strings.ToLower(canonical), canonical, true
}

const smbMachineSep = "/smb:"

// SMBSnapshotKey returns the machine-scoped snapshot key for an SMB host.
func SMBSnapshotKey(baseMachine, host string) string {
	return baseMachine + smbMachineSep + strings.ToLower(strings.TrimSpace(host))
}

// BaseMachine strips any "/smb:<host>" suffix from a snapshot key, returning
// the underlying machine key and the SMB host ("" when local).
func BaseMachine(snapshotKey string) (baseMachine, smbHost string) {
	if base, host, ok := strings.Cut(snapshotKey, smbMachineSep); ok && base != "" && host != "" {
		return base, host
	}
	return snapshotKey, ""
}

// SnapshotKey is the snapshot a path belongs to: an SMB network path feeds
// "<machine>/smb:<host>"; any local path feeds "<machine>".
func SnapshotKey(session models.MinionSession, path string) string {
	base := models.FsMachineKey(session)
	if host, ok := SMBHost(path); ok {
		return SMBSnapshotKey(base, host)
	}
	return base
}

// sepOf is the separator a path is written with: a Windows one has a drive
// or is a share's, and uses \.
func sepOf(path string) string {
	if strings.HasPrefix(path, `\\`) || (len(path) >= 2 && path[1] == ':') {
		return `\`
	}
	return "/"
}

// absolute: a path from a root, not one relative to a minion's directory.
// A Windows one may be written with / (C:/Users), as Windows takes it.
func absolute(path string) bool {
	return strings.HasPrefix(path, "/") || strings.HasPrefix(path, `\\`) ||
		(len(path) >= 3 && path[1] == ':' && (path[2] == '\\' || path[2] == '/'))
}

// isRoot: a path that is a file system's (or SMB server's) root.
func isRoot(path, sep string) bool {
	if sep == "/" {
		return path == "/"
	}
	if driveRoot.MatchString(path) {
		return true
	}
	if serverRoot.MatchString(path) {
		_, ok := SMBHost(path)
		return ok
	}
	return false
}

// clean drops a path's trailing separators, but a root's. A Windows path's
// / are \ (C:/Users is C:\Users, as Windows takes it), so a path typed either
// way is the same entry.
func clean(path, sep string) string {
	if sep == `\` {
		path = strings.ReplaceAll(path, "/", `\`)
		if bareDrive.MatchString(path) {
			return path + `\`
		}
	}
	for len(path) > 1 && strings.HasSuffix(path, sep) && !isRoot(path, sep) {
		path = strings.TrimSuffix(path, sep)
	}
	return path
}

func key(path, sep string) string {
	if sep == `\` {
		return strings.ToLower(path)
	}
	return path
}

// entryAt is the entry a path is: its parent ("" for a root), name and keys.
func entryAt(path, sep string) models.FsEntry {
	path = clean(path, sep)
	e := models.FsEntry{Path: path, PathKey: key(path, sep), Sep: sep}
	if isRoot(path, sep) {
		e.Name = path
	} else {
		i := strings.LastIndex(path, sep)
		parent := clean(path[:max(i, 0)], sep)
		if parent == "" {
			parent = sep
		}
		if sep == `\` && bareDrive.MatchString(path[:max(i, 0)]) {
			parent = path[:i+1]
		}
		e.Parent, e.ParentKey, e.Name = parent, key(parent, sep), path[i+1:]
	}
	e.NameKey = strings.ToLower(e.Name)
	return e
}

// child is the entry of name in folder.
func child(folder models.FsEntry, name string) models.FsEntry {
	p := folder.Path
	if !strings.HasSuffix(p, folder.Sep) {
		p += folder.Sep
	}
	return entryAt(p+name, folder.Sep)
}

// ancestors are the folders on the way to an entry, from its root.
func ancestors(e models.FsEntry) []models.FsEntry {
	var out []models.FsEntry
	for p := e; p.Parent != ""; {
		p = entryAt(p.Parent, e.Sep)
		out = append([]models.FsEntry{p}, out...)
	}
	return out
}

// pattern is the regular expression a machine search matches lowercase
// names with: a glob (with * or ?) whole, other text as a part.
func pattern(query string) string {
	q := strings.ToLower(strings.TrimSpace(query))
	if !strings.ContainsAny(q, "*?") {
		return regexp.QuoteMeta(q)
	}
	var b strings.Builder
	b.WriteString("^")
	for _, r := range q {
		switch r {
		case '*':
			b.WriteString(".*")
		case '?':
			b.WriteString(".")
		default:
			b.WriteString(regexp.QuoteMeta(string(r)))
		}
	}
	b.WriteString("$")
	return b.String()
}
