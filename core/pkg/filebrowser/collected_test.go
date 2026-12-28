package filebrowser

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"go.uber.org/zap"
)

type fakeDownloadedEntriesRepo struct {
	repository.IFsEntryRepository
	byMachine map[string][]models.FsEntry
	all       []models.FsEntry
}

func (f *fakeDownloadedEntriesRepo) Downloaded(_ context.Context, _ uuid.UUID, machine string) ([]models.FsEntry, error) {
	return f.byMachine[machine], nil
}

func (f *fakeDownloadedEntriesRepo) DownloadedForMachineTree(_ context.Context, _ uuid.UUID, machine string) ([]models.FsEntry, error) {
	var out []models.FsEntry
	for m, list := range f.byMachine {
		base, _ := BaseMachine(m)
		if base == machine {
			out = append(out, list...)
		}
	}
	return out, nil
}

func (f *fakeDownloadedEntriesRepo) DownloadedInOperation(_ context.Context, _ uuid.UUID) ([]models.FsEntry, error) {
	return f.all, nil
}

type fakeBatchFiles struct {
	byID map[uuid.UUID]models.MinionFile
}

func (f *fakeBatchFiles) File(_ context.Context, _ uuid.UUID) (*models.MinionFile, error) {
	return nil, nil
}

func (f *fakeBatchFiles) FilesByIDs(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]models.MinionFile, error) {
	out := make(map[uuid.UUID]models.MinionFile, len(ids))
	for _, id := range ids {
		if mf, ok := f.byID[id]; ok {
			out[id] = mf
		}
	}
	return out, nil
}

func TestExportPathAndSubtreeRelPath(t *testing.T) {
	cases := []struct {
		host string
		sep  string
		want string
		ok   bool
	}{
		{"/etc/ssh/sshd_config", "/", "etc/ssh/sshd_config", true},
		{`C:\Users\alice\loot.kdbx`, `\`, "C/Users/alice/loot.kdbx", true},
		{`c:/users/alice/notes.txt`, `\`, "C/users/alice/notes.txt", true},
		{`\\filesrv\share\policies.xml`, `\`, "UNC/filesrv/share/policies.xml", true},
		{`\\filesrv`, `\`, "", false},
		{`\\filesrv\share`, `\`, "", false},
		{"/", "/", "", false},
		{`C:\`, `\`, "", false},
		{"relative/file.txt", "/", "", false},
		{"/etc/../shadow", "/", "", false},
	}
	for _, tc := range cases {
		got, ok := ExportPath(tc.host, tc.sep)
		if ok != tc.ok || got != tc.want {
			t.Errorf("ExportPath(%q, %q) = (%q, %v), want (%q, %v)", tc.host, tc.sep, got, ok, tc.want, tc.ok)
		}
	}

	unixEntry := entryAt("/etc/ssh/sshd_config", "/")
	if rel, ok := SubtreeRelPath(unixEntry, "/etc"); !ok || rel != "ssh/sshd_config" {
		t.Errorf("SubtreeRelPath(/etc) = (%q, %v), want (ssh/sshd_config, true)", rel, ok)
	}
	if rel, ok := SubtreeRelPath(unixEntry, "/"); !ok || rel != "etc/ssh/sshd_config" {
		t.Errorf("SubtreeRelPath(/) = (%q, %v), want (etc/ssh/sshd_config, true)", rel, ok)
	}
	if _, ok := SubtreeRelPath(entryAt("/etc2/foo", "/"), "/etc"); ok {
		t.Errorf("SubtreeRelPath(/etc2/foo, /etc) matched sibling prefix")
	}

	winEntry := entryAt(`C:\Users\Alice\Desktop\loot.kdbx`, `\`)
	if rel, ok := SubtreeRelPath(winEntry, `c:\users\alice`); !ok || rel != "Desktop/loot.kdbx" {
		t.Errorf("SubtreeRelPath(c:\\users\\alice) = (%q, %v), want (Desktop/loot.kdbx, true)", rel, ok)
	}
	if rel, ok := SubtreeRelPath(winEntry, `C:\`); !ok || rel != "Users/Alice/Desktop/loot.kdbx" {
		t.Errorf("SubtreeRelPath(C:\\) = (%q, %v), want (Users/Alice/Desktop/loot.kdbx, true)", rel, ok)
	}

	smbEntry := entryAt(`\\filesrv\Finance\Q4\budget.xlsx`, `\`)
	if rel, ok := SubtreeRelPath(smbEntry, `\\filesrv\Finance`); !ok || rel != "Q4/budget.xlsx" {
		t.Errorf("SubtreeRelPath(\\\\filesrv\\Finance) = (%q, %v), want (Q4/budget.xlsx, true)", rel, ok)
	}
	if rel, ok := SubtreeRelPath(smbEntry, `\\FILESRV`); !ok || rel != "Finance/Q4/budget.xlsx" {
		t.Errorf("SubtreeRelPath(\\\\FILESRV) = (%q, %v), want (Finance/Q4/budget.xlsx, true)", rel, ok)
	}
}

func TestMachineDAVName(t *testing.T) {
	if got := MachineDAVName("smbios-uuid:4c4c4544-0042-1010-8048-b7c04f4d3132"); got != "smbios-uuid_4c4c4544-0042-1010-8048-b7c04f4d3132" {
		t.Errorf("MachineDAVName = %q", got)
	}
	if got := MachineDAVName("session:11111111-2222-3333-4444-555555555555"); got != "session_11111111-2222-3333-4444-555555555555" {
		t.Errorf("MachineDAVName(session) = %q", got)
	}
}

func TestCollectedTreeNewestCompleteAndDeletedKept(t *testing.T) {
	ctx := context.Background()
	op := uuid.New()
	m1 := "win-machine-guid:aaaa-bbbb"
	m2 := "linux-machine-id:cccc-dddd"

	fOld := uuid.New()
	fNew := uuid.New()
	fJoining := uuid.New()
	fGone := uuid.New()
	fLinux := uuid.New()

	t1 := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	t3 := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	goneAt := time.Date(2026, 12, 19, 13, 0, 0, 0, time.UTC)
	hostMod := int64(1797500000)

	e1 := entryAt(`C:\Users\Alice\secret.txt`, `\`)
	e1.Machine = m1
	e1.Modified = &hostMod
	e1.Downloaded = []models.FsTransfer{
		{TaskID: uuid.New(), FileID: &fOld, Size: 10, At: t1},
		{TaskID: uuid.New(), FileID: &fNew, Size: 20, At: t2},
		{TaskID: uuid.New(), FileID: &fJoining, Size: 30, At: t3}, // joining: ignored in favor of fNew
	}

	e2 := entryAt(`c:\users\alice\deleted.kdbx`, `\`)
	e2.Machine = m1
	e2.GoneAt = &goneAt
	e2.GoneHow = models.FsGoneDeleted
	e2.Downloaded = []models.FsTransfer{
		{TaskID: uuid.New(), FileID: &fGone, Size: 99, At: t2},
	}

	e3 := entryAt("/etc/passwd", "/")
	e3.Machine = m2
	e3.Downloaded = []models.FsTransfer{
		{TaskID: uuid.New(), FileID: &fLinux, Size: 42, At: t1},
	}

	repo := &fakeDownloadedEntriesRepo{
		byMachine: map[string][]models.FsEntry{
			m1: {e1, e2},
			m2: {e3},
		},
		all: []models.FsEntry{e1, e2, e3},
	}
	files := &fakeBatchFiles{
		byID: map[uuid.UUID]models.MinionFile{
			fOld:     {FileID: fOld, OperationID: op, Total: 10, State: models.MinionFileComplete, SHA256: []byte{1}},
			fNew:     {FileID: fNew, OperationID: op, Total: 20, State: models.MinionFileComplete, SHA256: []byte{2}, ContentType: "text/plain"},
			fJoining: {FileID: fJoining, OperationID: op, Total: 30, State: models.MinionFileJoining},
			fGone:    {FileID: fGone, OperationID: op, Total: 99, State: models.MinionFileComplete, SHA256: []byte{3}},
			fLinux:   {FileID: fLinux, OperationID: op, Total: 42, State: models.MinionFileComplete, SHA256: []byte{4}},
		},
	}
	svc := NewService(repo, nil, nil, nil, files, nil, zap.NewNop())

	tree, err := svc.CollectedTreeForMachine(ctx, op, m1)
	if err != nil {
		t.Fatalf("CollectedTreeForMachine: %v", err)
	}
	// Windows case-folded folders merge into one Alice folder with 2 children.
	alice := tree.Lookup("C/Users/Alice")
	if alice == nil || !alice.IsDir || len(alice.Children) != 2 {
		t.Fatalf("Lookup(C/Users/Alice) = %+v, want dir with 2 children", alice)
	}
	// Case-insensitive lookup works on Windows paths too.
	if tree.Lookup("c/users/alice/deleted.kdbx") == nil {
		t.Fatalf("expected case-insensitive lookup on Windows node to resolve deleted.kdbx")
	}
	secret := tree.Lookup("C/Users/Alice/secret.txt")
	if secret == nil || secret.File == nil || secret.File.FileID != fNew || secret.File.Size != 20 {
		t.Fatalf("expected newest complete download fNew, got %+v", secret)
	}
	if secret.ModTime.Unix() != hostMod {
		t.Errorf("ModTime = %v, want host modified %d", secret.ModTime.Unix(), hostMod)
	}

	opTree, err := svc.CollectedTreeForOperation(ctx, op)
	if err != nil {
		t.Fatalf("CollectedTreeForOperation: %v", err)
	}
	if len(opTree.Children) != 2 {
		t.Fatalf("operation root children = %d, want 2 machines", len(opTree.Children))
	}
	if opTree.Lookup("linux-machine-id_cccc-dddd/etc/passwd") == nil {
		t.Errorf("expected linux machine file in operation tree")
	}
	if opTree.Lookup("win-machine-guid_aaaa-bbbb/C/Users/Alice/deleted.kdbx") == nil {
		t.Errorf("expected windows deleted-on-host file in operation tree")
	}
}

func TestCollectedTreeMachineScopedSMBNoCollision(t *testing.T) {
	ctx := context.Background()
	op := uuid.New()
	m1 := "ws01-guid"
	m2 := "jump02-guid"
	f1 := uuid.New()
	f2 := uuid.New()
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)

	e1 := entryAt(`\\10.10.10.2\Finance\budget.txt`, `\`)
	e1.Machine = SMBSnapshotKey(m1, "10.10.10.2")
	e1.Downloaded = []models.FsTransfer{{TaskID: uuid.New(), FileID: &f1, Size: 12, At: now}}

	e2 := entryAt(`\\10.10.10.2\Backups\manifest.log`, `\`)
	e2.Machine = SMBSnapshotKey(m2, "10.10.10.2")
	e2.Downloaded = []models.FsTransfer{{TaskID: uuid.New(), FileID: &f2, Size: 24, At: now}}

	repo := &fakeDownloadedEntriesRepo{
		byMachine: map[string][]models.FsEntry{
			e1.Machine: {e1},
			e2.Machine: {e2},
		},
		all: []models.FsEntry{e1, e2},
	}
	files := &fakeBatchFiles{
		byID: map[uuid.UUID]models.MinionFile{
			f1: {FileID: f1, OperationID: op, Total: 12, State: models.MinionFileComplete, SHA256: []byte{1}},
			f2: {FileID: f2, OperationID: op, Total: 24, State: models.MinionFileComplete, SHA256: []byte{2}},
		},
	}
	svc := NewService(repo, nil, nil, nil, files, nil, zap.NewNop())

	m1Tree, err := svc.CollectedTreeForMachine(ctx, op, m1)
	if err != nil {
		t.Fatalf("CollectedTreeForMachine: %v", err)
	}
	if m1Tree.Lookup("UNC/10.10.10.2/Finance/budget.txt") == nil {
		t.Fatalf("expected machine 1 SMB download in machine WebDAV tree")
	}
	if m1Tree.Lookup("UNC/10.10.10.2/Backups/manifest.log") != nil {
		t.Fatalf("machine 2 SMB download leaked into machine 1 tree")
	}

	opTree, err := svc.CollectedTreeForOperation(ctx, op)
	if err != nil {
		t.Fatalf("CollectedTreeForOperation: %v", err)
	}
	if opTree.Lookup("ws01-guid/UNC/10.10.10.2/Finance/budget.txt") == nil {
		t.Errorf("expected ws01 SMB file in operation WebDAV tree")
	}
	if opTree.Lookup("jump02-guid/UNC/10.10.10.2/Backups/manifest.log") == nil {
		t.Errorf("expected jump02 SMB file in operation WebDAV tree")
	}
}
