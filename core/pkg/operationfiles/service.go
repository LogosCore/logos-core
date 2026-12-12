// Package operationfiles keeps the files operators keep in an operation (the
// Files page; docs: Core Infrastructure, operation files), in groups:
// uploaded from their computers, streamed into the operation files bucket as
// they come, kept as they came until someone deletes them, their group or the
// operation. Their records are models.OperationFile and
// models.OperationFileGroup.
//
// A group is made by an upload, and goes with its last file. MongoDB here
// has no transactions, so a group's counts (its files, their bytes) are
// what keeps that true, each change one write: a file comes into a group by
// being counted in first, which a deleted group refuses, and a group goes
// only while it counts none. A deleted file or group is marked first, gone
// from the lists from then on; the bytes and the records go after, and the
// sweep finishes what a failure left (Start).
//
// A group has distribution strategies (models.DistributionStrategy, in
// strategies.go): the ways the channel instances they name hand out some of
// its files, core picking the file of each fetch; they go with the group,
// and a file leaves them when it is deleted or moved out. Core tells each
// instance about every change to the strategies naming it, and grants its
// fetches, a download taken off for each (docs: contracts/file-distribution).
package operationfiles

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gabriel-vasile/mimetype"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/blob"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/qiniu/qmgo/field"
	"go.uber.org/zap"
)

// ErrTooLarge is an upload over the largest taken (Config.MaxSize).
var ErrTooLarge = errors.New("the file is over the largest an upload takes")

// ErrNotFound is a file that is not there (any more).
var ErrNotFound = errors.New("no such file")

// ErrGroupGone is a group that is not there (any more): deleted, or gone
// with its last file.
var ErrGroupGone = errors.New("the group is gone")

// MaxNameLen is the longest name a file or a group takes, in bytes: what
// file systems allow a file.
const MaxNameLen = 255

// Store is what the service keeps the bytes in (blob.S3Store).
type Store interface {
	PutStream(ctx context.Context, key string, body io.Reader, contentType string) (int64, error)
	Get(ctx context.Context, key string) (io.ReadCloser, blob.ObjectInfo, error)
	Delete(ctx context.Context, key string) error
}

// Config sets the service's limits.
type Config struct {
	// MaxSize is the largest file an upload takes, in bytes
	// (OPERATION_FILE_MAX_SIZE).
	MaxSize int64
	// SweepEvery is how often the sweep finishes the deletes a failure
	// left; 10 minutes when unset. A group's delete starts one at once.
	SweepEvery time.Duration
	// IdleRetention is how long a group whose strategies are all EXPIRED or
	// INACTIVE (and not Keep) stays before Sweep deletes it; 0 disables it.
	IdleRetention time.Duration
}

type Service struct {
	files      repository.IOperationFileRepository
	groups     repository.IOperationFileGroupRepository
	strategies repository.IDistributionStrategyRepository
	store      Store
	bus        eventbus.IEventBus
	cfg        Config
	logger     *zap.Logger
	now        func() time.Time
	// rnd is a number in [0, n): the file a random strategy gives.
	rnd func(n int) int

	// The distribution (WithDistribution): the instances strategies name,
	// what tells them, and the links of granted fetches.
	registry Registry
	notifier Notifier
	links    Signer
	// records keeps every fetch decided (WithRecords); nil, none is kept.
	records repository.IDistributionRecordRepository
	// retention stores the admin-configured idle retention policy (WithRetention);
	// nil falls back to cfg.IdleRetention.
	retention repository.IStorageRetentionRepository

	kick chan struct{}
	stop chan struct{}
	wg   sync.WaitGroup
}

func NewService(files repository.IOperationFileRepository, groups repository.IOperationFileGroupRepository,
	strategies repository.IDistributionStrategyRepository, store Store, bus eventbus.IEventBus, cfg Config, logger *zap.Logger) *Service {
	if cfg.SweepEvery <= 0 {
		cfg.SweepEvery = 10 * time.Minute
	}
	return &Service{files: files, groups: groups, strategies: strategies, store: store, bus: bus, cfg: cfg, logger: logger,
		now: func() time.Time { return time.Now().UTC() }, rnd: rand.IntN, kick: make(chan struct{}, 1), stop: make(chan struct{})}
}

// MaxSize is the largest file an upload takes.
func (s *Service) MaxSize() int64 { return s.cfg.MaxSize }

// objectKey is where a file's bytes are in the bucket.
func objectKey(operationID, fileID uuid.UUID) string {
	return operationID.String() + "/" + fileID.String()
}

// sniffLen is how much of a file its type is read from: mimetype's own
// default.
const sniffLen = 3072

// NameError is a name a file or a group does not take, and why.
type NameError struct{ Reason string }

func (e *NameError) Error() string { return e.Reason }

// CleanName is a name as a file keeps it: its surrounding spaces trimmed. A
// *NameError says what is wrong with one it does not take: none, ".", "..",
// a path (a slash or a backslash), a control character, invalid UTF-8, or
// one over MaxNameLen bytes.
func CleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		return "", &NameError{"a file needs a name"}
	case name == "." || name == "..":
		return "", &NameError{fmt.Sprintf("%q is not a file's name", name)}
	case strings.ContainsAny(name, `/\`):
		return "", &NameError{"a file's name holds no slashes"}
	case !utf8.ValidString(name):
		return "", &NameError{"a file's name is text (UTF-8)"}
	case strings.IndexFunc(name, unicode.IsControl) >= 0:
		return "", &NameError{"a file's name holds no control characters"}
	case len(name) > MaxNameLen:
		return "", &NameError{fmt.Sprintf("a file's name is at most %d bytes", MaxNameLen)}
	}
	return name, nil
}

// CleanGroupName is a name as a group keeps it: its surrounding spaces
// trimmed. A *NameError says what is wrong with one it does not take: none,
// a control character, invalid UTF-8, or one over MaxNameLen bytes. A
// group's name is only shown, never a path: a slash is fine.
func CleanGroupName(name string) (string, error) {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		return "", &NameError{"a group needs a name"}
	case !utf8.ValidString(name):
		return "", &NameError{"a group's name is text (UTF-8)"}
	case strings.IndexFunc(name, unicode.IsControl) >= 0:
		return "", &NameError{"a group's name holds no control characters"}
	case len(name) > MaxNameLen:
		return "", &NameError{fmt.Sprintf("a group's name is at most %d bytes", MaxNameLen)}
	}
	return name, nil
}

// Target is the group an upload goes into: GroupID's, or, when it is
// uuid.Nil, a new one named GroupName.
type Target struct {
	GroupID     uuid.UUID
	GroupName   string
	Ephemeral   bool
	OwnerTaskID *uuid.UUID
}

// Put keeps a file an operator uploads to an operation, streamed from body
// into the bucket as it comes, never held whole: at most MaxSize bytes, or
// ErrTooLarge and nothing kept. Its type is what its first bytes say. It
// goes into the group target names (ErrGroupGone when that is not the
// operation's, or is gone by the time the file is in), or into a new group
// made with it.
func (s *Service) Put(ctx context.Context, operationID uuid.UUID, target Target, by models.ModuleActor, name string, body io.Reader) (*models.OperationFile, error) {
	name, err := CleanName(name)
	if err != nil {
		return nil, err
	}
	var groupName string
	if target.GroupID == uuid.Nil {
		if groupName, err = CleanGroupName(target.GroupName); err != nil {
			return nil, err
		}
	} else if _, err := s.groupIn(ctx, operationID, target.GroupID); err != nil {
		return nil, err
	}
	// The first bytes say its type, which the object is stored with.
	head := make([]byte, sniffLen)
	n, err := io.ReadFull(body, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("read the upload: %w", err)
	}
	head = head[:n]
	contentType := mimetype.Detect(head).String()

	id := uuid.New()
	key := objectKey(operationID, id)
	sum := sha256.New()
	// One byte past the max tells a file over it.
	limited := &io.LimitedReader{R: io.MultiReader(bytes.NewReader(head), body), N: s.cfg.MaxSize + 1}
	size, err := s.store.PutStream(ctx, key, io.TeeReader(limited, sum), contentType)
	if err == nil && size > s.cfg.MaxSize {
		err = ErrTooLarge
	}
	if err != nil {
		s.drop(ctx, key)
		return nil, err
	}
	f := &models.OperationFile{FileID: id, OperationID: operationID, GroupID: target.GroupID, Name: name, Size: size,
		SHA256: hex.EncodeToString(sum.Sum(nil)), ContentType: contentType, UploadedBy: by}
	if target.GroupID == uuid.Nil {
		// A new group counts its file from the start: no one else knows it
		// until both are kept.
		g := &models.OperationFileGroup{
			GroupID:     uuid.New(),
			OperationID: operationID,
			Name:        groupName,
			Files:       1,
			Size:        size,
			CreatedBy:   by,
			Ephemeral:   target.Ephemeral,
			OwnerTaskID: target.OwnerTaskID,
		}
		if err := s.groups.Insert(ctx, g); err != nil {
			s.drop(ctx, key)
			return nil, fmt.Errorf("keep the group's record: %w", err)
		}
		f.GroupID = g.GroupID
		if err := s.files.Insert(ctx, f); err != nil {
			if err := s.groups.Delete(context.WithoutCancel(ctx), g.GroupID); err != nil {
				s.logger.Warn("operation files: drop an upload's group", zap.String("group_id", g.GroupID.String()), zap.Error(err))
			}
			s.drop(ctx, key)
			return nil, fmt.Errorf("keep the file's record: %w", err)
		}
	} else {
		// Counted in first: a group deleted meanwhile refuses it.
		if _, ok, err := s.groups.Add(ctx, target.GroupID, 1, size); err != nil || !ok {
			s.drop(ctx, key)
			if err != nil {
				return nil, fmt.Errorf("count the file in its group: %w", err)
			}
			return nil, ErrGroupGone
		}
		if err := s.files.Insert(ctx, f); err != nil {
			s.leave(context.WithoutCancel(ctx), f.OperationID, target.GroupID, size)
			s.drop(ctx, key)
			return nil, fmt.Errorf("keep the file's record: %w", err)
		}
	}
	s.logger.Info("operation file uploaded", zap.String("file_id", id.String()), zap.String("group_id", f.GroupID.String()),
		zap.String("operation_id", operationID.String()), zap.String("name", name), zap.Int64("size", size), zap.String("by", by.Name))
	s.changed(operationID, f.GroupID, f.FileID, false)
	return f, nil
}

// drop deletes an object an upload left, even when its request was
// cancelled (a client gone mid-upload).
func (s *Service) drop(ctx context.Context, key string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	if err := s.store.Delete(ctx, key); err != nil {
		s.logger.Warn("operation files: drop an upload's object", zap.String("key", key), zap.Error(err))
	}
}

// Get is a file's record; ErrNotFound when there is none, or it is deleted.
func (s *Service) Get(ctx context.Context, fileID uuid.UUID) (*models.OperationFile, error) {
	f, err := s.files.FindByFileID(ctx, fileID)
	if repository.IsNotFound(err) || (err == nil && f.DeletedAt != nil) {
		return nil, ErrNotFound
	}
	return f, err
}

// Group is a group's record; ErrGroupGone when there is none, it is
// deleted, or it holds no file (on its way out with its last).
func (s *Service) Group(ctx context.Context, groupID uuid.UUID) (*models.OperationFileGroup, error) {
	g, err := s.groups.FindByGroupID(ctx, groupID)
	if repository.IsNotFound(err) || (err == nil && (g.DeletingAt != nil || g.Files <= 0)) {
		return nil, ErrGroupGone
	}
	return g, err
}

// groupIn is Group, for a group of operationID only.
func (s *Service) groupIn(ctx context.Context, operationID, groupID uuid.UUID) (*models.OperationFileGroup, error) {
	g, err := s.Group(ctx, groupID)
	if err == nil && g.OperationID != operationID {
		return nil, ErrGroupGone
	}
	return g, err
}

// Open is a file's bytes, which the caller closes. The body seeks (ranges).
func (s *Service) Open(ctx context.Context, f *models.OperationFile) (io.ReadCloser, error) {
	body, _, err := s.store.Get(ctx, objectKey(f.OperationID, f.FileID))
	return body, err
}

// GroupFilter is an operation's groups list's filter for a search: over the
// groups' names, and over their files' (name, type, SHA-256, uploader).
func (s *Service) GroupFilter(ctx context.Context, operationID uuid.UUID, search string) (repository.OperationFileGroupFilter, error) {
	f := repository.OperationFileGroupFilter{Search: search}
	if search == "" {
		return f, nil
	}
	ids, err := s.files.GroupIDsMatching(ctx, operationID, search)
	f.Holding = ids
	return f, err
}

// ListGroups is a page of an operation's groups, newest first.
func (s *Service) ListGroups(ctx context.Context, operationID uuid.UUID, f repository.OperationFileGroupFilter, cursor *pagination.Cursor, limit int64, forward bool) ([]models.OperationFileGroup, error) {
	return s.groups.List(ctx, operationID, f, cursor, limit, forward)
}

// CountGroups is how many of an operation's groups match f.
func (s *Service) CountGroups(ctx context.Context, operationID uuid.UUID, f repository.OperationFileGroupFilter) (int64, error) {
	return s.groups.Count(ctx, operationID, f)
}

// SoleFiles is the file of each of groups that holds one, by its group's
// id: what the list shows such a group as.
func (s *Service) SoleFiles(ctx context.Context, groups []models.OperationFileGroup) (map[uuid.UUID]*models.OperationFile, error) {
	var ids []uuid.UUID
	for _, g := range groups {
		if g.Files == 1 {
			ids = append(ids, g.GroupID)
		}
	}
	out := map[uuid.UUID]*models.OperationFile{}
	if len(ids) == 0 {
		return out, nil
	}
	// Twice as many as asked: a group whose count is off shows as a group.
	files, err := s.files.FilesOfGroups(ctx, ids, int64(2*len(ids)))
	if err != nil {
		return nil, err
	}
	seen := map[uuid.UUID]int{}
	for i := range files {
		seen[files[i].GroupID]++
		out[files[i].GroupID] = &files[i]
	}
	for id, n := range seen {
		if n != 1 {
			delete(out, id)
		}
	}
	return out, nil
}

// List is a page of a group's files, newest first.
func (s *Service) List(ctx context.Context, groupID uuid.UUID, f repository.OperationFileFilter, cursor *pagination.Cursor, limit int64, forward bool) ([]models.OperationFile, error) {
	return s.files.List(ctx, groupID, f, cursor, limit, forward)
}

// Count is how many of a group's files match f.
func (s *Service) Count(ctx context.Context, groupID uuid.UUID, f repository.OperationFileFilter) (int64, error) {
	return s.files.Count(ctx, groupID, f)
}

// Rename gives a file another name (CleanName's rules); ErrNotFound when it
// is gone. Its group's name stays as it is.
func (s *Service) Rename(ctx context.Context, fileID uuid.UUID, name string) (*models.OperationFile, error) {
	name, err := CleanName(name)
	if err != nil {
		return nil, err
	}
	f, err := s.files.Rename(ctx, fileID, name)
	if repository.IsNotFound(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	// Its strategies' channels are not told: they know a strategy by its id
	// and params, and a grant carries the name.
	s.changed(f.OperationID, f.GroupID, f.FileID, false)
	return f, nil
}

// RenameGroup gives a group another name (CleanGroupName's rules);
// ErrGroupGone when it is gone. Its files' names stay as they are.
func (s *Service) RenameGroup(ctx context.Context, groupID uuid.UUID, name string) (*models.OperationFileGroup, error) {
	name, err := CleanGroupName(name)
	if err != nil {
		return nil, err
	}
	g, err := s.groups.Rename(ctx, groupID, name)
	if repository.IsNotFound(err) {
		return nil, ErrGroupGone
	}
	if err != nil {
		return nil, err
	}
	s.changed(g.OperationID, g.GroupID, uuid.Nil, false)
	return g, nil
}

// Move puts a file in another group of its operation, which goes with it
// when it was the last file there. ErrNotFound: the file is gone;
// ErrGroupGone: the group it goes to is.
func (s *Service) Move(ctx context.Context, fileID, groupID uuid.UUID) (*models.OperationFile, error) {
	f, err := s.Get(ctx, fileID)
	if err != nil {
		return nil, err
	}
	if f.GroupID == groupID {
		return f, nil
	}
	if _, err := s.groupIn(ctx, f.OperationID, groupID); err != nil {
		return nil, err
	}
	// Counted in where it goes first, as an upload is.
	if _, ok, err := s.groups.Add(ctx, groupID, 1, f.Size); err != nil {
		return nil, fmt.Errorf("count the file in its group: %w", err)
	} else if !ok {
		return nil, ErrGroupGone
	}
	moved, err := s.files.Move(ctx, fileID, f.GroupID, groupID)
	if err != nil || !moved {
		s.leave(context.WithoutCancel(ctx), f.OperationID, groupID, f.Size)
		if err != nil {
			return nil, fmt.Errorf("move the file: %w", err)
		}
		return nil, ErrNotFound
	}
	from := f.GroupID
	f.GroupID = groupID
	// It leaves the strategies of the group it left.
	s.dropFile(context.WithoutCancel(ctx), fileID)
	// Its distribution records go with it, before the group it left may go.
	if s.records != nil {
		if err := s.records.MoveFile(context.WithoutCancel(ctx), fileID, groupID); err != nil {
			s.logger.Warn("operation files: move a file's distribution records", zap.String("file_id", fileID.String()), zap.Error(err))
		}
	}
	s.leave(context.WithoutCancel(ctx), f.OperationID, from, f.Size)
	s.logger.Info("operation file moved", zap.String("file_id", fileID.String()), zap.String("from", from.String()), zap.String("to", groupID.String()))
	s.changed(f.OperationID, groupID, f.FileID, false)
	return f, nil
}

// leave counts a file out of its group, and removes the group when that was
// its last.
func (s *Service) leave(ctx context.Context, operationID, groupID uuid.UUID, size int64) {
	g, ok, err := s.groups.Add(ctx, groupID, -1, -size)
	if err != nil {
		s.logger.Warn("operation files: count a file out of its group", zap.String("group_id", groupID.String()), zap.Error(err))
		return
	}
	if !ok || g.Files > 0 {
		return
	}
	gone, err := s.groups.DeleteIfEmpty(ctx, groupID)
	if err != nil {
		s.logger.Warn("operation files: remove an empty group", zap.String("group_id", groupID.String()), zap.Error(err))
		return
	}
	if gone {
		s.dropGroup(ctx, groupID)
		s.logger.Info("operation file group gone with its last file", zap.String("group_id", groupID.String()))
		s.changed(operationID, groupID, uuid.Nil, true)
	}
}

// Delete deletes a file: marked, gone from the lists and the downloads at
// once, then its bytes and its record removed (a failure leaves it to the
// sweep). Its group goes with it when it was the group's last. ErrNotFound
// when it is gone.
func (s *Service) Delete(ctx context.Context, fileID uuid.UUID) error {
	f, ok, err := s.files.Mark(ctx, fileID, s.now())
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	// Marked: what follows finishes though the caller goes.
	ctx = context.WithoutCancel(ctx)
	s.leave(ctx, f.OperationID, f.GroupID, f.Size)
	// It leaves the strategies that held it.
	s.dropFile(ctx, f.FileID)
	s.changed(f.OperationID, f.GroupID, f.FileID, true)
	s.logger.Info("operation file deleted", zap.String("file_id", fileID.String()), zap.String("operation_id", f.OperationID.String()),
		zap.String("name", f.Name))
	if err := s.purge(ctx, f); err != nil {
		s.logger.Warn("operation files: a deleted file's bytes stay until the next sweep", zap.String("file_id", fileID.String()), zap.Error(err))
	}
	return nil
}

// IdleRetention returns the configured idle retention duration (0 when disabled).
func (s *Service) IdleRetention() time.Duration {
	return s.retentionDuration(context.Background())
}

// WithRetention attaches the shared storage retention repository so the
// operation-files idle retention policy can be read and updated live.
func (s *Service) WithRetention(repo repository.IStorageRetentionRepository) *Service {
	s.retention = repo
	return s
}

func (s *Service) retentionFallback() models.StorageRetention {
	if s.cfg.IdleRetention <= 0 {
		return models.StorageRetention{Enabled: false, OlderThanDays: 7}
	}
	days := max(1, int(s.cfg.IdleRetention/(24*time.Hour)))
	return models.StorageRetention{Enabled: true, OlderThanDays: days}
}

// Retention returns the effective idle-retention policy for operation files.
func (s *Service) Retention(ctx context.Context) (models.StorageRetention, error) {
	if s.retention == nil {
		return s.retentionFallback(), nil
	}
	return s.retention.GetFor(ctx, repository.StorageRetentionKeyOperationFiles, s.retentionFallback())
}

// SetRetention updates the operation-files idle retention policy and wakes the
// sweep loop when enabled so newly eligible groups are cleaned promptly.
func (s *Service) SetRetention(ctx context.Context, actor models.ModuleActor, enabled bool, days int) (models.StorageRetention, error) {
	if days < 1 || days > 3650 {
		return models.StorageRetention{}, fmt.Errorf("the age is a number of days, 1 to 3650")
	}
	at := s.now()
	p := models.StorageRetention{Enabled: enabled, OlderThanDays: days, UpdatedAt: &at, UpdatedBy: &actor}
	if s.retention != nil {
		if err := s.retention.SetFor(ctx, repository.StorageRetentionKeyOperationFiles, p); err != nil {
			return models.StorageRetention{}, err
		}
	} else {
		if enabled {
			s.cfg.IdleRetention = time.Duration(days) * 24 * time.Hour
		} else {
			s.cfg.IdleRetention = 0
		}
	}
	if enabled {
		select {
		case s.kick <- struct{}{}:
		default:
		}
	}
	return p, nil
}

func (s *Service) retentionDuration(ctx context.Context) time.Duration {
	p, err := s.Retention(ctx)
	if err != nil {
		return s.cfg.IdleRetention
	}
	if !p.Enabled || p.OlderThanDays <= 0 {
		return 0
	}
	return time.Duration(p.OlderThanDays) * 24 * time.Hour
}

// IdleCleanupOperation summarizes idle operation-file groups eligible for cleanup in one operation.
type IdleCleanupOperation struct {
	OperationID uuid.UUID
	Groups      int64
	Bytes       int64
}

// IdleCleanupPreview summarizes all idle operation-file groups eligible for cleanup at olderThanDays.
type IdleCleanupPreview struct {
	OlderThanDays int
	Before        time.Time
	Groups        int64
	Bytes         int64
	Operations    []IdleCleanupOperation
}

// PreviewIdleCleanup returns the non-Keep groups whose strategies have all
// finished (EXPIRED/INACTIVE) for at least olderThanDays, grouped by operation
// (most bytes first).
func (s *Service) PreviewIdleCleanup(ctx context.Context, olderThanDays int) (IdleCleanupPreview, error) {
	if olderThanDays < 1 || olderThanDays > 3650 {
		return IdleCleanupPreview{}, fmt.Errorf("the age is a number of days, 1 to 3650")
	}
	now := s.now()
	age := time.Duration(olderThanDays) * 24 * time.Hour
	out := IdleCleanupPreview{OlderThanDays: olderThanDays, Before: now.Add(-age)}
	if s.strategies == nil {
		return out, nil
	}
	groups, err := s.groups.All(ctx)
	if err != nil {
		return IdleCleanupPreview{}, err
	}
	byOp := map[uuid.UUID]*IdleCleanupOperation{}
	for i := range groups {
		g := &groups[i]
		if g.DeletingAt != nil || g.Files <= 0 || g.Keep {
			continue
		}
		idleSince, _ := s.reconcileGroupIdle(ctx, g, now)
		if idleSince == nil || now.Before(idleSince.Add(age)) {
			continue
		}
		out.Groups++
		out.Bytes += g.Size
		op := byOp[g.OperationID]
		if op == nil {
			op = &IdleCleanupOperation{OperationID: g.OperationID}
			byOp[g.OperationID] = op
		}
		op.Groups++
		op.Bytes += g.Size
	}
	ops := make([]IdleCleanupOperation, 0, len(byOp))
	for _, op := range byOp {
		ops = append(ops, *op)
	}
	slices.SortFunc(ops, func(a, b IdleCleanupOperation) int {
		if c := cmp.Compare(b.Bytes, a.Bytes); c != 0 {
			return c
		}
		return cmp.Compare(a.OperationID.String(), b.OperationID.String())
	})
	out.Operations = ops
	return out, nil
}

// CleanUpIdle deletes non-Keep idle groups whose strategies have all finished
// for at least olderThanDays (for all operations when operationID is nil, or
// for one operation).
func (s *Service) CleanUpIdle(ctx context.Context, olderThanDays int, operationID *uuid.UUID) (deletedGroups int64, deletedBytes int64, err error) {
	if olderThanDays < 1 || olderThanDays > 3650 {
		return 0, 0, fmt.Errorf("the age is a number of days, 1 to 3650")
	}
	if s.strategies == nil {
		return 0, 0, nil
	}
	groups, err := s.groups.All(ctx)
	if err != nil {
		return 0, 0, err
	}
	now := s.now()
	age := time.Duration(olderThanDays) * 24 * time.Hour
	for i := range groups {
		g := &groups[i]
		if g.DeletingAt != nil || g.Files <= 0 || g.Keep {
			continue
		}
		if operationID != nil && g.OperationID != *operationID {
			continue
		}
		idleSince, _ := s.reconcileGroupIdle(ctx, g, now)
		if idleSince == nil || now.Before(idleSince.Add(age)) {
			continue
		}
		if err := s.DeleteGroup(ctx, g.GroupID); err != nil && !errors.Is(err, ErrGroupGone) {
			return deletedGroups, deletedBytes, err
		}
		deletedGroups++
		deletedBytes += g.Size
	}
	return deletedGroups, deletedBytes, nil
}

// SetGroupKeep marks or unmarks a group as exempt from automatic idle cleanup.
func (s *Service) SetGroupKeep(ctx context.Context, groupID uuid.UUID, keep bool) (*models.OperationFileGroup, error) {
	g, err := s.groups.SetKeep(ctx, groupID, keep)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, ErrGroupGone
		}
		return nil, err
	}
	s.changed(g.OperationID, g.GroupID, uuid.Nil, false)
	return g, nil
}

// DeleteGroup deletes a group and its files: the group and its files
// marked, gone from the lists and the downloads at once, their bytes and
// records removed in the background. ErrGroupGone when it is gone.
func (s *Service) DeleteGroup(ctx context.Context, groupID uuid.UUID) error {
	g, ok, err := s.groups.MarkDeleting(ctx, groupID, s.now())
	if err != nil {
		return err
	}
	if !ok {
		return ErrGroupGone
	}
	s.markGroup(context.WithoutCancel(ctx), g)
	// The strategies of its files, at once: their channels get their sets
	// again.
	s.resyncAll()
	s.changed(g.OperationID, g.GroupID, uuid.Nil, true)
	s.logger.Info("operation file group deleted", zap.String("group_id", groupID.String()), zap.String("operation_id", g.OperationID.String()),
		zap.String("name", g.Name), zap.Int64("files", g.Files))
	s.Kick()
	return nil
}

// markGroup marks a deleted group's files deleted and counts them out:
// again each sweep, for one whose upload had counted it in just before the
// group was deleted.
func (s *Service) markGroup(ctx context.Context, g *models.OperationFileGroup) {
	n, err := s.files.MarkGroup(ctx, g.GroupID, s.now())
	if err != nil {
		s.logger.Warn("operation files: mark a deleted group's files", zap.String("group_id", g.GroupID.String()), zap.Error(err))
		return
	}
	if n > 0 {
		if _, _, err := s.groups.Add(ctx, g.GroupID, -n, 0); err != nil {
			s.logger.Warn("operation files: count a deleted group's files out", zap.String("group_id", g.GroupID.String()), zap.Error(err))
		}
	}
}

// purge removes a deleted file's bytes, then takes it out of the
// distribution strategies that held it (again: a group's delete marks its
// files alone), then its record: what fails is tried again while the record
// is there.
func (s *Service) purge(ctx context.Context, f *models.OperationFile) error {
	if err := s.store.Delete(ctx, objectKey(f.OperationID, f.FileID)); err != nil {
		return fmt.Errorf("delete the file's bytes: %w", err)
	}
	if err := s.strategies.RemoveFile(ctx, f.FileID); err != nil {
		return fmt.Errorf("take the file out of its distribution strategies: %w", err)
	}
	if _, err := s.files.Delete(ctx, f.FileID); err != nil {
		return fmt.Errorf("delete the file's record: %w", err)
	}
	return nil
}

// DeleteByOperation removes every file, group and distribution strategy of
// an operation, bytes and records: the operation's delete.
func (s *Service) DeleteByOperation(ctx context.Context, operationID uuid.UUID) error {
	if err := s.strategies.DeleteByOperationID(ctx, operationID); err != nil {
		return err
	}
	if s.records != nil {
		if err := s.records.DeleteByOperationID(ctx, operationID); err != nil {
			return err
		}
	}
	ids, err := s.files.FileIDsByOperation(ctx, operationID)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := s.store.Delete(ctx, objectKey(operationID, id)); err != nil {
			s.logger.Warn("operation files: delete a deleted operation's file's bytes", zap.String("file_id", id.String()), zap.Error(err))
		}
	}
	if err := s.files.DeleteByOperationID(ctx, operationID); err != nil {
		return err
	}
	// Its strategies went first: their channels get their sets again.
	s.resyncAll()
	return s.groups.DeleteByOperationID(ctx, operationID)
}

// sweepBatch is how many deleted files a sweep reads at a time.
const sweepBatch = 100

// landingWait is how long a deleted group waits for a file an upload
// counted in just before the delete: its record lands within it, or never
// will (a core stopped between the two writes).
const landingWait = time.Minute

// Start repairs what a stopped core may have left (Repair), before core
// serves, then sweeps now, every SweepEvery and when a group is deleted.
func (s *Service) Start() {
	s.Repair(context.Background())
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		tick := time.NewTicker(s.cfg.SweepEvery)
		defer tick.Stop()
		for {
			s.Sweep(context.Background())
			select {
			case <-s.stop:
				return
			case <-tick.C:
			case <-s.kick:
			}
		}
	}()
}

func (s *Service) Stop() {
	select {
	case <-s.stop:
	default:
		close(s.stop)
	}
	s.wg.Wait()
}

// Kick has the sweep run now (once more, if it is running).
func (s *Service) Kick() {
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

// Sweep finishes deletes: a deleted group's files marked (again), every
// marked file's bytes and record removed, and a deleted group's record once
// none of its files is left.
func (s *Service) Sweep(ctx context.Context) {
	deleting, err := s.groups.Deleting(ctx)
	if err != nil {
		s.logger.Error("operation files: sweep: the deleted groups", zap.Error(err))
		return
	}
	for i := range deleting {
		s.markGroup(ctx, &deleting[i])
	}
	for {
		batch, err := s.files.Marked(ctx, sweepBatch)
		if err != nil {
			s.logger.Error("operation files: sweep: the deleted files", zap.Error(err))
			return
		}
		failed := 0
		for i := range batch {
			if err := s.purge(ctx, &batch[i]); err != nil {
				failed++
				s.logger.Warn("operation files: sweep: remove a deleted file", zap.String("file_id", batch[i].FileID.String()), zap.Error(err))
			}
		}
		// What failed is read again first: done until the next sweep.
		if len(batch) < sweepBatch || failed == len(batch) {
			break
		}
	}
	landingSoon := false
	for _, g := range deleting {
		if s.finishGroup(ctx, g.GroupID) {
			landingSoon = true
		}
	}
	// A file still landing is marked and removed a moment later; a delete a
	// failure held waits for the next sweep.
	if landingSoon {
		time.AfterFunc(2*time.Second, s.Kick)
	}
	s.sweepIdleGroups(ctx)
}

func groupIsIdle(strats []models.DistributionStrategy, now time.Time) bool {
	if len(strats) == 0 {
		return false
	}
	for i := range strats {
		st := strats[i].StateAt(now)
		if st != models.DistributionStrategyExpired && st != models.DistributionStrategyInactive {
			return false
		}
	}
	return true
}

func (s *Service) reconcileGroupIdle(ctx context.Context, g *models.OperationFileGroup, now time.Time) (*time.Time, bool) {
	if s.strategies == nil || g == nil || g.DeletingAt != nil {
		return nil, false
	}
	strats, err := s.strategies.ListByGroup(ctx, g.GroupID)
	if err != nil {
		s.logger.Warn("operation files: read strategies for idle check", zap.String("group_id", g.GroupID.String()), zap.Error(err))
		return g.IdleSince, false
	}
	if groupIsIdle(strats, now) {
		if g.IdleSince == nil {
			t := now
			if err := s.groups.SetIdleSince(ctx, g.GroupID, &t); err != nil {
				s.logger.Warn("operation files: set idle_since", zap.String("group_id", g.GroupID.String()), zap.Error(err))
				return nil, false
			}
			g.IdleSince = &t
			return &t, true
		}
		return g.IdleSince, false
	}
	if g.IdleSince != nil {
		if err := s.groups.SetIdleSince(ctx, g.GroupID, nil); err != nil {
			s.logger.Warn("operation files: clear idle_since", zap.String("group_id", g.GroupID.String()), zap.Error(err))
			return g.IdleSince, false
		}
		g.IdleSince = nil
		return nil, true
	}
	return nil, false
}

func (s *Service) reconcileGroupIdleByID(ctx context.Context, groupID uuid.UUID, now time.Time) {
	if s.strategies == nil || groupID == uuid.Nil {
		return
	}
	g, err := s.groups.FindByGroupID(ctx, groupID)
	if err != nil {
		return
	}
	if _, changed := s.reconcileGroupIdle(ctx, g, now); changed {
		s.changed(g.OperationID, g.GroupID, uuid.Nil, false)
	}
}

func (s *Service) sweepIdleGroups(ctx context.Context) {
	retention := s.retentionDuration(ctx)
	if retention <= 0 || s.strategies == nil {
		return
	}
	groups, err := s.groups.All(ctx)
	if err != nil {
		s.logger.Error("operation files: sweep: list groups for idle cleanup", zap.Error(err))
		return
	}
	now := s.now()
	for i := range groups {
		g := &groups[i]
		if g.DeletingAt != nil || g.Files <= 0 {
			continue
		}
		idleSince, changed := s.reconcileGroupIdle(ctx, g, now)
		if idleSince != nil && !g.Keep && !now.Before(idleSince.Add(retention)) {
			s.logger.Info("operation files: auto-deleting idle group",
				zap.String("group_id", g.GroupID.String()),
				zap.String("operation_id", g.OperationID.String()),
				zap.Time("idle_since", *idleSince))
			if err := s.DeleteGroup(ctx, g.GroupID); err != nil && !errors.Is(err, ErrGroupGone) {
				s.logger.Warn("operation files: auto-delete idle group", zap.String("group_id", g.GroupID.String()), zap.Error(err))
			}
			continue
		}
		if changed {
			s.changed(g.OperationID, g.GroupID, uuid.Nil, false)
		}
	}
}

// finishGroup removes a deleted group's record once none of its files is
// left. It leaves it while some are, or while one its count says is on its
// way may still land: true then.
func (s *Service) finishGroup(ctx context.Context, groupID uuid.UUID) (landing bool) {
	n, err := s.files.Records(ctx, groupID)
	if err != nil || n > 0 {
		return false
	}
	g, err := s.groups.FindByGroupID(ctx, groupID)
	if err != nil {
		return false
	}
	if g.Files > 0 && g.DeletingAt != nil && s.now().Sub(*g.DeletingAt) < landingWait {
		return true
	}
	if err := s.groups.Delete(ctx, groupID); err != nil {
		s.logger.Warn("operation files: sweep: remove a deleted group", zap.String("group_id", groupID.String()), zap.Error(err))
		return false
	}
	s.dropGroup(ctx, groupID)
	s.logger.Info("operation file group's delete finished", zap.String("group_id", groupID.String()), zap.String("name", g.Name))
	return false
}

// Repair puts right what a core stopped between two writes may have left,
// before core serves (nothing is on its way then): a group counts what it
// holds, a group that holds nothing goes, and a file of no group (one kept
// before files had groups, or whose group is gone) gets a group of its own,
// named as it, made when it was uploaded.
func (s *Service) Repair(ctx context.Context) {
	groups, err := s.groups.All(ctx)
	if err != nil {
		s.logger.Error("operation files: repair: the groups", zap.Error(err))
		return
	}
	counts, err := s.files.Counts(ctx)
	if err != nil {
		s.logger.Error("operation files: repair: the files", zap.Error(err))
		return
	}
	known := make(map[uuid.UUID]bool, len(groups))
	recounted, emptied := 0, 0
	for _, g := range groups {
		known[g.GroupID] = true
		c := counts[g.GroupID]
		if c.Files == 0 && g.DeletingAt == nil {
			if err := s.groups.Delete(ctx, g.GroupID); err != nil {
				s.logger.Warn("operation files: repair: remove an empty group", zap.String("group_id", g.GroupID.String()), zap.Error(err))
			} else {
				s.dropGroup(ctx, g.GroupID)
				emptied++
			}
			continue
		}
		if c.Files != g.Files || c.Size != g.Size {
			if err := s.groups.SetCounts(ctx, g.GroupID, c.Files, c.Size); err != nil {
				s.logger.Warn("operation files: repair: count a group", zap.String("group_id", g.GroupID.String()), zap.Error(err))
			} else {
				recounted++
			}
		}
	}
	var lost []uuid.UUID
	for id := range counts {
		if !known[id] {
			lost = append(lost, id)
		}
	}
	ungrouped, err := s.files.Ungrouped(ctx, lost)
	if err != nil {
		s.logger.Error("operation files: repair: the files of no group", zap.Error(err))
		return
	}
	grouped := 0
	for _, f := range ungrouped {
		g := &models.OperationFileGroup{DefaultField: field.DefaultField{CreateAt: f.CreateAt}, GroupID: uuid.New(),
			OperationID: f.OperationID, Name: f.Name, Files: 1, Size: f.Size, CreatedBy: f.UploadedBy}
		if err := s.groups.Insert(ctx, g); err != nil {
			s.logger.Warn("operation files: repair: a group for a file", zap.String("file_id", f.FileID.String()), zap.Error(err))
			continue
		}
		if err := s.files.SetGroup(ctx, f.FileID, g.GroupID); err != nil {
			s.logger.Warn("operation files: repair: put a file in its group", zap.String("file_id", f.FileID.String()), zap.Error(err))
			_ = s.groups.Delete(ctx, g.GroupID)
			continue
		}
		grouped++
	}
	orphaned := s.repairStrategies(ctx)
	if recounted+emptied+grouped+orphaned > 0 {
		s.logger.Info("operation files repaired", zap.Int("groups_recounted", recounted), zap.Int("empty_groups_removed", emptied),
			zap.Int("files_given_groups", grouped), zap.Int("strategies_repaired", orphaned))
	}
}

// repairStrategies removes the distribution strategies of a group gone (or
// of none: kept before strategies had groups), and takes the files gone
// out of those that held them: what a core stopped between two writes left.
// It says how many it put right.
func (s *Service) repairStrategies(ctx context.Context) int {
	n, err := s.strategies.DeleteGroupless(ctx)
	if err != nil {
		s.logger.Warn("operation files: repair: remove the strategies of no group", zap.Error(err))
	}
	repaired := int(n)
	groupIDs, err := s.strategies.GroupIDs(ctx)
	if err != nil {
		s.logger.Error("operation files: repair: the distribution strategies' groups", zap.Error(err))
		return repaired
	}
	for _, id := range groupIDs {
		if _, err := s.groups.FindByGroupID(ctx, id); !repository.IsNotFound(err) {
			continue
		}
		if err := s.strategies.DeleteByGroupID(ctx, id); err != nil {
			s.logger.Warn("operation files: repair: remove a gone group's strategies", zap.String("group_id", id.String()), zap.Error(err))
			continue
		}
		repaired++
	}
	fileIDs, err := s.strategies.FileIDs(ctx)
	if err != nil {
		s.logger.Error("operation files: repair: the distribution strategies' files", zap.Error(err))
		return repaired
	}
	for _, id := range fileIDs {
		if _, err := s.files.FindByFileID(ctx, id); !repository.IsNotFound(err) {
			continue
		}
		if err := s.strategies.RemoveFile(ctx, id); err != nil {
			s.logger.Warn("operation files: repair: take a gone file out of its strategies", zap.String("file_id", id.String()), zap.Error(err))
			continue
		}
		repaired++
	}
	return repaired
}

// dropGroup removes the distribution strategies and records of a group
// that is gone. Its strategies served nothing since its files were marked.
func (s *Service) dropGroup(ctx context.Context, groupID uuid.UUID) {
	if err := s.strategies.DeleteByGroupID(ctx, groupID); err != nil {
		s.logger.Warn("operation files: remove a gone group's distribution strategies", zap.String("group_id", groupID.String()), zap.Error(err))
	}
	s.dropRecords(ctx, groupID)
}

// dropRecords removes the distribution records of a group that is gone.
func (s *Service) dropRecords(ctx context.Context, groupID uuid.UUID) {
	if s.records == nil {
		return
	}
	if err := s.records.DeleteByGroupID(ctx, groupID); err != nil {
		s.logger.Warn("operation files: remove a gone group's distribution records", zap.String("group_id", groupID.String()), zap.Error(err))
	}
}

// changed tells the group's pages a file, or the group, changed (deleted:
// went).
func (s *Service) changed(operationID, groupID, fileID uuid.UUID, deleted bool) {
	s.publish(operationID, groupID, fileID, deleted, eventbus.OperationFileChangeFiles)
}

// strategiesChanged tells the group's pages one of its strategies changed.
func (s *Service) strategiesChanged(operationID, groupID uuid.UUID) {
	s.reconcileGroupIdleByID(context.Background(), groupID, s.now())
	s.publish(operationID, groupID, uuid.Nil, false, eventbus.OperationFileChangeStrategies)
}

// recordsChanged tells the group's pages a fetch was decided: a record, and
// the strategy's downloads.
func (s *Service) recordsChanged(operationID, groupID uuid.UUID) {
	s.publish(operationID, groupID, uuid.Nil, false, eventbus.OperationFileChangeRecords)
}

func (s *Service) publish(operationID, groupID, fileID uuid.UUID, deleted bool, change string) {
	if s.bus == nil {
		return
	}
	p := eventbus.OperationFileEventPayload{OperationID: operationID.String(), GroupID: groupID.String(), Deleted: deleted, Change: change}
	if fileID != uuid.Nil {
		p.FileID = fileID.String()
	}
	s.bus.Publish(eventbus.NewOperationFileChangedEvent(p))
}
