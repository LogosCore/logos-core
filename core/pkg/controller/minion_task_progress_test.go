package controller

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

type stubProgressTaskRepo struct {
	repository.IMinionTaskRepository
	tasks map[uuid.UUID]*models.MinionTask
	parts map[uuid.UUID][]models.MinionTaskPart
}

func (s *stubProgressTaskRepo) Parts(_ context.Context, id uuid.UUID) ([]models.MinionTaskPart, error) {
	return s.parts[id], nil
}

func (s *stubProgressTaskRepo) FindByTaskID(_ context.Context, id uuid.UUID) (*models.MinionTask, error) {
	if t, ok := s.tasks[id]; ok {
		return t, nil
	}
	return nil, repository.ErrNotFound
}

type stubProgressFiles struct {
	byTask map[uuid.UUID][]models.MinionFile
	byID   map[uuid.UUID]*models.MinionFile
}

func (s *stubProgressFiles) FileByID(_ context.Context, id uuid.UUID) (*models.MinionFile, error) {
	if s.byID == nil {
		return nil, nil
	}
	return s.byID[id], nil
}

func (s *stubProgressFiles) Open(context.Context, uuid.UUID) (io.ReadCloser, *models.MinionFile, error) {
	return nil, nil, repository.ErrNotFound
}

func (s *stubProgressFiles) OpenThumb(context.Context, uuid.UUID) (io.ReadCloser, int64, *models.MinionFile, error) {
	return nil, 0, nil, repository.ErrNotFound
}

func (s *stubProgressFiles) ReadFrom(context.Context, uuid.UUID, int64, bool) io.ReadCloser {
	return io.NopCloser(strings.NewReader(""))
}

func (s *stubProgressFiles) PutTaskFile(context.Context, uuid.UUID, uuid.UUID, string, io.Reader) (*models.MinionFile, error) {
	return nil, nil
}

func (s *stubProgressFiles) FilesOfTask(_ context.Context, taskID uuid.UUID) ([]models.MinionFile, error) {
	return s.byTask[taskID], nil
}

type stubProgressOpRepo struct {
	repository.IOperationRepository
	ops map[uuid.UUID]models.Operation
}

func (s *stubProgressOpRepo) FindByID(_ context.Context, id uuid.UUID) (models.Operation, error) {
	if op, ok := s.ops[id]; ok {
		return op, nil
	}
	return models.Operation{}, repository.ErrNotFound
}

func TestDownloadProgress(t *testing.T) {
	gin.SetMode(gin.TestMode)
	opID := uuid.New()
	userID := uuid.New()
	massTaskID := uuid.New()
	otherTaskID := uuid.New()

	ctrl := NewMinionTaskController(
		&stubProgressTaskRepo{
			tasks: map[uuid.UUID]*models.MinionTask{
				massTaskID: {
					TaskID:      massTaskID,
					OperationID: opID,
					Command:     "mass_download",
					Result:      protocol.ResultMassFileDownload,
				},
				otherTaskID: {
					TaskID:      otherTaskID,
					OperationID: opID,
					Command:     "ls",
					Result:      protocol.ResultDirListing,
				},
			},
		},
		&stubProgressFiles{
			byTask: map[uuid.UUID][]models.MinionFile{
				massTaskID: {
					{Name: `C:\Docs\a.pdf`, State: models.MinionFileComplete},
					{Name: `C:\Docs\b.docx`, State: models.MinionFileReceiving},
					{Name: `progress.txt`, Kind: models.MinionFileKindTask, State: models.MinionFileComplete},
					{Name: `\\10.10.10.2\Finance\q1.xlsx`, State: models.MinionFileComplete},
					{Name: `C:\Docs\a.pdf`, State: models.MinionFileComplete},
				},
			},
		},
		&stubProgressOpRepo{
			ops: map[uuid.UUID]models.Operation{
				opID: {
					OperationID: opID,
					Members: []models.OperationMember{
						{UserID: userID, Role: models.OperationRoleViewer},
					},
				},
			},
		},
		zap.NewNop(),
	)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userID", userID.String())
		c.Next()
	})
	r.GET("/api/v1/minion-tasks/:id/progress.txt", ctrl.DownloadProgress)

	t.Run("streams completed downloaded paths deduped", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/minion-tasks/"+massTaskID.String()+"/progress.txt", nil)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
		}
		want := "C:\\Docs\\a.pdf\n\\\\10.10.10.2\\Finance\\q1.xlsx\n"
		if w.Body.String() != want {
			t.Fatalf("body = %q, want %q", w.Body.String(), want)
		}
		if disp := w.Header().Get("Content-Disposition"); !strings.Contains(disp, "-progress.txt") {
			t.Fatalf("Content-Disposition = %q", disp)
		}
	})

	t.Run("rejects non mass_file_download task", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/minion-tasks/"+otherTaskID.String()+"/progress.txt", nil)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", w.Code)
		}
	})
}

func TestDeletedTaskResultsAndFilesReturn410(t *testing.T) {
	gin.SetMode(gin.TestMode)
	opID := uuid.New()
	userID := uuid.New()
	deletedTaskID := uuid.New()
	deletedFileID := uuid.New()
	now := time.Now().UTC()

	ctrl := NewMinionTaskController(
		&stubProgressTaskRepo{
			tasks: map[uuid.UUID]*models.MinionTask{
				deletedTaskID: {
					TaskID:          deletedTaskID,
					OperationID:     opID,
					Command:         "shell",
					Result:          protocol.ResultMassFileDownload,
					ResultDeletedAt: &now,
				},
			},
		},
		&stubProgressFiles{
			byID: map[uuid.UUID]*models.MinionFile{
				deletedFileID: {
					FileID:      deletedFileID,
					OperationID: opID,
					Name:        "secret.txt",
					State:       models.MinionFileDeleted,
					DeletedAt:   &now,
				},
			},
		},
		&stubProgressOpRepo{
			ops: map[uuid.UUID]models.Operation{
				opID: {
					OperationID: opID,
					Members:     []models.OperationMember{{UserID: userID, Role: models.OperationRoleViewer}},
				},
			},
		},
		zap.NewNop(),
	)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userID", userID.String())
		c.Next()
	})
	r.GET("/api/v1/minion-tasks/:id/output", ctrl.DownloadOutput)
	r.GET("/api/v1/minion-tasks/:id/data", ctrl.DownloadData)
	r.GET("/api/v1/minion-tasks/:id/progress.txt", ctrl.DownloadProgress)
	r.GET("/api/v1/minion-files/:id", ctrl.DownloadFile)

	for _, path := range []string{
		"/api/v1/minion-tasks/" + deletedTaskID.String() + "/output",
		"/api/v1/minion-tasks/" + deletedTaskID.String() + "/data",
		"/api/v1/minion-tasks/" + deletedTaskID.String() + "/progress.txt",
		"/api/v1/minion-files/" + deletedFileID.String(),
	} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusGone {
			t.Fatalf("GET %s: status = %d, want 410 Gone (body=%s)", path, w.Code, w.Body.String())
		}
	}
}

func TestDownloadTableCSVAndTSV(t *testing.T) {
	gin.SetMode(gin.TestMode)
	opID := uuid.New()
	userID := uuid.New()
	taskID := uuid.New()

	rawTable, err := protocol.ResultData(protocol.Table{
		Columns: []protocol.TableColumn{
			{Key: "name", Label: "Name", Type: protocol.FieldString},
			{Key: "port", Label: "Port", Type: protocol.FieldInt},
		},
		Rows: [][]any{
			{"eth0", uint64(443)},
			{"=cmd", uint64(80)},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	ctrl := NewMinionTaskController(
		&stubProgressTaskRepo{
			tasks: map[uuid.UUID]*models.MinionTask{
				taskID: {
					TaskID:      taskID,
					OperationID: opID,
					Command:     "ifaces",
					Result:      protocol.ResultTable,
				},
			},
			parts: map[uuid.UUID][]models.MinionTaskPart{
				taskID: {{Seq: 0, DataCBOR: rawTable}},
			},
		},
		&stubProgressFiles{},
		&stubProgressOpRepo{
			ops: map[uuid.UUID]models.Operation{
				opID: {
					OperationID: opID,
					Members:     []models.OperationMember{{UserID: userID, Role: models.OperationRoleViewer}},
				},
			},
		},
		zap.NewNop(),
	)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userID", userID.String())
		c.Next()
	})
	r.GET("/api/v1/minion-tasks/:id/table.csv", ctrl.DownloadTable)
	r.GET("/api/v1/minion-tasks/:id/table.tsv", ctrl.DownloadTable)

	wCSV := httptest.NewRecorder()
	r.ServeHTTP(wCSV, httptest.NewRequest(http.MethodGet, "/api/v1/minion-tasks/"+taskID.String()+"/table.csv", nil))
	if wCSV.Code != http.StatusOK || !strings.HasPrefix(wCSV.Header().Get("Content-Type"), "text/csv") {
		t.Fatalf("CSV: code=%d ct=%q body=%q", wCSV.Code, wCSV.Header().Get("Content-Type"), wCSV.Body.String())
	}
	if want := "Name,Port\neth0,443\n'=cmd,80\n"; wCSV.Body.String() != want {
		t.Fatalf("CSV body = %q, want %q", wCSV.Body.String(), want)
	}

	wTSV := httptest.NewRecorder()
	r.ServeHTTP(wTSV, httptest.NewRequest(http.MethodGet, "/api/v1/minion-tasks/"+taskID.String()+"/table.tsv", nil))
	if wTSV.Code != http.StatusOK || !strings.HasPrefix(wTSV.Header().Get("Content-Type"), "text/tab-separated-values") {
		t.Fatalf("TSV: code=%d ct=%q body=%q", wTSV.Code, wTSV.Header().Get("Content-Type"), wTSV.Body.String())
	}
	if !strings.Contains(wTSV.Header().Get("Content-Disposition"), ".tsv") {
		t.Fatalf("TSV Content-Disposition = %q", wTSV.Header().Get("Content-Disposition"))
	}
	if want := "Name\tPort\neth0\t443\n'=cmd\t80\n"; wTSV.Body.String() != want {
		t.Fatalf("TSV body = %q, want %q", wTSV.Body.String(), want)
	}
}
