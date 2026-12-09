package mcp

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/resolver"
	"github.com/logoscore/logos-core/core/pkg/wiki"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// fileStore fakes minionfiles.Service: files and their bytes.
type fileStore struct {
	files  map[uuid.UUID]*models.MinionFile
	bytes  map[uuid.UUID][]byte
	thumbs map[uuid.UUID][]byte
	kept   []string
}

func (f *fileStore) FileByID(_ context.Context, id uuid.UUID) (*models.MinionFile, error) {
	return f.files[id], nil
}

func (f *fileStore) ReadFrom(_ context.Context, id uuid.UUID, off int64, _ bool) io.ReadCloser {
	b := f.bytes[id]
	end := min(int64(len(b)), f.files[id].Received)
	return io.NopCloser(bytes.NewReader(b[min(off, end):end]))
}

func (f *fileStore) OpenThumb(_ context.Context, id uuid.UUID) (io.ReadCloser, int64, *models.MinionFile, error) {
	return io.NopCloser(bytes.NewReader(f.thumbs[id])), int64(len(f.thumbs[id])), f.files[id], nil
}

func (f *fileStore) PutTaskFile(_ context.Context, op, _ uuid.UUID, name string, body io.Reader) (*models.MinionFile, error) {
	b, _ := io.ReadAll(body)
	f.kept = append(f.kept, name+":"+string(b))
	return &models.MinionFile{FileID: uuid.New(), OperationID: op, Name: name, Total: int64(len(b)), Kind: models.MinionFileKindTask}, nil
}

// stringsTasks answers the strings view and the files list.
type stringsTasks struct {
	resolver.IMinionTaskResolver
	search *string
	kind   string
}

func (st *stringsTasks) MinionFileStrings(_ context.Context, _ string, _, _, _ *int, _, search *string) (*model.MinionFileStringPage, error) {
	st.search = search
	next := "120"
	return &model.MinionFileStringPage{Nodes: []*model.MinionFileString{{Offset: 64, Text: "password=hunter2"}},
		PageInfo: &pagination.PageInfo{HasNextPage: true, EndCursor: &next}}, nil
}

func (st *stringsTasks) MinionFiles(_ context.Context, _, kind string, _ *int, _ *string) (*model.MinionFilePage, error) {
	st.kind = kind
	w, h := 1920, 1080
	return &model.MinionFilePage{Nodes: []*model.MinionFile{{ID: "f1", Name: "screen-1.png", Kind: strPtr("screenshot"), Size: 9,
		State: "COMPLETE", Width: &w, Height: &h}}, PageInfo: &pagination.PageInfo{}}, nil
}

type onePage struct {
	resolver.IWikiDocumentResolver
	doc models.WikiDocument
}

func (o onePage) WikiDocument(context.Context, string) (*models.WikiDocument, error) {
	return &o.doc, nil
}

type ingested struct{ name, body string }

type fakeIngest struct{ got []ingested }

func (f *fakeIngest) IngestFile(_ context.Context, _ *models.WikiDocument, _ uuid.UUID, body io.Reader, name, _ string) (*models.WikiFile, *wiki.IngestError) {
	b, _ := io.ReadAll(body)
	f.got = append(f.got, ingested{name, string(b)})
	return &models.WikiFile{FileID: uuid.New(), Filename: name, SizeBytes: int64(len(b))}, nil
}

type fileWorld struct {
	s     *Server
	store *fileStore
	tasks *stringsTasks
	ctx   context.Context
	op    uuid.UUID
}

func newFileWorld(t *testing.T, commands bool) *fileWorld {
	t.Helper()
	s, sw, _, _ := newSessWorld(t, models.OperationRoleOperator)
	op := uuid.MustParse(sw.opID)
	store := &fileStore{files: map[uuid.UUID]*models.MinionFile{}, bytes: map[uuid.UUID][]byte{}, thumbs: map[uuid.UUID][]byte{}}
	tasks := &stringsTasks{}
	s.deps.MinionFiles, s.deps.MinionTasks = store, tasks
	ctx := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: memberOf(t, s, sw),
		Agent: &gqlctx.AgentInfo{MaxRole: models.OperationRoleOperator, AllowWrites: true, AllowCommands: commands}})
	return &fileWorld{s: s, store: store, tasks: tasks, ctx: ctx, op: op}
}

func (w *fileWorld) add(name, contentType string, body []byte, with ...func(*models.MinionFile)) uuid.UUID {
	f := &models.MinionFile{FileID: uuid.New(), OperationID: w.op, Name: name, ContentType: contentType, Total: int64(len(body)),
		Received: int64(len(body)), State: models.MinionFileComplete}
	for _, fn := range with {
		fn(f)
	}
	w.store.files[f.FileID], w.store.bytes[f.FileID] = f, body
	return f.FileID
}

// Auto reads text as text, in windows, and finds lines; a binary by its
// strings; hex dumps a range.
func TestReadMinionFileText(t *testing.T) {
	w := newFileWorld(t, false)
	var body strings.Builder
	for i := 1; i <= 3000; i++ {
		body.WriteString("setting value\n")
		if i == 2500 {
			body.WriteString("DB_PASSWORD=hunter2\n")
		}
	}
	id := w.add(`C:\inetpub\web.config`, "", []byte(body.String()))
	res, err := handleReadMinionFile(w.ctx, w.s, readMinionFileArgs{FileID: id.String()})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	if !strings.Contains(got, `"from":0,"to":16384`) || !strings.Contains(got, `"nextFrom":16384`) {
		t.Fatalf("%.300s", got)
	}
	res, _ = handleReadMinionFile(w.ctx, w.s, readMinionFileArgs{FileID: id.String(), As: "text", Search: "password"})
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"text":"2501: DB_PASSWORD=hunter2"`) {
		t.Fatalf("%.300s", got)
	}
	bin := w.add("/tmp/a.out", "application/octet-stream", []byte{0x7f, 'E', 'L', 'F', 0, 1, 2})
	res, err = handleReadMinionFile(w.ctx, w.s, readMinionFileArgs{FileID: bin.String(), Search: "pass"})
	if err != nil || !strings.Contains(mustJSON(t, res.Payload), `"strings":["00000040 password=hunter2"],"nextCursor":"120"`) ||
		w.tasks.search == nil || *w.tasks.search != "pass" {
		t.Fatalf("strings: %v %v", err, res.Payload)
	}
	res, _ = handleReadMinionFile(w.ctx, w.s, readMinionFileArgs{FileID: bin.String(), As: "hex"})
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `00000000  7f 45 4c 46 00 01 02`) || !strings.Contains(got, `.ELF...`) {
		t.Fatalf("%s", got)
	}
}

// A screenshot shows as an image the model looks at: its thumbnail, or the
// whole on asking; a file of an operation the key cannot see is not found.
func TestReadMinionFileImage(t *testing.T) {
	w := newFileWorld(t, false)
	id := w.add("screen-1.png", "image/png", []byte("PNGBYTES"), func(f *models.MinionFile) { f.Thumb, f.Width, f.Height = true, 1920, 1080 })
	w.store.thumbs[id] = []byte("JPEGTHUMB")
	res, err := handleReadMinionFile(w.ctx, w.s, readMinionFileArgs{FileID: id.String()})
	if err != nil || len(res.Content) != 2 {
		t.Fatalf("%v %+v", err, res)
	}
	if img, ok := res.Content[1].(*mcp.ImageContent); !ok || string(img.Data) != "JPEGTHUMB" || img.MIMEType != "image/jpeg" {
		t.Fatalf("%+v", res.Content[1])
	}
	res, _ = handleReadMinionFile(w.ctx, w.s, readMinionFileArgs{FileID: id.String(), Full: true})
	if img := res.Content[1].(*mcp.ImageContent); string(img.Data) != "PNGBYTES" || img.MIMEType != "image/png" {
		t.Fatalf("%+v", img)
	}
	other := w.add("x.txt", "text/plain", []byte("x"), func(f *models.MinionFile) { f.OperationID = uuid.New() })
	if _, err := handleReadMinionFile(w.ctx, w.s, readMinionFileArgs{FileID: other.String()}); err == nil || err.Error() != "file not found" {
		t.Fatalf("another operation's: %v", err)
	}
	coming := w.add("big.bin", "", []byte("abcdef"), func(f *models.MinionFile) { f.State, f.Received = models.MinionFileReceiving, 3 })
	res, _ = handleReadMinionFile(w.ctx, w.s, readMinionFileArgs{FileID: coming.String(), As: "text"})
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"text":"abc"`) || !strings.Contains(got, "3 of its 6 bytes have come") {
		t.Fatalf("%s", got)
	}
}

func TestFindMinionFiles(t *testing.T) {
	w := newFileWorld(t, false)
	res, err := handleFindMinionFiles(w.ctx, w.s, findMinionFilesArgs{OperationID: w.op.String()})
	if err != nil || w.tasks.kind != "screenshot" || !strings.Contains(mustJSON(t, res.Payload), `"width":1920,"height":1080`) {
		t.Fatalf("%v %v", err, res.Payload)
	}
	if _, err := handleFindMinionFiles(w.ctx, w.s, findMinionFilesArgs{OperationID: w.op.String(), Kind: "download"}); err == nil || !isRefusal(err) {
		t.Fatalf("a kind not listed: %v", err)
	}
}

// A minion file goes onto a page as the browser's upload would, named as on
// its host without its path.
func TestAttachMinionFile(t *testing.T) {
	w := newFileWorld(t, false)
	ingest := &fakeIngest{}
	w.s.deps.Files = ingest
	w.s.deps.WikiDocs = onePage{doc: models.WikiDocument{DocumentID: uuid.New(), OperationID: w.op, Title: "FS01"}}
	id := w.add(`C:\inetpub\web.config`, "application/xml", []byte("<config/>"))
	res, err := handleAttachMinionFile(w.ctx, w.s, attachMinionFileArgs{FileID: id.String(), DocumentID: uuid.NewString(), Place: "none"})
	if err != nil || len(ingest.got) != 1 || ingest.got[0] != (ingested{"web.config", "<config/>"}) {
		t.Fatalf("%v %+v", err, ingest.got)
	}
	_ = res
	coming := w.add("x.bin", "", []byte("ab"), func(f *models.MinionFile) { f.State = models.MinionFileReceiving })
	if _, err := handleAttachMinionFile(w.ctx, w.s, attachMinionFileArgs{FileID: coming.String(), DocumentID: uuid.NewString()}); err == nil || !isRefusal(err) {
		t.Fatalf("a file still coming: %v", err)
	}
}

// A task file keeps text for a command's file param; the tool is a command
// tool, refused to a key that may not run commands.
func TestCreateTaskFile(t *testing.T) {
	w := newFileWorld(t, true)
	res, err := handleCreateTaskFile(w.ctx, w.s, createTaskFileArgs{OperationID: w.op.String(), Name: "enum.ps1", Content: "Get-Process"})
	if err != nil || len(w.store.kept) != 1 || w.store.kept[0] != "enum.ps1:Get-Process" || !strings.Contains(mustJSON(t, res.Payload), "upload_file") {
		t.Fatalf("%v %v", err, w.store.kept)
	}
	if _, err := handleCreateTaskFile(w.ctx, w.s, createTaskFileArgs{OperationID: w.op.String(), Name: "x.txt"}); err == nil || !isRefusal(err) {
		t.Fatalf("empty: %v", err)
	}
	noCommands := newFileWorld(t, false)
	if err := requireCommands(noCommands.ctx); err == nil {
		t.Fatal("a key without commands")
	}
}
