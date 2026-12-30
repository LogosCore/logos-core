// Package filebrowser keeps what core's minions have seen of each machine's
// file system (docs: contracts/file-browser.md): a snapshot per machine of
// an operation, made from its sessions' tasks: their listings as their
// pieces come (any command's), and their results as they end (a delete, a
// download, an upload, the machine's volumes); read by the file browser.
// Nothing is asked of a minion for it.
package filebrowser

import (
	"context"
	"errors"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// ErrInvalidSMBPath is returned when a share credential path is not a UNC
// server ("\\host") or share ("\\host\share").
var ErrInvalidSMBPath = errors.New("path must be an SMB server (\\\\host) or share (\\\\host\\share)")

// ErrInvalidPath is returned when a snapshot path is empty or not absolute.
var ErrInvalidPath = errors.New("path must be an absolute host path")

type downloadedFileRemover interface {
	RemoveDownloadedFile(ctx context.Context, fileID, by uuid.UUID, reason string, at time.Time) (bool, error)
}

// Tasks reads what a task gave.
type Tasks interface {
	Parts(ctx context.Context, taskID uuid.UUID) ([]models.MinionTaskPart, error)
	FindByTaskID(ctx context.Context, taskID uuid.UUID) (*models.MinionTask, error)
}

// Sessions reads a task's session, and a machine's.
type Sessions interface {
	FindBySessionID(ctx context.Context, sessionID uuid.UUID) (*models.MinionSession, error)
	ByMachine(ctx context.Context, operationID uuid.UUID, machineID string) ([]models.MinionSession, error)
}

// Files finds the file core keeps of a download task.
type Files interface {
	File(ctx context.Context, taskID uuid.UUID) (*models.MinionFile, error)
}

type Service struct {
	entries    repository.IFsEntryRepository
	listings   repository.IFsListingRepository
	tasks      Tasks
	sessions   Sessions
	files      Files
	recordings Recordings
	mediaFiles MediaFiles
	bus        eventbus.IEventBus
	logger     *zap.Logger
}

func NewService(entries repository.IFsEntryRepository, listings repository.IFsListingRepository, tasks Tasks, sessions Sessions, files Files,
	bus eventbus.IEventBus, logger *zap.Logger) *Service {
	return &Service{entries: entries, listings: listings, tasks: tasks, sessions: sessions, files: files, bus: bus, logger: logger.Named("filebrowser")}
}

func effectiveUser(t *models.MinionTask, session *models.MinionSession) string {
	if t != nil && t.As != nil && t.As.User != "" {
		return t.As.User
	}
	if session != nil {
		if session.Acting != nil && session.Acting.User != "" {
			return session.Acting.User
		}
		return session.Hello.User
	}
	return ""
}

// Listings takes a result part's listing pieces into the snapshot as they
// come: each at its listing's time (when core took its first piece), and
// once a listing's last piece and every one before it are in, what a whole
// listing no longer has gone. A piece before its listing's first waits for
// it (a part resent late). Errors are logged: the part is kept already.
func (s *Service) Listings(ctx context.Context, t *models.MinionTask, session *models.MinionSession, pieces []protocol.ListingPiece, now time.Time) {
	if len(pieces) == 0 {
		return
	}
	ref := models.FsTaskRef{TaskID: t.TaskID, SessionID: session.SessionID, Number: session.Number, User: effectiveUser(t, session)}
	type target struct{ machine, folder string }
	changed := map[target]bool{}
	for _, p := range pieces {
		machine, folder, err := s.piece(ctx, t, *session, ref, p, now)
		if err != nil {
			s.logger.Warn("file browser: a listing piece", zap.String("task_id", t.TaskID.String()), zap.Uint64("listing", p.ID),
				zap.Uint64("part", p.Part), zap.Error(err))
			continue
		}
		if folder != "" {
			if p.Err == "" {
				s.recordTaskShareCredential(ctx, t, *session, folder, now)
			}
			changed[target{machine: machine, folder: folder}] = true
		}
	}
	if s.bus == nil {
		return
	}
	for ch := range changed {
		s.bus.Publish(eventbus.NewFileBrowserChangedEvent(eventbus.FileBrowserEventPayload{
			OperationID: t.OperationID.String(), Machine: ch.machine, Folder: ch.folder}))
	}
}

// piece applies one piece: the snapshot machine and folder it changed, "" for none yet.
func (s *Service) piece(ctx context.Context, t *models.MinionTask, session models.MinionSession, ref models.FsTaskRef, p protocol.ListingPiece, now time.Time) (string, string, error) {
	op := t.OperationID
	l, err := s.listings.Piece(ctx, t.TaskID, p, now)
	if err != nil {
		return "", "", err
	}
	if l.Path == "" {
		// Its folder is named by its first piece, not here yet.
		return "", "", s.listings.Stash(ctx, t.TaskID, p)
	}
	machine := SnapshotKey(session, l.Path)
	folder := entryAt(l.Path, l.Sep)
	parts := []uint64{p.Part}
	if p.Part == 0 {
		if err := s.entries.Ensure(ctx, op, machine, ancestors(folder)); err != nil {
			return "", "", err
		}
		if l.Err != "" {
			if err := s.entries.ListingFailed(ctx, op, machine, folder, l.Err, l.At, ref); err != nil {
				return "", "", err
			}
		}
	}
	entries := p.Entries
	if p.Part == 0 {
		pending, err := s.listings.TakePending(ctx, t.TaskID, p.ID)
		if err != nil {
			return "", "", err
		}
		for _, q := range pending {
			entries = append(entries, q.Entries...)
			parts = append(parts, q.Part)
		}
	}
	if l.Err == "" {
		children := make([]models.FsEntry, 0, len(entries))
		for _, d := range entries {
			children = append(children, describedChild(folder, d))
		}
		if _, err := s.entries.ListingPiece(ctx, op, machine, folder, children, l.At, ref); err != nil {
			return "", "", err
		}
	}
	l, err = s.listings.Applied(ctx, t.TaskID, p.ID, parts)
	if err != nil {
		return "", "", err
	}
	// Whole once every piece is in, and only then: earlier ones applied
	// later would be taken for gone.
	if l.Complete() && !l.Partial && l.Err == "" {
		claimed, err := s.listings.ClaimWhole(ctx, t.TaskID, p.ID)
		if err != nil {
			return "", "", err
		}
		if claimed {
			if err := s.entries.ListingWhole(ctx, op, machine, folder, l.At, ref); err != nil {
				return "", "", err
			}
		}
	}
	return machine, folder.Path, nil
}

// describedChild is a listing's entry in folder, as the snapshot keeps it.
func describedChild(folder models.FsEntry, d protocol.DirEntry) models.FsEntry {
	e := child(folder, d.Name)
	e.Type, e.Mode, e.Owner, e.Group, e.Target, e.Hidden = d.Type, d.Mode, d.Owner, d.Group, d.Target, d.Hidden
	if d.Size != nil {
		n := int64(*d.Size)
		e.Size = &n
	}
	e.Modified = d.Modified
	return e
}

// removed is the line BOB's rm (a delete_path) says what went with.
var removed = regexp.MustCompile(`(?m)^removed (.+) \((?:file|folder|link|other)\)$`)

// TaskEnded takes what a task that ended done says of its machine's files.
// It runs after the minion's exchange, so it neither slows nor fails it.
func (s *Service) TaskEnded(ctx context.Context, t *models.MinionTask) {
	if t.DoneAt == nil {
		return
	}
	postprocessedLs := t.NeedsPostprocess() && t.Result == protocol.ResultDirListing
	if t.State != models.MinionTaskDone && !(postprocessedLs && t.State == models.MinionTaskFailed) {
		return
	}
	// A plain listing is taken as its pieces come (Listings); a postprocessed
	// listing held its parts back until postprocess finished, so it lands here.
	switch {
	case postprocessedLs, t.Result == protocol.ResultFileDownload, t.Result == protocol.ResultFileStream,
		t.Result == protocol.ResultFileUpload, t.Action == protocol.ActionDeletePath, t.Result == protocol.ResultVolumes:
	default:
		return
	}
	session, err := s.sessions.FindBySessionID(ctx, t.SessionID)
	if err != nil {
		s.logger.Warn("file browser: the task's session", zap.String("task_id", t.TaskID.String()), zap.Error(err))
		return
	}
	machine := models.FsMachineKey(*session)
	ref := models.FsTaskRef{TaskID: t.TaskID, SessionID: session.SessionID, Number: session.Number, User: effectiveUser(t, session)}
	at := *t.DoneAt
	var folders []string
	if t.Result == protocol.ResultVolumes {
		folders, err = s.volumes(ctx, t, machine, ref, at)
	} else {
		var folder string
		machine, folder, err = s.take(ctx, t, *session, ref, at)
		if folder != "" {
			if t.State == models.MinionTaskDone {
				s.recordTaskShareCredential(ctx, t, *session, folder, at)
			}
			folders = []string{folder}
		}
	}
	if err != nil {
		s.logger.Warn("file browser: a task's result", zap.String("task_id", t.TaskID.String()), zap.Error(err))
		return
	}
	if s.bus == nil {
		return
	}
	for _, folder := range folders {
		s.bus.Publish(eventbus.NewFileBrowserChangedEvent(eventbus.FileBrowserEventPayload{
			OperationID: t.OperationID.String(), Machine: machine, Folder: folder}))
	}
}

// FileKept records a completed file of a mass_file_download task in its
// machine's file browser as soon as its transfer finishes, without waiting
// for the task to end.
func (s *Service) FileKept(ctx context.Context, f models.MinionFile) {
	if f.State != models.MinionFileComplete || f.Name == "" || f.TaskID == uuid.Nil {
		return
	}
	t, err := s.tasks.FindByTaskID(ctx, f.TaskID)
	if err != nil {
		s.logger.Warn("file browser: kept file's task", zap.String("task_id", f.TaskID.String()), zap.Error(err))
		return
	}
	if t.Result != protocol.ResultMassFileDownload {
		return
	}
	session, err := s.sessions.FindBySessionID(ctx, t.SessionID)
	if err != nil {
		s.logger.Warn("file browser: kept file's session", zap.String("task_id", t.TaskID.String()), zap.Error(err))
		return
	}
	machine := SnapshotKey(*session, f.Name)
	ref := models.FsTaskRef{TaskID: t.TaskID, SessionID: session.SessionID, Number: session.Number, User: effectiveUser(t, session)}
	at := f.CreateAt
	if f.DoneAt != nil {
		at = *f.DoneAt
	}
	id := f.FileID
	tr := models.FsTransfer{FileID: &id, Size: f.Total, SHA256: f.SHA256, TaskID: t.TaskID, At: at}
	e := entryAt(f.Name, sepOf(f.Name))
	if err := s.entries.Ensure(ctx, t.OperationID, machine, ancestors(e)); err != nil {
		s.logger.Warn("file browser: ensure ancestors for kept file", zap.String("file_id", f.FileID.String()), zap.Error(err))
		return
	}
	if err := s.entries.Transfer(ctx, t.OperationID, machine, e, models.FsDownloaded, tr, ref); err != nil {
		s.logger.Warn("file browser: record kept file", zap.String("file_id", f.FileID.String()), zap.Error(err))
		return
	}
	s.recordTaskShareCredential(ctx, t, *session, f.Name, at)
	if s.bus != nil {
		s.bus.Publish(eventbus.NewFileBrowserChangedEvent(eventbus.FileBrowserEventPayload{
			OperationID: t.OperationID.String(), Machine: machine, Folder: e.Parent}))
	}
}

// volumes applies a volumes task: each volume's path (a drive's root, a
// mount point) a folder that holds it, the machine's other volumes gone.
// The folders it changed: each volume's path, and those whose volume went
// (a drive taken out).
func (s *Service) volumes(ctx context.Context, t *models.MinionTask, machine string, ref models.FsTaskRef, at time.Time) ([]string, error) {
	op := t.OperationID
	parts, err := s.tasks.Parts(ctx, t.TaskID)
	if err != nil {
		return nil, err
	}
	var entries, way []models.FsEntry
	var folders []string
	for _, p := range parts {
		if len(p.DataCBOR) == 0 {
			continue
		}
		v, err := protocol.ReadVolumes(p.Seq, p.DataCBOR)
		if err != nil {
			return nil, err
		}
		for _, vol := range v.Volumes {
			e := entryAt(vol.Path, v.Sep)
			e.Volume = volumeOf(vol, at, ref)
			entries = append(entries, e)
			way = append(way, ancestors(e)...)
			folders = append(folders, e.Path)
		}
	}
	if len(entries) == 0 {
		// None at all is no list of the machine's volumes: a minion that
		// sent nothing says nothing of the ones it had.
		return nil, nil
	}
	if err := s.entries.Ensure(ctx, op, machine, way); err != nil {
		return nil, err
	}
	went, err := s.entries.Volumes(ctx, op, machine, entries, at)
	if err != nil {
		return nil, err
	}
	return append(folders, went...), nil
}

// volumeOf is a volume as the snapshot keeps it.
func volumeOf(v protocol.Volume, at time.Time, ref models.FsTaskRef) *models.FsVolume {
	out := &models.FsVolume{Kind: v.Kind, Device: v.Device, Label: v.Label, FS: v.FS, ReadOnly: v.ReadOnly, NoMedia: v.NoMedia,
		SeenAt: at, SeenBy: ref}
	if v.Size != nil {
		n := int64(min(*v.Size, math.MaxInt64))
		out.Size = &n
	}
	if v.Free != nil {
		n := int64(min(*v.Free, math.MaxInt64))
		out.Free = &n
	}
	return out
}

// take applies a task to the snapshot: the snapshot machine and folder it changed, "" for none.
func (s *Service) take(ctx context.Context, t *models.MinionTask, session models.MinionSession, ref models.FsTaskRef, at time.Time) (string, string, error) {
	op := t.OperationID
	if t.Result == protocol.ResultDirListing {
		return s.takeDirListing(ctx, t, session, ref, at)
	}
	if t.Action == protocol.ActionDeletePath {
		path := ""
		parts, err := s.tasks.Parts(ctx, t.TaskID)
		if err != nil {
			return "", "", err
		}
		for _, p := range parts {
			if m := removed.FindSubmatch(p.Out); m != nil {
				path = string(m[1])
			}
		}
		if arg, _ := t.Args["path"].(string); path == "" && absolute(arg) {
			path = arg
		}
		if path == "" {
			return "", "", nil
		}
		machine := SnapshotKey(session, path)
		e := entryAt(path, sepOf(path))
		if err := s.entries.Ensure(ctx, op, machine, ancestors(e)); err != nil {
			return "", "", err
		}
		return machine, e.Parent, s.entries.Gone(ctx, op, machine, e, models.FsGoneDeleted, at, ref)
	}

	parts, err := s.tasks.Parts(ctx, t.TaskID)
	if err != nil {
		return "", "", err
	}
	for _, p := range parts {
		if len(p.DataCBOR) == 0 {
			continue
		}
		var path string
		var tr models.FsTransfer
		list := models.FsDownloaded
		switch t.Result {
		case protocol.ResultFileDownload:
			d, err := protocol.ReadFileDownload(p.Seq, p.DataCBOR)
			if err != nil {
				return "", "", err
			}
			path, tr = d.Path, models.FsTransfer{Size: int64(d.Size), SHA256: d.SHA256}
			if f, err := s.files.File(ctx, t.TaskID); err == nil && f != nil {
				id := f.FileID
				tr.FileID = &id
			}
		case protocol.ResultFileStream:
			d, err := protocol.ReadFileStream(p.Seq, p.DataCBOR)
			if err != nil {
				return "", "", err
			}
			path, tr = d.Path, models.FsTransfer{Size: int64(d.Size), SHA256: d.SHA256, Stream: true}
			var kept *models.MinionFile
			if f, err := s.files.File(ctx, t.TaskID); err == nil {
				kept = f
			}
			list, tr.FileID = streamList(kept)
		case protocol.ResultFileUpload:
			d, err := protocol.ReadFileUpload(p.Seq, p.DataCBOR)
			if err != nil {
				return "", "", err
			}
			by := t.IssuedBy
			path, tr, list = d.Path, models.FsTransfer{Size: int64(d.Size), SHA256: d.SHA256, By: &by, Stream: t.Upload != nil && t.Upload.Stream}, models.FsUploaded
		}
		if path == "" {
			continue
		}
		machine := SnapshotKey(session, path)
		tr.TaskID, tr.At = t.TaskID, at
		e := entryAt(path, sepOf(path))
		if err := s.entries.Ensure(ctx, op, machine, ancestors(e)); err != nil {
			return "", "", err
		}
		if err := s.entries.Transfer(ctx, op, machine, e, list, tr, ref); err != nil {
			return "", "", err
		}
		return machine, e.Parent, nil
	}
	return "", "", nil
}

func (s *Service) takeDirListing(ctx context.Context, t *models.MinionTask, session models.MinionSession, ref models.FsTaskRef, at time.Time) (string, string, error) {
	op := t.OperationID
	parts, err := s.tasks.Parts(ctx, t.TaskID)
	if err != nil {
		return "", "", err
	}
	var merged *protocol.DirListing
	for _, p := range parts {
		if len(p.DataCBOR) == 0 {
			continue
		}
		d, err := protocol.ReadDirListing(p.Seq, p.DataCBOR)
		if err != nil {
			return "", "", err
		}
		if merged == nil {
			merged = d
		} else {
			merged.Entries = append(merged.Entries, d.Entries...)
		}
	}
	if merged == nil || merged.Path == "" {
		if t.State == models.MinionTaskFailed && isDeniedText(t.Err) {
			if arg, _ := t.Args["path"].(string); absolute(arg) {
				machine := SnapshotKey(session, arg)
				folder := entryAt(arg, sepOf(arg))
				if err := s.entries.Ensure(ctx, op, machine, ancestors(folder)); err != nil {
					return "", "", err
				}
				if err := s.entries.ListingFailed(ctx, op, machine, folder, "permission denied", at, ref); err != nil {
					return "", "", err
				}
				return machine, folder.Path, nil
			}
		}
		return "", "", nil
	}
	machine := SnapshotKey(session, merged.Path)
	folder := entryAt(merged.Path, merged.Sep)
	if err := s.entries.Ensure(ctx, op, machine, ancestors(folder)); err != nil {
		return "", "", err
	}
	children := make([]models.FsEntry, 0, len(merged.Entries))
	for _, d := range merged.Entries {
		children = append(children, describedChild(folder, d))
	}
	if _, err := s.entries.ListingPiece(ctx, op, machine, folder, children, at, ref); err != nil {
		return "", "", err
	}
	if err := s.entries.ListingWhole(ctx, op, machine, folder, at, ref); err != nil {
		return "", "", err
	}
	return machine, folder.Path, nil
}

func isDeniedText(msg string) bool {
	low := strings.ToLower(msg)
	return strings.Contains(low, "access denied") || strings.Contains(low, "access is denied") || strings.Contains(low, "permission denied")
}

// Machine is a session's machine: its key, and the operation's sessions
// that feed it, newest first.
func (s *Service) Machine(ctx context.Context, session *models.MinionSession) (string, []models.MinionSession, error) {
	key := models.FsMachineKey(*session)
	if strings.HasPrefix(key, "session:") {
		return key, []models.MinionSession{*session}, nil
	}
	sessions, err := s.sessions.ByMachine(ctx, session.OperationID, key)
	return key, sessions, err
}

// Folder is an entry of the machine by its path (as the host writes it):
// nil for one the snapshot does not have.
func (s *Service) Folder(ctx context.Context, op uuid.UUID, machine, path string) (*models.FsEntry, error) {
	sep := sepOf(path)
	e, err := s.entries.Get(ctx, op, machine, entryAt(path, sep).PathKey)
	if repository.IsNotFound(err) {
		return nil, nil
	}
	return e, err
}

// Roots are the machine's file systems' roots it knows.
func (s *Service) Roots(ctx context.Context, op uuid.UUID, machine string, showDeleted bool) ([]models.FsEntry, error) {
	out, _, err := s.entries.Children(ctx, op, machine, "", repository.FsQuery{ShowDeleted: showDeleted, First: 500})
	return out, err
}

// NetworkHosts are the machine's SMB hosts ("<machine>/smb:<host>" snapshots,
// stripped to "<host>"), sorted alphabetically.
func (s *Service) NetworkHosts(ctx context.Context, op uuid.UUID, machine string) ([]string, error) {
	return s.entries.NetworkHosts(ctx, op, machine)
}

// ShareCredentials are the machine's SMB host/share credential bindings.
func (s *Service) ShareCredentials(ctx context.Context, op uuid.UUID, machine string) ([]models.FsShareCredential, error) {
	return s.entries.ShareCredentials(ctx, op, machine)
}

// SetShareCredential persists the machine's default SMB credential for
// "\\<host>" or "\\<host>\<share>" (nil clears it to session identity) and
// notifies subscribers of the machine's SMB snapshot.
func (s *Service) SetShareCredential(ctx context.Context, op uuid.UUID, machine, path string, credentialID *uuid.UUID) (models.FsShareCredential, error) {
	host, pathKey, canonical, ok := SMBScope(path)
	if !ok {
		return models.FsShareCredential{}, ErrInvalidSMBPath
	}
	now := time.Now().UTC()
	if err := s.entries.SetShareCredential(ctx, op, machine, pathKey, canonical, credentialID, now); err != nil {
		return models.FsShareCredential{}, err
	}
	if s.bus != nil {
		s.bus.Publish(eventbus.NewFileBrowserChangedEvent(eventbus.FileBrowserEventPayload{
			OperationID: op.String(), Machine: SMBSnapshotKey(machine, host), Folder: canonical,
		}))
	}
	return models.FsShareCredential{
		OperationID:  op,
		Machine:      machine,
		PathKey:      pathKey,
		Path:         canonical,
		CredentialID: credentialID,
		UpdatedAt:    now,
	}, nil
}

func (s *Service) recordTaskShareCredential(ctx context.Context, t *models.MinionTask, session models.MinionSession, path string, at time.Time) {
	if t == nil {
		return
	}
	host, ok := SMBHost(path)
	if !ok {
		return
	}
	var credID uuid.UUID
	switch {
	case t.As != nil && t.As.CredentialID != nil:
		credID = *t.As.CredentialID
	default:
		v, _ := t.Args[protocol.ParamCredential].(string)
		if v == "" {
			return
		}
		parsed, err := uuid.Parse(v)
		if err != nil {
			return
		}
		credID = parsed
	}
	root := `\\` + host
	baseMachine := models.FsMachineKey(session)
	if err := s.entries.SetShareCredentialIfUnset(ctx, t.OperationID, baseMachine, root, root, credID, at); err != nil {
		s.logger.Warn("file browser: record default share credential", zap.String("machine", baseMachine), zap.String("host", host), zap.Error(err))
	}
}

// Children are a folder's entries, a page at a time.
func (s *Service) Children(ctx context.Context, op uuid.UUID, machine, path string, q repository.FsQuery) ([]models.FsEntry, string, error) {
	parent := ""
	if path != "" {
		parent = entryAt(path, sepOf(path)).PathKey
	}
	return s.entries.Children(ctx, op, machine, parent, q)
}

// Search is the machine's entries whose names match query: a part of the
// name, or a glob (* and ?), any case.
func (s *Service) Search(ctx context.Context, op uuid.UUID, machine, query string, showDeleted bool, after string, first int64) ([]models.FsEntry, string, error) {
	return s.entries.Search(ctx, op, machine, pattern(query), showDeleted, after, first)
}

// DeleteTree hard-deletes rawPath and all descendants under it from
// baseMachine's snapshot (or its "<baseMachine>/smb:<host>" snapshot for UNC
// paths), along with any kept downloaded files referenced by those entries.
func (s *Service) DeleteTree(ctx context.Context, op uuid.UUID, baseMachine, rawPath string, by uuid.UUID, reason string, at time.Time) (string, string, int64, int, error) {
	p := strings.TrimSpace(rawPath)
	if p == "" || !absolute(p) {
		return "", "", 0, 0, ErrInvalidPath
	}
	machine := baseMachine
	clearShareCreds := false
	if smbHost, ok := SMBHost(p); ok {
		machine = SMBSnapshotKey(baseMachine, smbHost)
	}
	sep := sepOf(p)
	root := entryAt(p, sep)
	if _, _, canonical, ok := SMBScope(root.Path); ok && strings.EqualFold(root.Path, canonical) {
		clearShareCreds = true
	}
	deletedEntries, fileIDs, err := s.entries.DeleteTree(ctx, op, machine, baseMachine, root, clearShareCreds)
	if err != nil {
		return "", "", 0, 0, err
	}
	deletedFiles := 0
	if remover, ok := s.files.(downloadedFileRemover); ok {
		for _, fid := range fileIDs {
			removed, rerr := remover.RemoveDownloadedFile(ctx, fid, by, reason, at)
			if rerr != nil {
				s.logger.Warn("file browser: remove downloaded file during tree delete",
					zap.String("file_id", fid.String()), zap.Error(rerr))
				continue
			}
			if removed {
				deletedFiles++
			}
		}
	}
	if s.bus != nil {
		changedFolder := root.Parent
		if changedFolder == "" {
			changedFolder = root.Path
		}
		s.bus.Publish(eventbus.NewFileBrowserChangedEvent(eventbus.FileBrowserEventPayload{
			OperationID: op.String(), Machine: machine, Folder: changedFolder,
		}))
	}
	return machine, root.Path, deletedEntries, deletedFiles, nil
}

// RemoveDownloadedFiles unlinks deleted file IDs from fs_entries' downloaded lists.
func (s *Service) RemoveDownloadedFiles(ctx context.Context, op uuid.UUID, fileIDs []uuid.UUID) error {
	return s.entries.RemoveDownloadedFiles(ctx, op, fileIDs)
}

// streamList is where a stream's transfer goes: downloaded, with the file,
// when core kept its copy (all of it came: joining or complete; minionfiles,
// streams.go); streamed otherwise, a file that went to the downloader
// alone.
func streamList(kept *models.MinionFile) (string, *uuid.UUID) {
	if kept != nil && (kept.State == models.MinionFileJoining || kept.State == models.MinionFileComplete) {
		id := kept.FileID
		return models.FsDownloaded, &id
	}
	return models.FsStreamed, nil
}
