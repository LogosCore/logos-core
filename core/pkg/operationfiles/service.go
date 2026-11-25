// Package operationfiles keeps the files operators keep in an operation (the
// Files page; docs: Core Infrastructure, operation files): uploaded from
// their computers, streamed into the operation files bucket as they come,
// kept as they came until someone deletes them or the operation is deleted.
// Their records are models.OperationFile.
package operationfiles

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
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
	"go.uber.org/zap"
)

// ErrTooLarge is an upload over the largest taken (Config.MaxSize).
var ErrTooLarge = errors.New("the file is over the largest an upload takes")

// ErrNotFound is a file that is not there (any more).
var ErrNotFound = errors.New("no such file")

// MaxNameLen is the longest name a file takes, in bytes: what file systems
// allow one.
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
}

type Service struct {
	files  repository.IOperationFileRepository
	store  Store
	bus    eventbus.IEventBus
	cfg    Config
	logger *zap.Logger
}

func NewService(files repository.IOperationFileRepository, store Store, bus eventbus.IEventBus, cfg Config, logger *zap.Logger) *Service {
	return &Service{files: files, store: store, bus: bus, cfg: cfg, logger: logger}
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

// NameError is a name a file does not take, and why.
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

// Put keeps a file an operator uploads to an operation, streamed from body
// into the bucket as it comes, never held whole: at most MaxSize bytes, or
// ErrTooLarge and nothing kept. Its type is what its first bytes say.
func (s *Service) Put(ctx context.Context, operationID uuid.UUID, by models.ModuleActor, name string, body io.Reader) (*models.OperationFile, error) {
	name, err := CleanName(name)
	if err != nil {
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
	f := &models.OperationFile{FileID: id, OperationID: operationID, Name: name, Size: size,
		SHA256: hex.EncodeToString(sum.Sum(nil)), ContentType: contentType, UploadedBy: by}
	if err := s.files.Insert(ctx, f); err != nil {
		s.drop(ctx, key)
		return nil, fmt.Errorf("keep the file's record: %w", err)
	}
	s.logger.Info("operation file uploaded", zap.String("file_id", id.String()), zap.String("operation_id", operationID.String()),
		zap.String("name", name), zap.Int64("size", size), zap.String("by", by.Name))
	s.changed(f.OperationID, f.FileID, false)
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

// Get is a file's record; ErrNotFound when there is none.
func (s *Service) Get(ctx context.Context, fileID uuid.UUID) (*models.OperationFile, error) {
	f, err := s.files.FindByFileID(ctx, fileID)
	if repository.IsNotFound(err) {
		return nil, ErrNotFound
	}
	return f, err
}

// Open is a file's bytes, which the caller closes. The body seeks (ranges).
func (s *Service) Open(ctx context.Context, f *models.OperationFile) (io.ReadCloser, error) {
	body, _, err := s.store.Get(ctx, objectKey(f.OperationID, f.FileID))
	return body, err
}

// List is a page of an operation's files, newest first.
func (s *Service) List(ctx context.Context, operationID uuid.UUID, f repository.OperationFileFilter, cursor *pagination.Cursor, limit int64, forward bool) ([]models.OperationFile, error) {
	return s.files.List(ctx, operationID, f, cursor, limit, forward)
}

// Count is how many of an operation's files match f.
func (s *Service) Count(ctx context.Context, operationID uuid.UUID, f repository.OperationFileFilter) (int64, error) {
	return s.files.Count(ctx, operationID, f)
}

// Rename gives a file another name (CleanName's rules); ErrNotFound when it
// is gone.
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
	s.changed(f.OperationID, f.FileID, false)
	return f, nil
}

// Delete removes a file, bytes and record: the bytes first, so a failure
// leaves the file whole to delete again; ErrNotFound when it is gone.
func (s *Service) Delete(ctx context.Context, fileID uuid.UUID) error {
	f, err := s.Get(ctx, fileID)
	if err != nil {
		return err
	}
	if err := s.store.Delete(ctx, objectKey(f.OperationID, f.FileID)); err != nil {
		return fmt.Errorf("delete the file's bytes: %w", err)
	}
	if _, err := s.files.Delete(ctx, fileID); err != nil {
		return fmt.Errorf("delete the file's record: %w", err)
	}
	s.logger.Info("operation file deleted", zap.String("file_id", fileID.String()), zap.String("operation_id", f.OperationID.String()),
		zap.String("name", f.Name))
	s.changed(f.OperationID, f.FileID, true)
	return nil
}

// DeleteByOperation removes every file of an operation, bytes and records:
// the operation's delete.
func (s *Service) DeleteByOperation(ctx context.Context, operationID uuid.UUID) error {
	ids, err := s.files.FileIDsByOperation(ctx, operationID)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := s.store.Delete(ctx, objectKey(operationID, id)); err != nil {
			s.logger.Warn("operation files: delete a deleted operation's file's bytes", zap.String("file_id", id.String()), zap.Error(err))
		}
	}
	return s.files.DeleteByOperationID(ctx, operationID)
}

func (s *Service) changed(operationID, fileID uuid.UUID, deleted bool) {
	if s.bus == nil {
		return
	}
	s.bus.Publish(eventbus.NewOperationFileChangedEvent(eventbus.OperationFileEventPayload{
		FileID: fileID.String(), OperationID: operationID.String(), Deleted: deleted,
	}))
}
