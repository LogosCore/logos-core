package resolver

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/filebrowser"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// The file browser's reads (docs: contracts/file-browser.md): asked for by
// a session, for anyone who can see its operation; the snapshot is the
// session's machine's, or smb:<host> for a UNC path (filebrowser.Service).

// TaskFileBrowser reads the snapshots (filebrowser.Service).
type TaskFileBrowser interface {
	Machine(ctx context.Context, session *models.MinionSession) (string, []models.MinionSession, error)
	NetworkHosts(ctx context.Context, op uuid.UUID, machine string) ([]string, error)
	ShareCredentials(ctx context.Context, op uuid.UUID, machine string) ([]models.FsShareCredential, error)
	SetShareCredential(ctx context.Context, op uuid.UUID, machine, path string, credentialID *uuid.UUID) (models.FsShareCredential, error)
	Folder(ctx context.Context, op uuid.UUID, machine, path string) (*models.FsEntry, error)
	Children(ctx context.Context, op uuid.UUID, machine, path string, q repository.FsQuery) ([]models.FsEntry, string, error)
	Search(ctx context.Context, op uuid.UUID, machine, query string, showDeleted bool, after string, first int64) ([]models.FsEntry, string, error)
	DeleteTree(ctx context.Context, op uuid.UUID, baseMachine, rawPath string, by uuid.UUID, reason string, at time.Time) (machine, cleanedPath string, deletedEntries int64, deletedFiles int, err error)
	RemoveDownloadedFiles(ctx context.Context, op uuid.UUID, fileIDs []uuid.UUID) error
}

// machineOf is a session's machine, for a viewer of its operation.
func (r *minionTaskResolver) machineOf(ctx context.Context, sessionID string) (*models.MinionSession, string, []models.MinionSession, error) {
	if r.fileBrowser == nil {
		return nil, "", nil, fmt.Errorf("the file browser is not running")
	}
	s, err := r.session(ctx, sessionID, models.OperationRoleViewer)
	if err != nil {
		return nil, "", nil, err
	}
	key, sessions, err := r.fileBrowser.Machine(ctx, s)
	if err != nil {
		return nil, "", nil, fmt.Errorf("the session's machine: %w", err)
	}
	return s, key, sessions, nil
}

func toFsMachineSession(s *models.MinionSession, now time.Time) *model.FsMachineSession {
	state := "OPEN"
	if s.Closed(now) {
		state = "CLOSED"
	}
	user := s.Hello.User
	if s.Acting != nil && s.Acting.User != "" {
		user = s.Acting.User
	}
	return &model.FsMachineSession{
		ID:         s.SessionID.String(),
		Number:     int(s.Number),
		Host:       strPtr(s.Hello.Host),
		User:       strPtr(user),
		State:      state,
		Connected:  s.Connected,
		Archived:   s.Archived,
		ConnKind:   strPtr(s.ConnKind),
		LateAt:     taskTime(s.LateAt),
		LostAt:     taskTime(s.LostAt),
		LastSeenAt: taskTime(s.LastSeenAt),
	}
}

func (r *minionTaskResolver) FileBrowser(ctx context.Context, sessionID string) (*model.FsMachine, error) {
	own, key, sessions, err := r.machineOf(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	out := &model.FsMachine{
		Key:              key,
		Sessions:         make([]*model.FsMachineSession, 0, len(sessions)),
		NetworkHosts:     []string{},
		ShareCredentials: []*model.FsShareCredential{},
	}
	for i := range sessions {
		out.Sessions = append(out.Sessions, toFsMachineSession(&sessions[i], now))
	}
	if hosts, err := r.fileBrowser.NetworkHosts(ctx, own.OperationID, key); err == nil && hosts != nil {
		out.NetworkHosts = hosts
	}
	if creds, err := r.fileBrowser.ShareCredentials(ctx, own.OperationID, key); err == nil {
		for _, c := range creds {
			out.ShareCredentials = append(out.ShareCredentials, r.toFsShareCredential(ctx, own.OperationID, c))
		}
	}
	return out, nil
}

func (r *minionTaskResolver) toFsShareCredential(ctx context.Context, op uuid.UUID, c models.FsShareCredential) *model.FsShareCredential {
	m := &model.FsShareCredential{Path: c.Path}
	if c.CredentialID != nil {
		idStr := c.CredentialID.String()
		m.CredentialID = &idStr
		if r.creds != nil {
			if name, problem, err := r.creds.Named(ctx, op, *c.CredentialID, nil); err == nil && problem == "" && name != "" {
				m.CredentialName = &name
			}
		}
	}
	return m
}

func (r *minionTaskResolver) SetFileBrowserShareCredential(ctx context.Context, sessionID, path string, credentialID *string) (*model.FsShareCredential, error) {
	if r.fileBrowser == nil {
		return nil, fmt.Errorf("the file browser is not running")
	}
	s, err := r.session(ctx, sessionID, models.OperationRoleOperator)
	if err != nil {
		return nil, err
	}
	var parsedID *uuid.UUID
	if credentialID != nil && strings.TrimSpace(*credentialID) != "" {
		id, err := uuid.Parse(strings.TrimSpace(*credentialID))
		if err != nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "credentialId must be a valid UUID")
		}
		if r.creds != nil {
			_, problem, err := r.creds.Named(ctx, s.OperationID, id, []string{protocol.CredentialTypePlaintext, protocol.CredentialTypeHash, protocol.CredentialTypeTicket})
			if err != nil {
				return nil, fmt.Errorf("check share credential: %w", err)
			}
			if problem != "" {
				return nil, moduleGQLError(ctx, errCodeBadUserInput, problem)
			}
		}
		parsedID = &id
	}
	saved, err := r.fileBrowser.SetShareCredential(ctx, s.OperationID, models.FsMachineKey(*s), path, parsedID)
	if err != nil {
		if errors.Is(err, filebrowser.ErrInvalidSMBPath) {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
		}
		return nil, err
	}
	return r.toFsShareCredential(ctx, s.OperationID, saved), nil
}

func (r *minionTaskResolver) FileBrowserEntries(ctx context.Context, sessionID string, path, after *string, first *int, search, sort *string,
	desc, showDeleted, foldersOnly *bool) (*model.FsEntryPage, error) {
	s, key, _, err := r.machineOf(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	q := repository.FsQuery{Sort: deref(sort), Desc: derefBool(desc), Search: deref(search), ShowDeleted: derefBool(showDeleted),
		FoldersOnly: derefBool(foldersOnly), After: deref(after)}
	if first != nil {
		q.First = int64(*first)
	}
	p := deref(path)
	if smbHost, ok := filebrowser.SMBHost(p); ok {
		key = filebrowser.SMBSnapshotKey(key, smbHost)
	}
	entries, next, err := r.fileBrowser.Children(ctx, s.OperationID, key, p, q)
	if err != nil {
		return nil, err
	}
	out := &model.FsEntryPage{Nodes: fsEntriesModel(entries), PageInfo: forwardPage(next, deref(after))}
	if p != "" {
		folder, err := r.fileBrowser.Folder(ctx, s.OperationID, key, p)
		if err != nil {
			return nil, err
		}
		if folder != nil {
			out.Folder = fsEntryModel(*folder)
		}
	}
	return out, nil
}

func (r *minionTaskResolver) FileBrowserSearch(ctx context.Context, sessionID, query string, host, after *string, first *int, showDeleted *bool) (*model.FsEntryPage, error) {
	s, key, _, err := r.machineOf(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if h := strings.TrimSpace(deref(host)); h != "" {
		if smbHost, ok := filebrowser.SMBHost(`\\` + strings.TrimPrefix(h, `\\`)); ok {
			key = filebrowser.SMBSnapshotKey(key, smbHost)
		}
	}
	if len(query) < 2 {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "search for two characters at least")
	}
	n := int64(0)
	if first != nil {
		n = int64(*first)
	}
	entries, next, err := r.fileBrowser.Search(ctx, s.OperationID, key, query, derefBool(showDeleted), deref(after), n)
	if err != nil {
		return nil, err
	}
	return &model.FsEntryPage{Nodes: fsEntriesModel(entries), PageInfo: forwardPage(next, deref(after))}, nil
}

// MachineOfSession is a subscriber's session's operation and machine.
func (r *minionTaskResolver) MachineOfSession(ctx context.Context, sessionID string) (string, string, error) {
	s, key, _, err := r.machineOf(ctx, sessionID)
	if err != nil {
		return "", "", err
	}
	return s.OperationID.String(), key, nil
}

func derefBool(b *bool) bool { return b != nil && *b }

func fsEntriesModel(es []models.FsEntry) []*model.FsEntry {
	out := make([]*model.FsEntry, 0, len(es))
	for _, e := range es {
		out = append(out, fsEntryModel(e))
	}
	return out
}

func fsEntryModel(e models.FsEntry) *model.FsEntry {
	m := &model.FsEntry{Path: e.Path, Name: e.Name, Parent: strPtr(e.Parent), Sep: e.Sep, Type: e.Type, Mode: strPtr(e.Mode),
		Owner: strPtr(e.Owner), Group: strPtr(e.Group), Target: strPtr(e.Target), Hidden: e.Hidden, Known: e.Known,
		SeenAt: taskTime(e.SeenAt), SeenBy: fsRefModel(e.SeenBy), GoneAt: taskTime(e.GoneAt), GoneBy: fsRefModel(e.GoneBy),
		GoneHow: strPtr(e.GoneHow), ListedAt: taskTime(e.ListedAt), ListedBy: fsRefModel(e.ListedBy),
		ListErr: strPtr(e.ListErr), ListErrAt: taskTime(e.ListErrAt), ListErrBy: fsRefModel(e.ListErrBy),
		Downloaded: fsTransfersModel(e.Downloaded), Uploaded: fsTransfersModel(e.Uploaded), Streamed: fsTransfersModel(e.Streamed)}
	if e.Size != nil {
		n := int(*e.Size)
		m.Size = &n
	}
	if e.Modified != nil {
		n := int(*e.Modified)
		m.Modified = &n
	}
	if v := e.Volume; v != nil {
		ref := v.SeenBy
		m.Volume = &model.FsVolume{Kind: v.Kind, Device: strPtr(v.Device), Label: strPtr(v.Label), Fs: strPtr(v.FS),
			ReadOnly: v.ReadOnly, NoMedia: v.NoMedia, SeenAt: v.SeenAt.UTC().Format(time.RFC3339Nano), SeenBy: fsRefModel(&ref)}
		if v.Size != nil {
			n := int(*v.Size)
			m.Volume.Size = &n
		}
		if v.Free != nil {
			n := int(*v.Free)
			m.Volume.Free = &n
		}
	}
	return m
}

func fsRefModel(r *models.FsTaskRef) *model.FsTaskRef {
	if r == nil {
		return nil
	}
	return &model.FsTaskRef{TaskID: r.TaskID.String(), SessionID: r.SessionID.String(), Number: int(r.Number), User: strPtr(r.User)}
}

func fsTransfersModel(ts []models.FsTransfer) []*model.FsTransfer {
	out := make([]*model.FsTransfer, 0, len(ts))
	for _, t := range ts {
		m := &model.FsTransfer{TaskID: t.TaskID.String(), Size: int(t.Size), Stream: t.Stream, At: t.At.UTC().Format(time.RFC3339Nano)}
		if t.FileID != nil {
			id := t.FileID.String()
			m.FileID = &id
		}
		if len(t.SHA256) > 0 {
			h := hex.EncodeToString(t.SHA256)
			m.Sha256 = &h
		}
		if t.By != nil {
			by := t.By.String()
			m.By = &by
		}
		out = append(out, m)
	}
	return out
}
