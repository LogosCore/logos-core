package factorycommands

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/builds"
	"github.com/logoscore/logos-core/core/pkg/credentialrefs"
	"github.com/logoscore/logos-core/core/pkg/factorytokens"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// errTaskFileGone is a task file a task's args name that core no longer
// keeps: the task can never run.
var errTaskFileGone = errors.New("a task file its args name is gone")

const commandTokenTTL = 5 * time.Minute

// request is a task's factory.command payload: when s.tokens is configured,
// sends the slim unified header (with api_token/api_scopes for declared
// api_scopes); otherwise sends the legacy inline session and build records.
func (s *Service) request(ctx context.Context, t *models.MinionTask, sess *models.MinionSession, b *models.Build, declared []string) (protocol.FactoryCommandRequest, error) {
	expires := s.now().Add(s.cfg.LinkTTL)
	actor := s.actor(ctx, t)
	sidecars := b.Sidecars
	if len(sidecars) == 0 {
		sidecars = sess.BuildSidecars
	}
	req := protocol.FactoryCommandRequest{
		TaskID:    t.TaskID.String(),
		Command:   t.Command,
		Actor:     actor,
		Sidecars:  builds.SignSidecars(s.links, b.BuildID, sidecars, expires),
		UploadURL: s.links.Sign(UploadPath(t.TaskID), expires),
	}
	if len(t.Factory.Args) > 0 {
		req.Args = map[string]any(t.Factory.Args)
	}
	if s.tokens != nil {
		actorName := ""
		if actor != nil {
			actorName = actor.Name
		}
		tok, scopes := factorytokens.MintForTask(ctx, s.tokens, t, sess, b.ModuleName, declared, actorName, commandTokenTTL)
		req.OperationID = t.OperationID.String()
		req.SessionID = t.SessionID.String()
		req.BuildID = b.BuildID.String()
		req.Target = b.Target
		req.Platform = b.Platform
		req.OS = sess.Hello.OS
		req.Arch = sess.Hello.Arch
		req.APIToken = tok
		req.APIScopes = scopes
	} else {
		req.Session = sessionRecord(sess)
		build, err := s.buildRecord(ctx, t, b, expires)
		if err != nil {
			return req, err
		}
		req.Build = build
	}
	for _, id := range t.Factory.Files {
		f, err := s.files.FileByID(ctx, id)
		if err != nil {
			return req, fmt.Errorf("task file %s: %w", id, err)
		}
		if f == nil || f.Kind != models.MinionFileKindTask || f.State != models.MinionFileComplete {
			return req, fmt.Errorf("%w (%s)", errTaskFileGone, id)
		}
		if req.Files == nil {
			req.Files = map[string]protocol.BuildFile{}
		}
		req.Files[id.String()] = taskFile(f, s.links.Sign(FilePath(t.TaskID, id), expires))
	}
	if len(t.CredentialIDs) > 0 {
		if s.creds == nil {
			return req, &credentialrefs.Unusable{Why: "core resolves no credentials here"}
		}
		var err error
		if req.Credentials, _, err = s.creds.Resolve(ctx, t.OperationID, t.CredentialIDs); err != nil {
			return req, err
		}
	}
	return req, nil
}

// Session returns the task's session record for GET /api/factory/tasks/:task/session.
func (s *Service) Session(ctx context.Context, taskID uuid.UUID) (protocol.SessionRecord, error) {
	t, err := s.tasks.FindByTaskID(ctx, taskID)
	if repository.IsNotFound(err) {
		return protocol.SessionRecord{}, ErrNotFound
	}
	if err != nil {
		return protocol.SessionRecord{}, err
	}
	if t.Finished() {
		return protocol.SessionRecord{}, ErrTaskEnded
	}
	sess, err := s.sessions.FindBySessionID(ctx, t.SessionID)
	if repository.IsNotFound(err) {
		return protocol.SessionRecord{}, ErrNotFound
	}
	if err != nil {
		return protocol.SessionRecord{}, err
	}
	return sessionRecord(sess), nil
}

// Build returns the task's session's build record (or deleted-build snapshot)
// for GET /api/factory/tasks/:task/build.
func (s *Service) Build(ctx context.Context, taskID uuid.UUID) (protocol.BuildRecord, error) {
	t, err := s.tasks.FindByTaskID(ctx, taskID)
	if repository.IsNotFound(err) {
		return protocol.BuildRecord{}, ErrNotFound
	}
	if err != nil {
		return protocol.BuildRecord{}, err
	}
	if t.Finished() {
		return protocol.BuildRecord{}, ErrTaskEnded
	}
	sess, err := s.sessions.FindBySessionID(ctx, t.SessionID)
	if repository.IsNotFound(err) {
		return protocol.BuildRecord{}, ErrNotFound
	}
	if err != nil {
		return protocol.BuildRecord{}, err
	}
	b, err := s.builds.FindByBuildID(ctx, sess.BuildID)
	if err == nil {
		return s.buildRecord(ctx, t, b, s.now().Add(s.cfg.LinkTTL))
	}
	if !repository.IsNotFound(err) {
		return protocol.BuildRecord{}, err
	}
	if snap := sess.AsBuild(); snap != nil {
		return protocol.BuildRecord{
			BuildID:       snap.BuildID.String(),
			Target:        snap.Target,
			Platform:      snap.Platform,
			SchemaVersion: snap.SchemaVersion,
			Sidecars:      builds.SignSidecars(s.links, snap.BuildID, snap.Sidecars, s.now().Add(s.cfg.LinkTTL)),
			BuildDeleted:  true,
			Commands:      append([]string(nil), snap.Commands...),
			Compression:   snap.Compression,
			Envelope:      snap.Envelope,
		}, nil
	}
	return protocol.BuildRecord{}, ErrNotFound
}

// SessionByID returns a session record for GET /api/factory/sessions/:session
// (factory.hello with session:read on claim / rehello).
func (s *Service) SessionByID(ctx context.Context, sessionID uuid.UUID) (protocol.SessionRecord, error) {
	sess, err := s.sessions.FindBySessionID(ctx, sessionID)
	if repository.IsNotFound(err) {
		return protocol.SessionRecord{}, ErrNotFound
	}
	if err != nil {
		return protocol.SessionRecord{}, err
	}
	return sessionRecord(sess), nil
}

// BuildBySession returns a session's build record (or deleted-build snapshot)
// for GET /api/factory/sessions/:session/build (factory.hello with build:read).
// Works on "open" (before the session is inserted) using buildID from the
// verified lgf_ token.
func (s *Service) BuildBySession(ctx context.Context, sessionID, buildID uuid.UUID) (protocol.BuildRecord, error) {
	b, err := s.builds.FindByBuildID(ctx, buildID)
	if err == nil {
		return s.buildRecordWithPaths(ctx, b, s.now().Add(s.cfg.LinkTTL),
			func() string { return SessionArtifactPath(sessionID) },
			func(file uuid.UUID) string { return SessionBuildFilePath(sessionID, file) },
		)
	}
	if !repository.IsNotFound(err) {
		return protocol.BuildRecord{}, err
	}
	sess, err := s.sessions.FindBySessionID(ctx, sessionID)
	if repository.IsNotFound(err) {
		return protocol.BuildRecord{}, ErrNotFound
	}
	if err != nil {
		return protocol.BuildRecord{}, err
	}
	if snap := sess.AsBuild(); snap != nil {
		return protocol.BuildRecord{
			BuildID:       snap.BuildID.String(),
			Target:        snap.Target,
			Platform:      snap.Platform,
			SchemaVersion: snap.SchemaVersion,
			Sidecars:      builds.SignSidecars(s.links, snap.BuildID, snap.Sidecars, s.now().Add(s.cfg.LinkTTL)),
			BuildDeleted:  true,
			Commands:      append([]string(nil), snap.Commands...),
			Compression:   snap.Compression,
			Envelope:      snap.Envelope,
		}, nil
	}
	return protocol.BuildRecord{}, ErrNotFound
}

// actor is who queued the task, by name.
func (s *Service) actor(ctx context.Context, t *models.MinionTask) *protocol.Actor {
	if t.IssuedBy == uuid.Nil {
		return nil
	}
	name := ""
	if s.users != nil {
		if users, err := s.users.FindByIDs(ctx, []uuid.UUID{t.IssuedBy}); err == nil && len(users) > 0 {
			name = users[0].Username
		}
	}
	return factorytokens.Actor(t, name)
}

// taskFile is a kept file as a call names it, with its link.
func taskFile(f *models.MinionFile, url string) protocol.BuildFile {
	mediaType, _, _ := strings.Cut(f.ContentType, ";")
	return protocol.BuildFile{ID: f.FileID.String(), Name: f.Name, Size: f.Total, SHA256: hex.EncodeToString(f.SHA256),
		MediaType: strings.TrimSpace(mediaType), URL: url}
}

// sessionRecord is a session as a call carries it (protocol.SessionRecord):
// what core keeps of it, but its bookkeeping, its copies of its build's
// fields, and the keys of the processes a claim replaced.
func sessionRecord(s *models.MinionSession) protocol.SessionRecord {
	h := s.Hello
	r := protocol.SessionRecord{SessionID: s.SessionID.String(), Number: s.Number, OperationID: s.OperationID.String(),
		BuildID: s.BuildID.String(), Target: s.Target, Platform: s.Platform, Description: s.Description,
		BuildDescription: s.BuildDescription, CreatedAt: s.CreatedAt, LastSeenAt: s.LastSeenAt, Staged: s.Staged,
		Hello: protocol.SessionHello{PID: h.PID, OS: h.OS, Arch: h.Arch, Host: h.Host, User: h.User, Domain: h.Domain, Proc: h.Proc,
			Integrity: h.Integrity, Addrs: h.Addrs, Version: h.Version, MachineID: h.MachineID, X: h.X, RoundtripTime: h.RoundtripTime},
		Address: s.Address, PeerAddress: s.PeerAddress, ViaSince: s.ViaSince, LateAt: s.LateAt, LostAt: s.LostAt,
		Connected: s.Connected, Conn: s.Conn, ConnKind: s.ConnKind, ConnCount: s.ConnCount,
		ConnectionsAt: s.ConnectionsAt, MaxTasks: s.MaxTasks, MaxTasksSet: s.MaxTasksSet, FeedbackErrors: s.FeedbackErrors,
		FeedbackAt: s.FeedbackAt, FeedbackReadAt: s.FeedbackReadAt, Persisted: s.Persisted, RestartCount: s.RestartCount,
		Archived: s.Archived}
	if s.FolderID != nil {
		r.FolderID = s.FolderID.String()
	}
	if a := s.Acting; a != nil {
		r.Acting = &protocol.SessionIdentity{User: a.User, Domain: a.Domain, Integrity: a.Integrity, How: a.How, Since: a.Since}
		if a.CredentialID != nil {
			r.Acting.CredentialID = a.CredentialID.String()
		}
		if a.TaskID != nil {
			r.Acting.TaskID = a.TaskID.String()
		}
	}
	for _, p := range s.Peers {
		r.Peers = append(r.Peers, protocol.SessionPeer{Address: p.Address, FirstSeen: p.FirstSeen, LastSeen: p.LastSeen, Count: p.Count})
	}
	for _, v := range s.Via {
		r.Via = append(r.Via, protocol.SessionVia{SessionID: v.SessionID.String(), Number: v.Number, TaskID: v.TaskID.String()})
	}
	if s.Sleep != nil {
		r.Sleep = &protocol.SessionSleep{Interval: s.Sleep.Interval, Jitter: s.Sleep.Jitter}
	}
	for _, c := range s.ConnChanges {
		r.ConnChanges = append(r.ConnChanges, protocol.SessionConnChange{At: c.At, From: c.From, To: c.To, Reason: c.Reason})
	}
	for _, c := range s.Connections {
		r.Connections = append(r.Connections, protocol.SessionConnection{Channel: c.Channel, Kind: c.Kind,
			Version: c.Version, Params: c.Params, Values: c.Values, FailoverAuto: c.FailoverAuto, FailAfter: c.FailAfter,
			MaxMessage: c.MaxMessage})
	}
	for _, re := range s.Restarts {
		r.Restarts = append(r.Restarts, protocol.SessionRestart{At: re.At, PID: re.PID, Host: re.Host, BuildID: re.BuildID.String()})
	}
	if s.Crypto.Suite != "" {
		c := s.Crypto
		r.Crypto = &c
	}
	return r
}

// buildRecord is a session's build as a call carries it
// (protocol.BuildRecord): core's record of it, the factory.build request its
// factory got byte for byte, and new links to its files and its artifact,
// signed until expires, for task.
func (s *Service) buildRecord(ctx context.Context, t *models.MinionTask, b *models.Build, expires time.Time) (protocol.BuildRecord, error) {
	return s.buildRecordWithPaths(ctx, b, expires,
		func() string { return ArtifactPath(t.TaskID) },
		func(file uuid.UUID) string { return BuildFilePath(t.TaskID, file) },
	)
}

func (s *Service) buildRecordWithPaths(ctx context.Context, b *models.Build, expires time.Time,
	artifactPath func() string, buildFilePath func(uuid.UUID) string) (protocol.BuildRecord, error) {
	r := protocol.BuildRecord{BuildID: b.BuildID.String(), Description: b.Description, Target: b.Target, Platform: b.Platform,
		SchemaVersion: b.SchemaVersion, CreatedBy: b.CreatedBy.Protocol(), CreatedAt: b.CreatedAt, StartedAt: b.StartedAt,
		FinishedAt: b.FinishedAt, Instance: b.Instance, FactoryVersion: b.FactoryVersion, Request: json.RawMessage(b.Request),
		ConnectionDescriptions: b.ConnectionDescriptions, CredentialRevs: b.CredentialRevs, Codec: b.Codec, Warnings: b.Warnings}
	if b.CreatedBy.ID == "" {
		r.CreatedBy = nil
	}
	for _, e := range b.ErrorCodes {
		r.ErrorCodes = append(r.ErrorCodes, protocol.BuildRecordErrorCode{
			ErrorCode: protocol.ErrorCode{Code: e.Code, Label: e.Label, Description: e.Description, Fixed: e.Fixed}, ExitCode: e.ExitCode})
	}
	if a := b.Artifact; a != nil {
		plat := a.Platform
		if plat == "" {
			plat = b.Platform
		}
		r.Artifact = &protocol.BuildRecordArtifact{BuildArtifact: protocol.BuildArtifact{
			Filename: a.Filename, Size: a.Size, SHA256: a.SHA256, MediaType: a.MediaType,
			Format: a.Format, Platform: plat, Traits: a.Traits, Metadata: map[string]any(a.Metadata),
		}, Deleted: a.Deleted}
		if !a.Deleted {
			r.Artifact.URL = s.links.Sign(artifactPath(), expires)
		}
	}
	r.Sidecars = builds.SignSidecars(s.links, b.BuildID, b.Sidecars, expires)
	for _, id := range b.FileIDs {
		f, err := s.buildFiles.File(ctx, id.String())
		if err != nil {
			return r, fmt.Errorf("build file %s: %w", id, err)
		}
		if r.Files == nil {
			r.Files = map[string]protocol.BuildFile{}
		}
		pf := f.Protocol()
		pf.URL = s.links.Sign(buildFilePath(id), expires)
		r.Files[pf.ID] = pf
	}
	return r, nil
}
