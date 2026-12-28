package filebrowser

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
)

// CollectedFile is a complete host download, screenshot, or recording core
// holds for a machine (docs: contracts/file-browser.md, Exporting and syncing
// downloaded files). Recording selects the recording opener; Version is its
// representation's ETag when no SHA-256 is available.
type CollectedFile struct {
	Machine     string
	HostPath    string
	Sep         string
	ExportPath  string
	RelPath     string
	FileID      uuid.UUID
	Size        int64
	SHA256      []byte
	ContentType string
	ModTime     time.Time
	Recording   bool
	Version     string
}

// CollectedNode is a directory or file in a virtual read-only tree of
// collected downloads (used by the machine, legacy session, and operation WebDAV views).
type CollectedNode struct {
	Name     string
	Path     string // slash-separated relative path from tree root; "" at root
	IsDir    bool
	ModTime  time.Time
	File     *CollectedFile
	Children []*CollectedNode

	byName    map[string]*CollectedNode
	byLower   map[string]*CollectedNode
	foldChild bool
}

// fileBatchLookup is satisfied by *minionfiles.Service for single-query batch
// resolution of MinionFile records.
type fileBatchLookup interface {
	FilesByIDs(ctx context.Context, fileIDs []uuid.UUID) (map[uuid.UUID]models.MinionFile, error)
}

type fileByIDLookup interface {
	FileByID(ctx context.Context, fileID uuid.UUID) (*models.MinionFile, error)
}

// IsAbsolutePath reports whether hostPath is an absolute Unix, Windows drive,
// or Windows UNC path.
func IsAbsolutePath(hostPath string) bool {
	return absolute(strings.TrimSpace(hostPath))
}

// ExportSegments turns an absolute host path into safe, cross-platform path
// segments:
//   - "/" -> []
//   - "/etc/ssh/sshd_config" -> ["etc", "ssh", "sshd_config"]
//   - "C:\" -> ["C"]
//   - "C:\Users\alice\loot.kdbx" -> ["C", "Users", "alice", "loot.kdbx"]
//   - "\\filesrv\share\policies.xml" -> ["UNC", "filesrv", "share", "policies.xml"]
//
// It returns ok=false for relative paths or paths containing "." / ".." /
// control characters.
func ExportSegments(hostPath, sep string) ([]string, bool) {
	if sep == "" {
		sep = sepOf(hostPath)
	}
	if !absolute(hostPath) {
		return nil, false
	}
	p := clean(hostPath, sep)
	var raw []string
	if sep == `\` {
		switch {
		case strings.HasPrefix(p, `\\`):
			if _, ok := SMBHost(p); !ok {
				return nil, false
			}
			rest := strings.TrimPrefix(p, `\\`)
			rest = strings.TrimSuffix(rest, `\`)
			parts := strings.Split(rest, `\`)
			if len(parts) < 1 || parts[0] == "" {
				return nil, false
			}
			raw = append([]string{"UNC"}, parts...)
		case len(p) >= 3 && p[1] == ':' && p[2] == '\\':
			drive := string(p[0])
			if !((drive[0] >= 'A' && drive[0] <= 'Z') || (drive[0] >= 'a' && drive[0] <= 'z')) {
				return nil, false
			}
			rest := p[3:]
			if rest == "" {
				raw = []string{strings.ToUpper(drive)}
			} else {
				raw = append([]string{strings.ToUpper(drive)}, strings.Split(rest, `\`)...)
			}
		default:
			return nil, false
		}
	} else {
		if p == "/" {
			return []string{}, true
		}
		rest := strings.TrimPrefix(p, "/")
		raw = strings.Split(rest, "/")
	}

	out := make([]string, 0, len(raw))
	for _, seg := range raw {
		if !validExportSegment(seg) {
			return nil, false
		}
		out = append(out, seg)
	}
	return out, true
}

func validExportSegment(seg string) bool {
	if seg == "" || seg == "." || seg == ".." {
		return false
	}
	for _, r := range seg {
		if r == '/' || r == '\\' || r == 0 || unicode.IsControl(r) {
			return false
		}
	}
	return true
}

// ExportPath maps a host file path to its archive / WebDAV relative "/" path.
// File system roots ("/", "C:\", "\\server", "\\server\share") are folders,
// not files, and return ok=false.
func ExportPath(hostPath, sep string) (string, bool) {
	if sep == "" {
		sep = sepOf(hostPath)
	}
	cleaned := clean(hostPath, sep)
	if !absolute(hostPath) || isRoot(cleaned, sep) {
		return "", false
	}
	segs, ok := ExportSegments(hostPath, sep)
	if !ok || len(segs) == 0 {
		return "", false
	}
	if strings.HasPrefix(cleaned, `\\`) && len(segs) < 4 {
		// ["UNC", "<host>"] and ["UNC", "<host>", "<share>"] are server/share roots, not files.
		return "", false
	}
	return strings.Join(segs, "/"), true
}

// SubtreeRelPath returns e's "/" path relative to folderPath (or its full
// ExportPath when folderPath is empty), and whether e belongs to that subtree.
func SubtreeRelPath(e models.FsEntry, folderPath string) (string, bool) {
	if !absolute(e.Path) || isRoot(clean(e.Path, e.Sep), e.Sep) {
		return "", false
	}
	eSegs, ok := ExportSegments(e.Path, e.Sep)
	if !ok || len(eSegs) == 0 {
		return "", false
	}
	if strings.TrimSpace(folderPath) == "" {
		return strings.Join(eSegs, "/"), true
	}
	fSep := sepOf(folderPath)
	if fSep != e.Sep {
		return "", false
	}
	fSegs, ok := ExportSegments(folderPath, fSep)
	if !ok || len(fSegs) > len(eSegs) {
		return "", false
	}
	for i := range fSegs {
		if fSep == `\` {
			if !strings.EqualFold(fSegs[i], eSegs[i]) {
				return "", false
			}
		} else if fSegs[i] != eSegs[i] {
			return "", false
		}
	}
	if len(fSegs) == len(eSegs) {
		return eSegs[len(eSegs)-1], true
	}
	return strings.Join(eSegs[len(fSegs):], "/"), true
}

// MachineDAVName turns a snapshot machine key ("<source>:<value>" or
// "session:<uuid>") into a cross-platform folder name ("<source>_<value>" or
// "session_<uuid>").
func MachineDAVName(machineKey string) string {
	var raw string
	if src, val, ok := strings.Cut(machineKey, ":"); ok && src != "" && val != "" {
		raw = src + "_" + sanitizeDAVFolder(val)
	} else {
		raw = sanitizeDAVFolder(machineKey)
	}
	if raw == "" {
		raw = "machine"
	}
	return raw
}

func sanitizeDAVFolder(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case unicode.IsControl(r), unicode.IsSpace(r),
			r == '<', r == '>', r == ':', r == '"', r == '/', r == '\\', r == '|', r == '?', r == '*':
			b.WriteByte('_')
		default:
			b.WriteRune(r)
		}
	}
	out := strings.TrimRight(b.String(), ". ")
	if out == "" || out == "." || out == ".." {
		return "_"
	}
	return out
}

// WalkSnapshotFiles streams file entries from the snapshot of machine (and
// optionally under folderPath) in path order.
func (s *Service) WalkSnapshotFiles(ctx context.Context, op uuid.UUID, machine, folderPath string, includeDeleted bool, fn func(models.FsEntry) error) error {
	prefix := ""
	if p := strings.TrimSpace(folderPath); p != "" {
		sep := sepOf(p)
		e := entryAt(p, sep)
		prefix = e.PathKey
		if !strings.HasSuffix(prefix, sep) {
			prefix += sep
		}
	}
	return s.entries.WalkFiles(ctx, op, machine, prefix, includeDeleted, fn)
}

// CollectedForMachine returns all complete kept downloads of a machine (or
// under folderPath when non-empty), ordered by RelPath.
func (s *Service) CollectedForMachine(ctx context.Context, op uuid.UUID, machine, folderPath string) ([]CollectedFile, error) {
	var (
		entries []models.FsEntry
		err     error
	)
	if _, smbHost := BaseMachine(machine); smbHost == "" && strings.TrimSpace(folderPath) == "" {
		entries, err = s.entries.DownloadedForMachineTree(ctx, op, machine)
	} else {
		entries, err = s.entries.Downloaded(ctx, op, machine)
	}
	if err != nil || len(entries) == 0 {
		return nil, err
	}
	files, err := s.loadDownloadedFiles(ctx, entries)
	if err != nil {
		return nil, err
	}
	out := collectEntries(op, entries, files, folderPath)
	slices.SortFunc(out, func(a, b CollectedFile) int {
		return cmp.Compare(a.RelPath, b.RelPath)
	})
	return out, nil
}

// CollectedTreeForMachine builds the virtual WebDAV directory tree for one
// machine of an operation. An empty machine still returns a valid root node.
func (s *Service) CollectedTreeForMachine(ctx context.Context, op uuid.UUID, machine string) (*CollectedNode, error) {
	collected, err := s.CollectedForMachine(ctx, op, machine, "")
	if err != nil {
		return nil, err
	}
	media, err := s.collectedMediaForMachine(ctx, op, machine)
	if err != nil {
		return nil, err
	}
	collected = append(collected, media...)
	root := &CollectedNode{IsDir: true}
	for i := range collected {
		f := collected[i]
		segs := strings.Split(f.ExportPath, "/")
		insertCollectedFile(root, segs, f, f.Sep == `\`, 0)
	}
	finalizeCollectedTree(root)
	return root, nil
}

// CollectedTreeForOperation builds the virtual WebDAV directory tree for an
// entire operation, with one top-level folder per machine holding kept
// downloads.
func (s *Service) CollectedTreeForOperation(ctx context.Context, op uuid.UUID) (*CollectedNode, error) {
	entries, err := s.entries.DownloadedInOperation(ctx, op)
	if err != nil {
		return nil, err
	}
	files, err := s.loadDownloadedFiles(ctx, entries)
	if err != nil {
		return nil, err
	}
	collected := collectEntries(op, entries, files, "")
	media, err := s.collectedMediaForOperation(ctx, op)
	if err != nil {
		return nil, err
	}
	collected = append(collected, media...)
	root := &CollectedNode{IsDir: true}
	machineDirs := assignMachineDAVNames(collected)
	for i := range collected {
		f := collected[i]
		baseMachine, _ := BaseMachine(f.Machine)
		dir := machineDirs[baseMachine]
		relSegs := strings.Split(f.ExportPath, "/")
		segs := append([]string{dir}, relSegs...)
		insertCollectedFile(root, segs, f, f.Sep == `\`, 1)
	}
	finalizeCollectedTree(root)
	return root, nil
}

func assignMachineDAVNames(files []CollectedFile) map[string]string {
	var machines []string
	seen := make(map[string]bool)
	for _, f := range files {
		base, _ := BaseMachine(f.Machine)
		if !seen[base] {
			seen[base] = true
			machines = append(machines, base)
		}
	}
	slices.Sort(machines)
	taken := make(map[string]string, len(machines))
	out := make(map[string]string, len(machines))
	for _, m := range machines {
		slug := MachineDAVName(m)
		if prev, exists := taken[strings.ToLower(slug)]; exists && prev != m {
			sum := sha256.Sum256([]byte(m))
			slug = slug + "-" + hex.EncodeToString(sum[:4])
		}
		taken[strings.ToLower(slug)] = m
		out[m] = slug
	}
	return out
}

func (s *Service) loadDownloadedFiles(ctx context.Context, entries []models.FsEntry) (map[uuid.UUID]models.MinionFile, error) {
	if s.files == nil {
		return nil, nil
	}
	seen := make(map[uuid.UUID]bool)
	var ids []uuid.UUID
	for _, e := range entries {
		for _, tr := range e.Downloaded {
			if tr.FileID != nil && !seen[*tr.FileID] {
				seen[*tr.FileID] = true
				ids = append(ids, *tr.FileID)
			}
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	if batch, ok := s.files.(fileBatchLookup); ok {
		return batch.FilesByIDs(ctx, ids)
	}
	out := make(map[uuid.UUID]models.MinionFile, len(ids))
	if single, ok := s.files.(fileByIDLookup); ok {
		for _, id := range ids {
			f, err := single.FileByID(ctx, id)
			if err != nil {
				return nil, err
			}
			if f != nil {
				out[id] = *f
			}
		}
		return out, nil
	}
	for _, e := range entries {
		for _, tr := range e.Downloaded {
			if tr.FileID == nil {
				continue
			}
			f, err := s.files.File(ctx, tr.TaskID)
			if err != nil {
				return nil, err
			}
			if f != nil {
				out[f.FileID] = *f
			}
		}
	}
	return out, nil
}

func collectEntries(op uuid.UUID, entries []models.FsEntry, files map[uuid.UUID]models.MinionFile, folderPath string) []CollectedFile {
	var out []CollectedFile
	for _, e := range entries {
		exportPath, ok := ExportPath(e.Path, e.Sep)
		if !ok {
			continue
		}
		relPath, ok := SubtreeRelPath(e, folderPath)
		if !ok {
			continue
		}
		tr, f, ok := newestCompleteDownload(op, e, files)
		if !ok {
			continue
		}
		mod := tr.At.UTC()
		if e.Modified != nil && *e.Modified > 0 {
			mod = time.Unix(*e.Modified, 0).UTC()
		} else if f.DoneAt != nil && !f.DoneAt.IsZero() {
			mod = f.DoneAt.UTC()
		} else if mod.IsZero() {
			mod = f.CreateAt.UTC()
		}
		ct := f.ContentType
		if ct == "" {
			ct = "application/octet-stream"
		}
		out = append(out, CollectedFile{
			Machine:     e.Machine,
			HostPath:    e.Path,
			Sep:         e.Sep,
			ExportPath:  exportPath,
			RelPath:     relPath,
			FileID:      f.FileID,
			Size:        f.Total,
			SHA256:      f.SHA256,
			ContentType: ct,
			ModTime:     mod,
		})
	}
	return out
}

func newestCompleteDownload(op uuid.UUID, e models.FsEntry, files map[uuid.UUID]models.MinionFile) (models.FsTransfer, models.MinionFile, bool) {
	var bestTr models.FsTransfer
	var bestFile models.MinionFile
	found := false
	for _, tr := range e.Downloaded {
		if tr.FileID == nil {
			continue
		}
		f, ok := files[*tr.FileID]
		if !ok || f.State != models.MinionFileComplete || f.OperationID != op {
			continue
		}
		if !found || !tr.At.Before(bestTr.At) {
			bestTr, bestFile, found = tr, f, true
		}
	}
	return bestTr, bestFile, found
}

// insertCollectedFile places f at segs under root. foldFrom is the segment
// depth from which case-insensitive Windows segment folding applies (0 for a
// machine root, 1 under an operation's machine folder).
func insertCollectedFile(root *CollectedNode, segs []string, f CollectedFile, fold bool, foldFrom int) {
	cur := root
	for i, seg := range segs {
		last := i == len(segs)-1
		curFold := fold && i >= foldFrom
		cur.foldChild = cur.foldChild || curFold
		if cur.byName == nil {
			cur.byName = make(map[string]*CollectedNode)
			cur.byLower = make(map[string]*CollectedNode)
		}
		var next *CollectedNode
		if curFold {
			next = cur.byLower[strings.ToLower(seg)]
		} else {
			next = cur.byName[seg]
		}
		if last {
			fc := f
			if next != nil && next.IsDir {
				// A folder already holds children under this path: keep the folder.
				continue
			}
			childPath := seg
			if cur.Path != "" {
				childPath = cur.Path + "/" + seg
			}
			node := &CollectedNode{
				Name:    seg,
				Path:    childPath,
				IsDir:   false,
				ModTime: f.ModTime,
				File:    &fc,
			}
			if next != nil {
				*next = *node
			} else {
				cur.Children = append(cur.Children, node)
				cur.byName[seg] = node
				cur.byLower[strings.ToLower(seg)] = node
			}
			return
		}
		if next != nil && !next.IsDir {
			// Replace a stale file collision with a directory when descendants exist.
			next.IsDir = true
			next.File = nil
		}
		if next == nil {
			childPath := seg
			if cur.Path != "" {
				childPath = cur.Path + "/" + seg
			}
			next = &CollectedNode{
				Name:  seg,
				Path:  childPath,
				IsDir: true,
			}
			cur.Children = append(cur.Children, next)
			cur.byName[seg] = next
			cur.byLower[strings.ToLower(seg)] = next
		}
		cur = next
	}
}

func finalizeCollectedTree(n *CollectedNode) time.Time {
	if !n.IsDir {
		return n.ModTime
	}
	var latest time.Time
	for _, ch := range n.Children {
		t := finalizeCollectedTree(ch)
		if t.After(latest) {
			latest = t
		}
	}
	n.ModTime = latest
	slices.SortFunc(n.Children, func(a, b *CollectedNode) int {
		if a.IsDir != b.IsDir {
			if a.IsDir {
				return -1
			}
			return 1
		}
		if c := cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); c != 0 {
			return c
		}
		return cmp.Compare(a.Name, b.Name)
	})
	return latest
}

// Lookup finds a node by its slash-separated path relative to the tree root
// ("" or "/" returns the root).
func (n *CollectedNode) Lookup(rel string) *CollectedNode {
	trimmed := strings.Trim(rel, "/")
	if trimmed == "" {
		return n
	}
	cur := n
	for _, seg := range strings.Split(trimmed, "/") {
		if seg == "" || seg == "." || seg == ".." || !cur.IsDir {
			return nil
		}
		var next *CollectedNode
		if cur.byName != nil {
			next = cur.byName[seg]
		}
		if next == nil && cur.foldChild && cur.byLower != nil {
			next = cur.byLower[strings.ToLower(seg)]
		}
		if next == nil {
			return nil
		}
		cur = next
	}
	return cur
}
