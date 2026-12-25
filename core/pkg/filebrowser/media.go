package filebrowser

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

// Reserved virtual folders in a machine's DAV tree.
const (
	DAVScreenshotsFolder = "logos-screenshots"
	DAVRecordingsFolder  = "logos-recordings"
)

// Recordings lists a machine's kept recordings (recordings.Service).
type Recordings interface {
	ListInOperation(ctx context.Context, q repository.RecordingQuery, limit int64) ([]models.Recording, error)
}

// MediaFiles lists screenshots (minionfiles.Service).
type MediaFiles interface {
	Files(ctx context.Context, operationID uuid.UUID, kind string, before *repository.MinionFileCursor, limit int64) ([]models.MinionFile, error)
	MachineFiles(ctx context.Context, operationID uuid.UUID, machine, kind string, sessionID *uuid.UUID, before *repository.MinionFileCursor, limit int64) ([]models.MinionFile, error)
}

// WithMedia adds screenshots and recordings to the machine and operation DAV trees.
func (s *Service) WithMedia(recordings Recordings, files MediaFiles) *Service {
	s.recordings = recordings
	s.mediaFiles = files
	return s
}

func (s *Service) collectedMediaForMachine(ctx context.Context, op uuid.UUID, machine string) ([]CollectedFile, error) {
	var out []CollectedFile
	if s.mediaFiles != nil {
		files, err := s.mediaFiles.MachineFiles(ctx, op, machine, models.MinionFileKindScreenshot, nil, nil, 0)
		if err != nil {
			return nil, err
		}
		out = append(out, collectedScreenshots(files, machine)...)
	}
	if s.recordings != nil {
		recs, err := s.recordings.ListInOperation(ctx, repository.RecordingQuery{OperationID: op, Machine: &machine}, 0)
		if err != nil {
			return nil, err
		}
		out = append(out, collectedRecordings(recs, machine)...)
	}
	return out, nil
}

func (s *Service) collectedMediaForOperation(ctx context.Context, op uuid.UUID) ([]CollectedFile, error) {
	var out []CollectedFile
	if s.mediaFiles != nil {
		files, err := s.mediaFiles.Files(ctx, op, models.MinionFileKindScreenshot, nil, 0)
		if err != nil {
			return nil, err
		}
		out = append(out, collectedScreenshots(files, "")...)
	}
	if s.recordings != nil {
		recs, err := s.recordings.ListInOperation(ctx, repository.RecordingQuery{OperationID: op}, 0)
		if err != nil {
			return nil, err
		}
		out = append(out, collectedRecordings(recs, "")...)
	}
	return out, nil
}

func collectedScreenshots(files []models.MinionFile, machine string) []CollectedFile {
	out := make([]CollectedFile, 0, len(files))
	for _, f := range files {
		if f.State != models.MinionFileComplete || f.Kind != models.MinionFileKindScreenshot || (machine != "" && f.Machine != machine) {
			continue
		}
		name := "screenshot.png"
		if f.Name != "" {
			name = sanitizeDAVFolder(f.Name)
		}
		name = f.FileID.String() + "-" + name
		mod := f.CreateAt
		if f.DoneAt != nil {
			mod = *f.DoneAt
		}
		contentType := f.ContentType
		if contentType == "" {
			contentType = "application/octet-stream"
		}
		out = append(out, CollectedFile{
			Machine: f.Machine, ExportPath: DAVScreenshotsFolder + "/" + name, RelPath: name,
			FileID: f.FileID, Size: f.Total, SHA256: f.SHA256, ContentType: contentType, ModTime: mod,
		})
	}
	return out
}

func collectedRecordings(recs []models.Recording, machine string) []CollectedFile {
	out := make([]CollectedFile, 0, len(recs))
	for _, rec := range recs {
		if rec.State != models.RecordingStateSaved || rec.CleanedAt != nil || (machine != "" && rec.Machine != machine) {
			continue
		}
		size := rec.Size
		if rec.Video == models.RecordingVideoConverted {
			size = rec.VideoSize
		}
		if size <= 0 {
			continue
		}
		name, contentType := recordingDAVFile(rec)
		mod := rec.StartedAt
		if rec.EndedAt != nil {
			mod = *rec.EndedAt
		}
		if rec.UpdateAt.After(mod) {
			mod = rec.UpdateAt
		}
		out = append(out, CollectedFile{
			Machine: rec.Machine, ExportPath: DAVRecordingsFolder + "/" + name, RelPath: name,
			FileID: rec.RecordingID, Size: size, ContentType: contentType, ModTime: mod,
			Recording: true, Version: fmt.Sprintf("%s:%s:%d", rec.RecordingID, rec.Video, size),
		})
	}
	return out
}

func recordingDAVFile(rec models.Recording) (name, contentType string) {
	task := rec.TaskID.String()[:8]
	if rec.Video == models.RecordingVideoConverted {
		return fmt.Sprintf("desktop-%s-%s-%d-%s.mp4", rec.Front, task, rec.Number, rec.RecordingID), "video/mp4"
	}
	switch rec.FileFormat() {
	case models.RecordingFormatAsciicast:
		return fmt.Sprintf("terminal-%s-%d-%s.cast", task, rec.Number, rec.RecordingID), "application/x-asciicast"
	case models.RecordingFormatMedia:
		return fmt.Sprintf("media-%s-%d-%s.mkv", task, rec.Number, rec.RecordingID), "video/x-matroska"
	default:
		return fmt.Sprintf("desktop-%s-%s-%d-%s.guac", rec.Front, task, rec.Number, rec.RecordingID), "application/octet-stream"
	}
}
