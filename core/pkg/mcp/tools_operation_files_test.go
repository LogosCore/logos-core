package mcp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/middleware"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/operationfiles"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/resolver"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.uber.org/zap"
)

// keptWorld fakes the operation file resolver and the byte side of the
// operation's kept files over one state: an operation's two groups, their
// files (with their bytes), strategies of the first, two channels and the
// first group's records; and what its changes were asked for.
type keptWorld struct {
	resolver.IOperationFileResolver
	opID       uuid.UUID
	groups     []models.OperationFileGroup
	files      []models.OperationFile
	bytes      map[uuid.UUID][]byte
	strategies []models.DistributionStrategy
	records    []models.DistributionRecord
	channels   []*model.DistributionChannel
	maxSize    int64
	at         time.Time

	calls []string
	// got is the last input a change was given; gotFilter the records list's.
	got       any
	gotFilter repository.DistributionRecordFilter
	// err is what every change fails with; putErr what an upload does.
	err, putErr error
	target      *operationfiles.Target
	actor       *models.ModuleActor
}

// keptID is a fixed id for a name, so a test's expectations can name it.
func keptID(name string) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte("file-world:"+name))
}

func inputRefused(msg string) error {
	return &gqlerror.Error{Message: msg, Extensions: map[string]any{"code": apierr.CodeBadInput}}
}

func notFoundErr(msg string) error {
	return &gqlerror.Error{Message: msg, Extensions: map[string]any{"code": apierr.CodeNotFound}}
}

func newKeptWorldState(owner uuid.UUID) *keptWorld {
	at := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	alice := models.ModuleActor{Type: "user", ID: owner.String(), Name: "alice"}
	w := &keptWorld{opID: uuid.New(), bytes: map[uuid.UUID][]byte{}, maxSize: 2 << 30, at: at,
		channels: []*model.DistributionChannel{
			{Instance: "http-1", ModuleName: "http", Status: models.ModuleStatusRegistered, Summary: []string{"path"},
				Fields: []*model.ModuleField{{Key: "path", Type: "string", Label: "Path", Required: true, Description: strPtr("Where the file is served")},
					{Key: "save_as", Type: "string", Label: "Saved as"}}},
			{Instance: "http-2", ModuleName: "http", Status: models.ModuleStatusDead},
		}}
	group := func(id, name string, minute int) models.OperationFileGroup {
		g := models.OperationFileGroup{GroupID: keptID(id), OperationID: w.opID, Name: name, CreatedBy: alice}
		g.CreateAt, g.UpdateAt = at.Add(time.Duration(minute)*time.Minute), at.Add(time.Duration(minute)*time.Minute)
		w.groups = append(w.groups, g)
		return g
	}
	file := func(g models.OperationFileGroup, id, name, contentType string, raw string) models.OperationFile {
		sum := sha256.Sum256([]byte(raw))
		f := models.OperationFile{FileID: keptID(id), OperationID: w.opID, GroupID: g.GroupID, Name: name, Size: int64(len(raw)),
			SHA256: hex.EncodeToString(sum[:]), ContentType: contentType, UploadedBy: alice}
		f.CreateAt = g.CreateAt
		w.files = append(w.files, f)
		w.bytes[f.FileID] = []byte(raw)
		return f
	}
	g1 := group("g1", "tools", 0)
	f1 := file(g1, "f1", "implant.exe", "application/vnd.microsoft.portable-executable", "MZ\x00\x90\x01\x00payload")
	file(g1, "f2", "notes.txt", "text/plain", "line one\nFirefox was here\nline three\n")
	f3 := file(g1, "f3", "logo.png", "image/png", "png-bytes")
	g2 := group("g2", "loot", 1)
	file(g2, "f4", "hashes.txt", "text/plain", "hashes")
	w.recount()

	// Three strategies of tools: one serving, one turned off naming a dead
	// instance, one of the picture alone.
	s := func(id string, minute int, d *models.DistributionStrategy) *models.DistributionStrategy {
		d.StrategyID, d.OperationID, d.GroupID, d.CreatedBy = keptID(id), w.opID, g1.GroupID, alice
		d.CreateAt, d.UpdateAt = at.Add(time.Minute*time.Duration(minute)), at.Add(time.Minute*time.Duration(minute))
		w.strategies = append(w.strategies, *d)
		return &w.strategies[len(w.strategies)-1]
	}
	s("s1", 2, &models.DistributionStrategy{Files: []models.StrategyFile{{FileID: f1.FileID, Grants: 3}, {FileID: keptID("gone")}},
		Rolling: models.RollingInTurn, Granted: 3, Channel: "http-1", Params: models.JSONMap{"path": "/updates/setup.exe"},
		AvailableDownloads: 2, Active: true})
	s("s2", 3, &models.DistributionStrategy{Files: []models.StrategyFile{{FileID: keptID("f2")}}, Rolling: models.RollingInTurn, Channel: "http-2",
		Rules: []models.DistributionRule{{Path: "headers.user-agent", Op: models.RuleContains, Value: "curl"}}, RulesMatch: models.RulesMatchAll})
	s("s3", 4, &models.DistributionStrategy{Files: []models.StrategyFile{{FileID: f3.FileID}}, Rolling: models.RollingSequential, PerFile: 2, Channel: "http-1"})

	left := int64(1)
	r1 := models.DistributionRecord{RecordID: keptID("r1"), OperationID: w.opID, GroupID: g1.GroupID, FileID: f1.FileID, FileName: "implant.exe",
		StrategyID: keptID("s1"), Channel: "http-1", ChannelKind: "http", Address: "203.0.113.7", Outcome: models.DistributionGranted, DownloadsLeft: &left,
		Details: models.JSONMap{"method": "GET", "path": "/updates/setup.exe", "headers": map[string]any{"user-agent": "curl/8.5.0"}}}
	r1.CreateAt = at
	r2 := models.DistributionRecord{RecordID: keptID("r2"), OperationID: w.opID, GroupID: g1.GroupID, FileID: f1.FileID, FileName: "implant.exe",
		StrategyID: keptID("s1"), Channel: "http-1", ChannelKind: "http", Outcome: models.DistributionRefused, Reason: models.RefusedUsedUp}
	r2.CreateAt = at.Add(time.Minute)
	w.records = []models.DistributionRecord{r1, r2}
	return w
}

// idOrNone reads an id argument: one that is none reads as no record, so a
// bad id is a "not found" refusal, as the resolver's is.
func idOrNone(id string) uuid.UUID {
	parsed, _ := uuid.Parse(id)
	return parsed
}

// gqlActor is who made a record, as the resolver maps it.
func gqlActor(a *models.ModuleActor) *model.ModuleActor {
	return &model.ModuleActor{Type: a.Type, ID: a.ID, Name: &a.Name}
}

func (w *keptWorld) group(id uuid.UUID) *models.OperationFileGroup {
	for i := range w.groups {
		if w.groups[i].GroupID == id {
			return &w.groups[i]
		}
	}
	return nil
}

func (w *keptWorld) file(id uuid.UUID) *models.OperationFile {
	for i := range w.files {
		if w.files[i].FileID == id {
			return &w.files[i]
		}
	}
	return nil
}

// recount sets each group's files and size from its files.
func (w *keptWorld) recount() {
	for i := range w.groups {
		g := &w.groups[i]
		g.Files, g.Size = 0, 0
		for _, f := range w.files {
			if f.GroupID == g.GroupID {
				g.Files++
				g.Size += f.Size
			}
		}
	}
}

func (w *keptWorld) gqlGroup(g *models.OperationFileGroup) *model.OperationFileGroup {
	out := &model.OperationFileGroup{ID: g.GroupID.String(), OperationID: g.OperationID.String(), Name: g.Name, Files: int(g.Files), Size: int(g.Size),
		CreatedBy: gqlActor(&g.CreatedBy), CreatedAt: formatTime(g.CreateAt), UpdatedAt: formatTime(g.UpdateAt)}
	if g.Files == 1 {
		for i := range w.files {
			if w.files[i].GroupID == g.GroupID {
				out.SoleFile = w.gqlFile(&w.files[i])
			}
		}
	}
	return out
}

func (w *keptWorld) gqlFile(f *models.OperationFile) *model.OperationFile {
	return &model.OperationFile{ID: f.FileID.String(), OperationID: f.OperationID.String(), GroupID: f.GroupID.String(), Name: f.Name, Size: int(f.Size),
		Sha256: f.SHA256, ContentType: f.ContentType, UploadedBy: gqlActor(&f.UploadedBy), CreatedAt: formatTime(f.CreateAt)}
}

func (w *keptWorld) gqlStrategy(d *models.DistributionStrategy) *model.DistributionStrategy {
	out := &model.DistributionStrategy{ID: d.StrategyID.String(), GroupID: d.GroupID.String(), OperationID: d.OperationID.String(),
		Rolling: model.DistributionRolling(d.Rolling), Granted: int(d.Granted), RulesMatch: model.DistributionRulesMatchAll, Channel: d.Channel,
		Params: map[string]any(d.Params), AvailableDownloads: int(d.AvailableDownloads), Active: d.Active,
		State: model.DistributionStrategyState(d.StateAt(time.Now())), CreatedBy: gqlActor(&d.CreatedBy), CreatedAt: formatTime(d.CreateAt), UpdatedAt: formatTime(d.UpdateAt),
		Problems: []*model.DistributionStrategyProblem{}}
	if d.Rolling == models.RollingSequential {
		out.PerFile = ptr(int(d.PerFile))
	}
	if d.ActiveUntil != nil {
		out.ActiveUntil = ptr(formatTime(*d.ActiveUntil))
	}
	for _, sf := range d.Files {
		v := &model.DistributionStrategyFile{FileID: sf.FileID.String(), Grants: int(sf.Grants)}
		if f := w.file(sf.FileID); f != nil {
			v.File = w.gqlFile(f)
		}
		out.Files = append(out.Files, v)
	}
	for _, r := range d.Rules {
		out.Rules = append(out.Rules, &model.DistributionRule{Path: r.Path, Op: model.DistributionRuleOp(r.Op), Value: r.Value})
	}
	if d.RulesMatch == models.RulesMatchAny {
		out.RulesMatch = model.DistributionRulesMatchAny
	}
	for _, c := range w.channels {
		if c.Instance == d.Channel {
			out.Distributor = c
		}
	}
	return out
}

func (w *keptWorld) strategy(id uuid.UUID) *models.DistributionStrategy {
	for i := range w.strategies {
		if w.strategies[i].StrategyID == id {
			return &w.strategies[i]
		}
	}
	return nil
}

func keptPageInfo(n, limit int, last string) *pagination.PageInfo {
	p := &pagination.PageInfo{HasNextPage: n > limit}
	if last != "" {
		p.EndCursor = &last
	}
	return p
}

func (w *keptWorld) OperationFileGroups(_ context.Context, operationID string, search *string, _ *bool, first *int, _ *string, _ *int, _ *string) (*model.OperationFileGroupConnection, error) {
	nodes := []*model.OperationFileGroup{}
	for i := len(w.groups) - 1; i >= 0; i-- { // newest first
		g := &w.groups[i]
		if g.OperationID.String() != operationID {
			continue
		}
		if q := strings.ToLower(strings.TrimSpace(deref(search))); q != "" {
			hit := strings.Contains(strings.ToLower(g.Name), q)
			for _, f := range w.files {
				if f.GroupID == g.GroupID && strings.Contains(strings.ToLower(f.Name), q) {
					hit = true
				}
			}
			if !hit {
				continue
			}
		}
		nodes = append(nodes, w.gqlGroup(g))
	}
	limit := derefInt(first)
	edges := []*model.OperationFileGroupEdge{}
	for i, n := range nodes {
		if i >= limit {
			break
		}
		edges = append(edges, &model.OperationFileGroupEdge{Node: n, Cursor: fmt.Sprint(i)})
	}
	return &model.OperationFileGroupConnection{Edges: edges, TotalCount: len(nodes), MaxSize: int(w.MaxSize()), PageInfo: keptPageInfo(len(nodes), limit, fmt.Sprint(limit-1))}, nil
}

func (w *keptWorld) OperationFileGroup(_ context.Context, id string) (*model.OperationFileGroup, error) {
	g := w.group(idOrNone(id))
	if g == nil {
		return nil, nil
	}
	return w.gqlGroup(g), nil
}

func (w *keptWorld) OperationFiles(_ context.Context, groupID string, search *string, first *int, _ *string, _ *int, _ *string) (*model.OperationFileConnection, error) {
	gid := idOrNone(groupID)
	nodes := []*model.OperationFile{}
	for i := len(w.files) - 1; i >= 0; i-- {
		f := &w.files[i]
		if f.GroupID == gid && strings.Contains(strings.ToLower(f.Name), strings.ToLower(strings.TrimSpace(deref(search)))) {
			nodes = append(nodes, w.gqlFile(f))
		}
	}
	limit := derefInt(first)
	edges := []*model.OperationFileEdge{}
	for i, n := range nodes {
		if i >= limit {
			break
		}
		edges = append(edges, &model.OperationFileEdge{Node: n, Cursor: fmt.Sprint(i)})
	}
	return &model.OperationFileConnection{Edges: edges, TotalCount: len(nodes), MaxSize: int(w.MaxSize()), PageInfo: keptPageInfo(len(nodes), limit, fmt.Sprint(limit-1))}, nil
}

func (w *keptWorld) RenameOperationFileGroup(_ context.Context, id, name string) (*model.OperationFileGroup, error) {
	w.calls, w.got = append(w.calls, "rename_group"), name
	if w.err != nil {
		return nil, w.err
	}
	name, err := operationfiles.CleanGroupName(name)
	if err != nil {
		return nil, inputRefused(err.Error())
	}
	g := w.group(idOrNone(id))
	if g == nil {
		return nil, notFoundErr("the group is gone")
	}
	g.Name = name
	return w.gqlGroup(g), nil
}

func (w *keptWorld) DeleteOperationFileGroup(_ context.Context, id string) (bool, error) {
	w.calls = append(w.calls, "delete_group")
	if w.err != nil {
		return false, w.err
	}
	g := w.group(idOrNone(id))
	if g == nil {
		return false, notFoundErr("the group is gone")
	}
	w.files = keptFilesLeft(w.files, func(f *models.OperationFile) bool { return f.GroupID != g.GroupID })
	w.groups = keptGroupsLeft(w.groups, func(x *models.OperationFileGroup) bool { return x.GroupID != g.GroupID })
	w.recount()
	return true, nil
}

func keptFilesLeft(list []models.OperationFile, keep func(*models.OperationFile) bool) []models.OperationFile {
	out := []models.OperationFile{}
	for i := range list {
		if keep(&list[i]) {
			out = append(out, list[i])
		}
	}
	return out
}

func keptGroupsLeft(list []models.OperationFileGroup, keep func(*models.OperationFileGroup) bool) []models.OperationFileGroup {
	out := []models.OperationFileGroup{}
	for i := range list {
		if keep(&list[i]) {
			out = append(out, list[i])
		}
	}
	return out
}

func (w *keptWorld) RenameOperationFile(_ context.Context, id, name string) (*model.OperationFile, error) {
	w.calls, w.got = append(w.calls, "rename_file"), name
	if w.err != nil {
		return nil, w.err
	}
	name, err := operationfiles.CleanName(name)
	if err != nil {
		return nil, inputRefused(err.Error())
	}
	f := w.file(idOrNone(id))
	if f == nil {
		return nil, notFoundErr("the file is gone")
	}
	f.Name = name
	return w.gqlFile(f), nil
}

func (w *keptWorld) MoveOperationFile(_ context.Context, id, groupID string) (*model.OperationFile, error) {
	w.calls, w.got = append(w.calls, "move"), groupID
	if w.err != nil {
		return nil, w.err
	}
	f, to := w.file(idOrNone(id)), w.group(idOrNone(groupID))
	if f == nil {
		return nil, notFoundErr("the file is gone")
	}
	if to == nil {
		return nil, notFoundErr("the group is gone")
	}
	f.GroupID = to.GroupID
	w.recount()
	return w.gqlFile(f), nil
}

func (w *keptWorld) DeleteOperationFile(_ context.Context, id string) (bool, error) {
	w.calls = append(w.calls, "delete_file")
	if w.err != nil {
		return false, w.err
	}
	f := w.file(idOrNone(id))
	if f == nil {
		return false, notFoundErr("the file is gone")
	}
	w.files = keptFilesLeft(w.files, func(x *models.OperationFile) bool { return x.FileID != f.FileID })
	w.recount()
	return true, nil
}

func (w *keptWorld) DistributionStrategies(_ context.Context, groupID string) ([]*model.DistributionStrategy, error) {
	out := []*model.DistributionStrategy{}
	for i := range w.strategies { // oldest first
		if d := &w.strategies[i]; d.GroupID.String() == groupID {
			out = append(out, w.gqlStrategy(d))
		}
	}
	return out, nil
}

func (w *keptWorld) CreateDistributionStrategy(_ context.Context, groupID string, input model.DistributionStrategyInput) (*model.DistributionStrategy, error) {
	w.calls, w.got = append(w.calls, "create_strategy"), input
	if w.err != nil {
		return nil, w.err
	}
	ids := []models.StrategyFile{}
	for _, id := range input.FileIds {
		ids = append(ids, models.StrategyFile{FileID: idOrNone(id)})
	}
	if len(ids) == 0 {
		return nil, inputRefused("a strategy hands out one file at least")
	}
	d := models.DistributionStrategy{StrategyID: uuid.New(), OperationID: w.opID, GroupID: idOrNone(groupID), Files: ids,
		Rolling: models.DistributionRolling(input.Rolling), Channel: input.Channel, Params: models.JSONMap(valuesOf(input.Params)),
		AvailableDownloads: int64(input.AvailableDownloads), Active: input.Active, CreatedBy: models.ModuleActor{Type: "user", Name: "alice"}}
	if input.Rolling == "" {
		d.Rolling = models.RollingInTurn
	}
	if input.PerFile != nil {
		d.PerFile = int64(*input.PerFile)
	}
	for _, r := range input.Rules {
		d.Rules = append(d.Rules, models.DistributionRule{Path: r.Path, Op: models.DistributionRuleOp(r.Op), Value: deref(r.Value)})
	}
	if input.RulesMatch != nil {
		d.RulesMatch = models.DistributionRulesMatch(*input.RulesMatch)
	}
	if input.ActiveUntil != nil {
		t, err := time.Parse(time.RFC3339, *input.ActiveUntil)
		if err != nil {
			return nil, inputRefused("activeUntil is an RFC 3339 time")
		}
		d.ActiveUntil = &t
	}
	d.CreateAt = w.at
	w.strategies = append(w.strategies, d)
	return w.gqlStrategy(&w.strategies[len(w.strategies)-1]), nil
}

func (w *keptWorld) UpdateDistributionStrategy(_ context.Context, id string, input model.DistributionStrategyPatch) (*model.DistributionStrategy, error) {
	w.calls, w.got = append(w.calls, "update_strategy"), input
	if w.err != nil {
		return nil, w.err
	}
	d := w.strategy(idOrNone(id))
	if d == nil {
		return nil, notFoundErr("the distribution strategy is gone")
	}
	if input.FileIds != nil {
		d.Files = nil
		for _, fid := range input.FileIds {
			d.Files = append(d.Files, models.StrategyFile{FileID: idOrNone(fid)})
		}
	}
	if input.Rolling != nil {
		d.Rolling = models.DistributionRolling(*input.Rolling)
	}
	if input.PerFile != nil {
		d.PerFile = int64(*input.PerFile)
	}
	if input.Rules != nil {
		d.Rules = nil
		for _, r := range input.Rules {
			d.Rules = append(d.Rules, models.DistributionRule{Path: r.Path, Op: models.DistributionRuleOp(r.Op), Value: deref(r.Value)})
		}
	}
	if input.RulesMatch != nil {
		d.RulesMatch = models.DistributionRulesMatch(*input.RulesMatch)
	}
	if input.Channel != nil {
		d.Channel = *input.Channel
	}
	if p, ok := input.Params.(map[string]any); ok {
		d.Params = models.JSONMap(p)
	}
	if input.AvailableDownloads != nil {
		d.AvailableDownloads = int64(*input.AvailableDownloads)
	}
	if input.Active != nil {
		d.Active = *input.Active
	}
	if input.ActiveUntil != nil {
		d.ActiveUntil = nil
		if v := strings.TrimSpace(*input.ActiveUntil); v != "" {
			t, err := time.Parse(time.RFC3339, v)
			if err != nil {
				return nil, inputRefused("activeUntil is an RFC 3339 time, or \"\" for no end")
			}
			d.ActiveUntil = &t
		}
	}
	return w.gqlStrategy(d), nil
}

func (w *keptWorld) AddDistributionStrategyFiles(_ context.Context, id string, fileIDs []string) (*model.DistributionStrategy, error) {
	w.calls, w.got = append(w.calls, "add_files"), fileIDs
	if w.err != nil {
		return nil, w.err
	}
	d := w.strategy(idOrNone(id))
	if d == nil {
		return nil, notFoundErr("the distribution strategy is gone")
	}
	for _, fid := range fileIDs {
		d.Files = append(d.Files, models.StrategyFile{FileID: idOrNone(fid)})
	}
	return w.gqlStrategy(d), nil
}

func (w *keptWorld) RemoveDistributionStrategyFiles(_ context.Context, id string, fileIDs []string) (*model.DistributionStrategy, error) {
	w.calls, w.got = append(w.calls, "remove_files"), fileIDs
	if w.err != nil {
		return nil, w.err
	}
	d := w.strategy(idOrNone(id))
	if d == nil {
		return nil, notFoundErr("the distribution strategy is gone")
	}
	if len(fileIDs) >= len(d.Files) {
		return nil, inputRefused("a strategy hands out one file at least: delete it to take them all out")
	}
	d.Files = filterStrategyFiles(d.Files, fileIDs)
	return w.gqlStrategy(d), nil
}

func filterStrategyFiles(list []models.StrategyFile, out []string) []models.StrategyFile {
	kept := []models.StrategyFile{}
	for _, sf := range list {
		if !idListHas(out, sf.FileID.String()) {
			kept = append(kept, sf)
		}
	}
	return kept
}

func idListHas(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func (w *keptWorld) DeleteDistributionStrategy(_ context.Context, id string) (bool, error) {
	w.calls = append(w.calls, "delete_strategy")
	if w.err != nil {
		return false, w.err
	}
	d := w.strategy(idOrNone(id))
	if d == nil {
		return false, notFoundErr("the distribution strategy is gone")
	}
	w.strategies = filterStrategies(w.strategies, d.StrategyID)
	return true, nil
}

func filterStrategies(list []models.DistributionStrategy, id uuid.UUID) []models.DistributionStrategy {
	out := []models.DistributionStrategy{}
	for _, d := range list {
		if d.StrategyID != id {
			out = append(out, d)
		}
	}
	return out
}

func (w *keptWorld) DistributionChannels(context.Context) ([]*model.DistributionChannel, error) {
	return w.channels, nil
}

func (w *keptWorld) DistributionRecords(_ context.Context, groupID string, outcome *model.DistributionOutcome, fileIDs, channels []string,
	search *string, first *int, _ *string, _ *int, _ *string) (*model.DistributionRecordConnection, error) {
	gid := idOrNone(groupID)
	for _, id := range fileIDs {
		idOrNone(id)
	}
	w.gotFilter = repository.DistributionRecordFilter{Search: strings.TrimSpace(deref(search)), Channels: channels}
	if outcome != nil {
		w.gotFilter.Outcome = models.DistributionOutcome(*outcome)
	}
	for _, id := range fileIDs {
		w.gotFilter.FileIDs = append(w.gotFilter.FileIDs, idOrNone(id))
	}
	nodes := []*model.DistributionRecord{}
	for i := len(w.records) - 1; i >= 0; i-- { // newest first
		r := &w.records[i]
		if r.GroupID != gid || (outcome != nil && string(r.Outcome) != string(*outcome)) || (len(fileIDs) > 0 && !idListHas(fileIDs, r.FileID.String())) ||
			(len(channels) > 0 && !idListHas(channels, r.Channel)) {
			continue
		}
		m := &model.DistributionRecord{ID: r.RecordID.String(), FileName: r.FileName, StrategyID: r.StrategyID.String(), Channel: r.Channel,
			ChannelKind: r.ChannelKind, Outcome: model.DistributionOutcome(r.Outcome), Address: r.Address, Details: map[string]any{}, CreatedAt: formatTime(r.CreateAt)}
		if r.FileID != uuid.Nil {
			m.FileID = ptr(r.FileID.String())
		}
		if r.Details != nil {
			m.Details = map[string]any(r.Details)
		}
		if r.Reason != "" {
			m.Reason = ptr(model.DistributionRefusal(r.Reason))
		}
		if r.ReasonDetail != "" {
			m.ReasonDetail = ptr(r.ReasonDetail)
		}
		if r.DownloadsLeft != nil {
			m.DownloadsLeft = ptr(int(*r.DownloadsLeft))
		}
		nodes = append(nodes, m)
	}
	limit := derefInt(first)
	edges := []*model.DistributionRecordEdge{}
	for i, n := range nodes {
		if i >= limit {
			break
		}
		edges = append(edges, &model.DistributionRecordEdge{Node: n, Cursor: fmt.Sprint(i)})
	}
	return &model.DistributionRecordConnection{Edges: edges, TotalCount: len(nodes), PageInfo: keptPageInfo(len(nodes), limit, fmt.Sprint(limit-1))}, nil
}

func (w *keptWorld) DistributionRecordFacets(_ context.Context, groupID string) (*model.DistributionRecordFacets, error) {
	gid := idOrNone(groupID)
	out := &model.DistributionRecordFacets{}
	for i := len(w.records) - 1; i >= 0; i-- {
		r := &w.records[i]
		if r.GroupID != gid {
			continue
		}
		if j := fileFacetAt(out.Files, r.FileID.String()); j >= 0 {
			out.Files[j].Records++
		} else {
			out.Files = append(out.Files, &model.DistributionRecordFileFacet{FileID: r.FileID.String(), FileName: r.FileName, Records: 1})
		}
		if j := indexOfChannel(out.Channels, r.Channel); j >= 0 {
			out.Channels[j].Records++
		} else {
			out.Channels = append(out.Channels, &model.DistributionRecordChannelFacet{Channel: r.Channel, ChannelKind: r.ChannelKind, Records: 1})
		}
	}
	return out, nil
}

func fileFacetAt(list []*model.DistributionRecordFileFacet, id string) int {
	for i, f := range list {
		if f.FileID == id {
			return i
		}
	}
	return -1
}

func indexOfChannel(list []*model.DistributionRecordChannelFacet, channel string) int {
	for i, c := range list {
		if c.Channel == channel {
			return i
		}
	}
	return -1
}

// The byte side.

func (w *keptWorld) MaxSize() int64 { return w.maxSize }

func (w *keptWorld) Get(_ context.Context, fileID uuid.UUID) (*models.OperationFile, error) {
	if f := w.file(fileID); f != nil {
		c := *f
		return &c, nil
	}
	return nil, operationfiles.ErrNotFound
}

func (w *keptWorld) Open(_ context.Context, f *models.OperationFile) (io.ReadCloser, error) {
	raw, ok := w.bytes[f.FileID]
	if !ok {
		return nil, fmt.Errorf("no bytes kept for %s", f.FileID)
	}
	return io.NopCloser(bytes.NewReader(raw)), nil
}

func (w *keptWorld) Strategy(_ context.Context, strategyID uuid.UUID) (*models.DistributionStrategy, error) {
	if d := w.strategy(strategyID); d != nil {
		c := *d
		return &c, nil
	}
	return nil, operationfiles.ErrStrategyGone
}

func (w *keptWorld) Put(_ context.Context, opID uuid.UUID, target operationfiles.Target, by models.ModuleActor, name string, body io.Reader) (*models.OperationFile, error) {
	raw, _ := io.ReadAll(body)
	w.calls, w.target, w.actor = append(w.calls, "upload"), &target, &by
	if w.putErr != nil {
		return nil, w.putErr
	}
	name, err := operationfiles.CleanName(name)
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > w.maxSize {
		return nil, operationfiles.ErrTooLarge
	}
	group := w.group(target.GroupID)
	if target.GroupID != uuid.Nil {
		if group == nil || group.OperationID != opID {
			return nil, operationfiles.ErrGroupGone
		}
	} else {
		groupName, err := operationfiles.CleanGroupName(target.GroupName)
		if err != nil {
			return nil, err
		}
		w.groups = append(w.groups, models.OperationFileGroup{GroupID: uuid.New(), OperationID: opID, Name: groupName, CreatedBy: by})
		group = &w.groups[len(w.groups)-1]
		group.CreateAt, group.UpdateAt = w.at, w.at
	}
	sum := sha256.Sum256(raw)
	w.files = append(w.files, models.OperationFile{FileID: uuid.New(), OperationID: opID, GroupID: group.GroupID, Name: name, Size: int64(len(raw)),
		SHA256: hex.EncodeToString(sum[:]), ContentType: http.DetectContentType(raw), UploadedBy: by})
	f := &w.files[len(w.files)-1]
	f.CreateAt = w.at
	w.bytes[f.FileID] = raw
	w.recount()
	c := *f
	return &c, nil
}

// newKeptWorld is the world for one owner: the operation they are an
// operator of, and a context an agent key of theirs acts through, scoped to
// that operation alone (so a tool that takes no operation id finds it).
func newKeptWorldOf(t *testing.T, owner uuid.UUID, role models.OperationRole, key gqlctx.AgentInfo) (*Server, *keptWorld, context.Context) {
	t.Helper()
	w := newKeptWorldState(owner)
	op := models.Operation{OperationID: w.opID, Members: []models.OperationMember{{UserID: owner, Role: models.OperationRoleOperator}}}
	s := &Server{deps: Deps{OperationFiles: w, OperationFileBytes: w,
		OperationRepo: memberOps{byID: map[uuid.UUID]models.Operation{w.opID: op}}, Cache: newMemCache(), Logger: zap.NewNop()}}
	ctx := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: owner.String(), Username: "alice",
		Agent: &gqlctx.AgentInfo{MaxRole: role, AllowWrites: key.AllowWrites, AllowCommands: key.AllowCommands, AllowTunnels: key.AllowTunnels,
			OperationScopes: []uuid.UUID{w.opID}}})
	return s, w, ctx
}

func newKeptWorld(t *testing.T, role models.OperationRole, key gqlctx.AgentInfo) (*Server, *keptWorld, context.Context) {
	t.Helper()
	return newKeptWorldOf(t, uuid.New(), role, key)
}

// wantsIn fails when a JSON payload lacks each of the wanted pieces.
func wantsIn(t *testing.T, got string, pieces ...string) {
	t.Helper()
	for _, want := range pieces {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
}

// keptBytesRouter fronts the two byte handlers as /api/v1/mcp does: behind
// an agent key, and (the /anon paths) with none.
func keptBytesRouter(s *Server, key *models.AgentKey) *gin.Engine {
	gin.SetMode(gin.TestMode)
	agent := func(c *gin.Context) {
		c.Set("userID", key.UserID.String())
		c.Set("username", "alice")
		c.Set("roles", []string{"user"})
		c.Set(middleware.AgentAuthFlag, true)
		c.Set(middleware.AgentInfoKey, key)
		c.Next()
	}
	r := gin.New()
	r.POST("/mcp/operation-files", agent, s.OperationFileUploadHandler())
	r.GET("/mcp/operation-files/:id", agent, s.OperationFileDownloadHandler())
	r.POST("/anon/operation-files", s.OperationFileUploadHandler())
	r.GET("/anon/operation-files/:id", s.OperationFileDownloadHandler())
	return r
}

// newKeptBytesServer is a server built as the app builds it, for one agent
// key scoped to its owner's operation: that world, and the bytes behind it.
func newKeptBytesServer(t *testing.T, key *models.AgentKey) (*Server, *keptWorld) {
	t.Helper()
	base, w, _ := newKeptWorldOf(t, key.UserID, models.OperationRoleOperator, gqlctx.AgentInfo{AllowWrites: key.AllowWrites})
	key.OperationScopes = []uuid.UUID{w.opID}
	s := New(Deps{Logger: zap.NewNop(), Cache: newMemCache(), OperationRepo: base.deps.OperationRepo, OperationFiles: w, OperationFileBytes: w})
	t.Cleanup(s.Close)
	return s, w
}

// operationFileBody is an upload's multipart form.
func operationFileBody(operationID, groupID, groupName, filename string, content []byte) (*bytes.Buffer, string) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for _, field := range [][2]string{{"operationId", operationID}, {"groupId", groupID}, {"groupName", groupName}} {
		if field[1] != "" {
			_ = mw.WriteField(field[0], field[1])
		}
	}
	if filename != "" {
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, filename))
		h.Set("Content-Type", "application/zip")
		part, _ := mw.CreatePart(h)
		_, _ = part.Write(content)
	}
	_ = mw.Close()
	return &buf, mw.FormDataContentType()
}

func postOperationFile(t *testing.T, r *gin.Engine, path, operationID, groupID, groupName, filename string, content []byte) *httptest.ResponseRecorder {
	t.Helper()
	body, contentType := operationFileBody(operationID, groupID, groupName, filename, content)
	req := httptest.NewRequest(http.MethodPost, path, body)
	req.Header.Set("Content-Type", contentType)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// find_file_groups lists an operation's groups, newest first, with the file
// of one that holds a single one; its search reaches the files' names.
func TestFindFileGroups(t *testing.T) {
	s, w, ctx := newKeptWorld(t, models.OperationRoleViewer, gqlctx.AgentInfo{})
	op, g1, g2 := w.opID.String(), keptID("g1").String(), keptID("g2").String()
	f4 := w.file(keptID("f4"))
	res, err := handleFindFileGroups(ctx, s, findFileGroupsArgs{OperationID: op})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	wantsIn(t, got, `"returned":2`,
		`"id":"`+g2+`","operationId":"`+op+`","name":"loot","files":1,"size":6,"soleFile":{"id":"`+keptID("f4").String()+`","operationId":"`+op+`","groupId":"`+g2+
			`","name":"hashes.txt","size":6,"sha256":"`+f4.SHA256+`","contentType":"text/plain","uploadedBy":"alice","createdAt":"2026-12-09T10:01:00Z"},`+
			`"createdBy":"alice","createdAt":"2026-12-09T10:01:00Z","updatedAt":"2026-12-09T10:01:00Z"`,
		`"id":"`+g1+`","operationId":"`+op+`","name":"tools","files":3,"size":59,"createdBy":"alice","createdAt":"2026-12-09T10:00:00Z","updatedAt":"2026-12-09T10:00:00Z"`)
	if strings.Index(got, `"id":"`+g2+`"`) > strings.Index(got, `"id":"`+g1+`"`) {
		t.Error("newest first")
	}
	if i := strings.Index(got, `"id":"`+g1+`"`); strings.Contains(got[i:], `"soleFile"`) {
		t.Error("a group of three shows no single file")
	}
	if res.OperationID == nil || *res.OperationID != w.opID || res.Summary != "listed file groups (2 shown of 2)" {
		t.Errorf("attributed to %v: %q", res.OperationID, res.Summary)
	}

	// The search reaches a group through its files' names.
	res, err = handleFindFileGroups(ctx, s, findFileGroupsArgs{OperationID: op, Search: " notes "})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"name":"tools"`) || strings.Contains(got, `"name":"loot"`) || !strings.Contains(got, `"returned":1`) {
		t.Errorf("searched: %s", got)
	}
	res, err = handleFindFileGroups(ctx, s, findFileGroupsArgs{Search: "zzz"})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, "no file group matches; with writes allowed, upload_operation_file keeps a file here") || !strings.Contains(got, `"returned":0`) {
		t.Errorf("no match: %s", got)
	}
	// Another operation, or none: not this key's to list.
	if err := invokeFindGroups(ctx, s, &findFileGroupsArgs{OperationID: uuid.NewString()}); err == nil || isRefusal(err) {
		t.Errorf("an operation the key is not in: %v", err)
	}
}

// invokeFindGroups runs find_file_groups through the dispatcher, so the
// operation's scope is checked as it is for a call.
func invokeFindGroups(ctx context.Context, s *Server, args *findFileGroupsArgs) error {
	_, err := invoke(ctx, s, "find_file_groups", readTool, *args, handleFindFileGroups)
	return err
}

// find_operation_files lists a group's files, newest first, by the app's
// search; a group gone or another operation's is not found.
func TestFindOperationFiles(t *testing.T) {
	s, w, ctx := newKeptWorld(t, models.OperationRoleViewer, gqlctx.AgentInfo{})
	op, g1, g2 := w.opID.String(), keptID("g1").String(), keptID("g2").String()
	res, err := handleFindOperationFiles(ctx, s, findOperationFilesArgs{GroupID: g1})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	wantsIn(t, got, `"returned":3`,
		`"id":"`+keptID("f3").String()+`","operationId":"`+op+`","groupId":"`+g1+`","name":"logo.png","size":9,"sha256":"`+w.file(keptID("f3")).SHA256+
			`","contentType":"image/png","uploadedBy":"alice","createdAt":"2026-12-09T10:00:00Z"`,
		`"name":"notes.txt","size":37`,
		`"name":"implant.exe","size":13,"sha256":"`+w.file(keptID("f1")).SHA256+`","contentType":"application/vnd.microsoft.portable-executable"`)
	if strings.Index(got, `"logo.png"`) > strings.Index(got, `"implant.exe"`) {
		t.Error("newest first")
	}
	if res.Summary != "listed the files of tools (3 shown of 3)" || res.OperationID == nil {
		t.Errorf("summary %q", res.Summary)
	}
	res, err = handleFindOperationFiles(ctx, s, findOperationFilesArgs{GroupID: g1, Search: "EXE"})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"returned":1`) || !strings.Contains(got, `"implant.exe"`) {
		t.Errorf("searched: %s", got)
	}
	res, err = handleFindOperationFiles(ctx, s, findOperationFilesArgs{GroupID: g2, Search: "zzz"})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, "no file matches in this group") {
		t.Errorf("no match: %s", got)
	}
	for _, bad := range []string{uuid.NewString(), "nope"} {
		_, err := handleFindOperationFiles(ctx, s, findOperationFilesArgs{GroupID: bad})
		refusals(t, err, "file group not found")
	}
}

// get_operation_file reads a file with its group and the strategies that
// hold it, and says where its bytes come from.
func TestGetOperationFile(t *testing.T) {
	s, w, ctx := newKeptWorld(t, models.OperationRoleViewer, gqlctx.AgentInfo{})
	op, g1 := w.opID.String(), keptID("g1").String()
	f1, f2, f3 := keptID("f1").String(), keptID("f2").String(), keptID("f3").String()
	res, err := handleGetOperationFile(ctx, s, getOperationFileArgs{FileID: f2})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	wantsIn(t, got, `"file":{"id":"`+f2+`","operationId":"`+op+`","groupId":"`+g1+`","name":"notes.txt","size":37,"sha256":"`+w.file(keptID("f2")).SHA256+
		`","contentType":"text/plain","uploadedBy":"alice","createdAt":"2026-12-09T10:00:00Z"}`,
		`"group":{"id":"`+g1+`","operationId":"`+op+`","name":"tools","files":3,"size":59,"createdBy":"alice","createdAt":"2026-12-09T10:00:00Z","updatedAt":"2026-12-09T10:00:00Z"}`,
		`"strategies":[{"id":"`+keptID("s2").String()+`","channel":"http-2","state":"INACTIVE"}]`,
		`"notes":["read_operation_file reads its bytes as text, hex or an image; GET /api/v1/mcp/operation-files/`+f2+` downloads it whole"]`)
	if strings.Contains(got, `"soleFile"`) || res.Summary != "read the file notes.txt" {
		t.Errorf("%s %q", got, res.Summary)
	}
	res, err = handleGetOperationFile(ctx, s, getOperationFileArgs{FileID: f1})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"strategies":[{"id":"`+keptID("s1").String()+`","channel":"http-1","state":"ACTIVE"}]`)
	res, err = handleGetOperationFile(ctx, s, getOperationFileArgs{FileID: f3})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"strategies":[{"id":"`+keptID("s3").String()+`","channel":"http-1","state":"INACTIVE"}]`)
	_, err = handleGetOperationFile(ctx, s, getOperationFileArgs{FileID: uuid.NewString()})
	refusals(t, err, "file not found")
	_, err = handleGetOperationFile(ctx, s, getOperationFileArgs{FileID: "nope"})
	refusals(t, err, "not a file id")
}

// read_operation_file reads a text file as text (the whole of a small one,
// or the lines holding a search), bytes as hex, and a picture as an image;
// auto picks by what the file is.
func TestReadOperationFile(t *testing.T) {
	s, _, ctx := newKeptWorld(t, models.OperationRoleViewer, gqlctx.AgentInfo{})
	f1, f2, f3 := keptID("f1").String(), keptID("f2").String(), keptID("f3").String()

	res, err := handleReadOperationFile(ctx, s, readOperationFileArgs{FileID: f2})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	wantsIn(t, got, `"from":0,"to":37,"text":"line one\nFirefox was here\nline three\n"`)
	if strings.Contains(got, "nextFrom") || strings.Contains(got, `"notes"`) || res.Summary != "read notes.txt as text" || res.OperationID == nil {
		t.Errorf("%s %q", got, res.Summary)
	}
	res, err = handleReadOperationFile(ctx, s, readOperationFileArgs{FileID: f2, As: "text", From: 9})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"from":9,"to":37,"text":"Firefox was here\nline three\n"`)
	res, err = handleReadOperationFile(ctx, s, readOperationFileArgs{FileID: f2, As: "TEXT", Search: " FIREFOX "})
	if err != nil {
		t.Fatal(err)
	}
	got = mustJSON(t, res.Payload)
	wantsIn(t, got, `"from":0,"to":37,"text":"2: Firefox was here"`)
	if strings.Contains(got, "no line holds search") {
		t.Error(got)
	}
	res, err = handleReadOperationFile(ctx, s, readOperationFileArgs{FileID: f2, As: "text", Search: "zzz"})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"text":"","notes":["no line holds search"]`)

	res, err = handleReadOperationFile(ctx, s, readOperationFileArgs{FileID: f2, As: "hex", From: 2, Length: 4})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"hex":"00000002  6e 65 20 6f `, `ne o`)
	res, err = handleReadOperationFile(ctx, s, readOperationFileArgs{FileID: f2, As: "hex"})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"hex":"00000000  6c 69 6e 65`)
	res, err = handleReadOperationFile(ctx, s, readOperationFileArgs{FileID: f2, As: "hex", From: 100})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"hex":""`)

	// A binary in auto is hex; asked for as an image, it is not one.
	res, err = handleReadOperationFile(ctx, s, readOperationFileArgs{FileID: f1})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"hex":"00000000  4d 5a 00 90`)
	_, err = handleReadOperationFile(ctx, s, readOperationFileArgs{FileID: f1, As: "image"})
	refusals(t, err, "not a picture")

	// A picture in auto, or asked for, is an image to look at.
	for _, as := range []string{"", "image"} {
		res, err = handleReadOperationFile(ctx, s, readOperationFileArgs{FileID: f3, As: as})
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Content) != 2 || res.Summary != "looked at logo.png" || res.OperationID == nil || res.Payload != nil {
			t.Errorf("as %q: %+v", as, res)
		}
	}
	_, err = handleReadOperationFile(ctx, s, readOperationFileArgs{FileID: f2, As: "strings"})
	refusals(t, err, "as is auto, text, hex or image")
	_, err = handleReadOperationFile(ctx, s, readOperationFileArgs{FileID: uuid.NewString()})
	refusals(t, err, "file not found")
}

// A text read shows a window of a long file and says where to read on.
func TestReadOperationFileWindow(t *testing.T) {
	s, w, ctx := newKeptWorld(t, models.OperationRoleViewer, gqlctx.AgentInfo{})
	lines := make([]string, 2000)
	for i := range lines {
		lines[i] = "line of the log"
	}
	raw := []byte(strings.Join(lines, "\n") + "\n")
	long := models.OperationFile{FileID: keptID("long"), OperationID: w.opID, GroupID: keptID("g2"), Name: "log.txt", Size: int64(len(raw)),
		ContentType: "text/plain", UploadedBy: models.ModuleActor{Name: "alice"}}
	w.files = append(w.files, long)
	w.bytes[long.FileID] = raw
	res, err := handleReadOperationFile(ctx, s, readOperationFileArgs{FileID: long.FileID.String(), As: "text"})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), fmt.Sprintf(`"from":0,"to":%d,"text":"`, fileTextWindow), fmt.Sprintf(`"nextFrom":%d`, fileTextWindow),
		fmt.Sprintf("bytes 0 to %d of %d shown: from %d reads on, search finds lines", fileTextWindow, len(raw), fileTextWindow))
	res, err = handleReadOperationFile(ctx, s, readOperationFileArgs{FileID: long.FileID.String(), As: "text", From: int64(len(raw) - 5)})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), fmt.Sprintf(`"from":%d,"to":%d,"text":" log\n"`, len(raw)-5, len(raw)))
	res, err = handleReadOperationFile(ctx, s, readOperationFileArgs{FileID: long.FileID.String(), As: "text", Search: "nothing here"})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), "no line holds search")
}

// A picture past what is shown whole says to download it instead.
func TestReadOperationFileBigPicture(t *testing.T) {
	s, w, ctx := newKeptWorld(t, models.OperationRoleViewer, gqlctx.AgentInfo{})
	big := models.OperationFile{FileID: keptID("big"), OperationID: w.opID, GroupID: keptID("g1"), Name: "shot.png", Size: maxInlineImageBytes + 1,
		ContentType: "image/png", UploadedBy: models.ModuleActor{Name: "alice"}}
	w.files = append(w.files, big)
	_, err := handleReadOperationFile(ctx, s, readOperationFileArgs{FileID: big.FileID.String(), As: "image"})
	refusals(t, err, "downloads it")
}

// find_distribution_channels lists the instances that distribute files with
// the params each takes; one named is shown alone, one unknown refused.
func TestFindDistributionChannels(t *testing.T) {
	s, _, ctx := newKeptWorld(t, models.OperationRoleViewer, gqlctx.AgentInfo{})
	res, err := handleFindDistributionChannels(ctx, s, findDistributionChannelsArgs{})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	wantsIn(t, got, `"channels":[{"instance":"http-1","moduleName":"http","status":"registered","fields":[{"key":"path","label":"Path","type":"string","required":true,`+
		`"description":"Where the file is served"},{"key":"save_as","label":"Saved as","type":"string"}],"summary":["path"]},`+
		`{"instance":"http-2","moduleName":"http","status":"dead"}]`, "only a registered instance is told about the strategies naming it, and serves their files")
	if res.Summary != "listed 2 distribution channels" {
		t.Errorf("summary %q", res.Summary)
	}
	res, err = handleFindDistributionChannels(ctx, s, findDistributionChannelsArgs{Channel: "HTTP-1"})
	if err != nil {
		t.Fatal(err)
	}
	got = mustJSON(t, res.Payload)
	if !strings.Contains(got, `"instance":"http-1"`) || strings.Contains(got, `"instance":"http-2"`) {
		t.Errorf("one: %s", got)
	}
	wantsIn(t, got, "create_distribution_strategy takes channel and params from here; a param left out takes the default the channel declared")
	_, err = handleFindDistributionChannels(ctx, s, findDistributionChannelsArgs{Channel: "http-9"})
	refusals(t, err, `no channel instance "http-9" distributes files; have: http-1, http-2`)
}

// find_distribution_strategies lists a group's strategies, oldest first:
// their files (one not there as missing), how they roll, their rules, what
// they come to now and what that asks for.
func TestFindDistributionStrategies(t *testing.T) {
	s, w, ctx := newKeptWorld(t, models.OperationRoleViewer, gqlctx.AgentInfo{})
	op, g1, g2 := w.opID.String(), keptID("g1").String(), keptID("g2").String()
	s1, s2, s3 := keptID("s1").String(), keptID("s2").String(), keptID("s3").String()
	res, err := handleFindDistributionStrategies(ctx, s, findDistributionStrategiesArgs{GroupID: g1})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	wantsIn(t, got, `"returned":3`,
		`"id":"`+s1+`","groupId":"`+g1+`","operationId":"`+op+`","files":[{"fileId":"`+keptID("f1").String()+
			`","grants":3,"name":"implant.exe"},{"fileId":"`+keptID("gone").String()+`","grants":0,"missing":true}],"rolling":"IN_TURN","granted":3,`+
			`"channel":"http-1","channelStatus":"registered","params":{"path":"/updates/setup.exe"},"availableDownloads":2,"active":true,"state":"ACTIVE",`+
			`"createdBy":"alice","createdAt":"2026-12-09T10:02:00Z","updatedAt":"2026-12-09T10:02:00Z"`,
		`"id":"`+s2+`","groupId":"`+g1+`","operationId":"`+op+`","files":[{"fileId":"`+keptID("f2").String()+`","grants":0,"name":"notes.txt"}],"rolling":"IN_TURN","granted":0,`+
			`"rules":[{"path":"headers.user-agent","op":"CONTAINS","value":"curl"}],"rulesMatch":"ALL","channel":"http-2","channelStatus":"dead","params":{},`+
			`"availableDownloads":0,"active":false,"state":"INACTIVE","note":"turned off: update_distribution_strategy with active true turns it on"`,
		`"id":"`+s3+`","groupId":"`+g1+`","operationId":"`+op+`","files":[{"fileId":"`+keptID("f3").String()+`","grants":0,"name":"logo.png"}],"rolling":"SEQUENTIAL","perFile":2,"granted":0,`+
			`"channel":"http-1","channelStatus":"registered","params":{},"availableDownloads":0,"active":false,"state":"INACTIVE"`)
	if strings.Index(got, `"id":"`+s1+`"`) > strings.Index(got, `"id":"`+s2+`"`) {
		t.Error("oldest first")
	}
	// A serving one asks for nothing.
	if i, j := strings.Index(got, `"id":"`+s1+`"`), strings.Index(got, `"id":"`+s2+`"`); strings.Contains(got[i:j], `"note"`) {
		t.Error("a serving strategy has no note")
	}
	if res.Summary != "listed 3 distribution strategies of tools" {
		t.Errorf("summary %q", res.Summary)
	}

	res, err = handleFindDistributionStrategies(ctx, s, findDistributionStrategiesArgs{GroupID: g1, StrategyID: s2})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"returned":1`) || strings.Contains(got, `"id":"`+s1+`"`) {
		t.Errorf("one: %s", got)
	}
	_, err = handleFindDistributionStrategies(ctx, s, findDistributionStrategiesArgs{GroupID: g1, StrategyID: uuid.NewString()})
	refusals(t, err, "no distribution strategy")
	res, err = handleFindDistributionStrategies(ctx, s, findDistributionStrategiesArgs{GroupID: g2})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"returned":0`, "no distribution strategy: with writes allowed, create_distribution_strategy gives the group one")
	_, err = handleFindDistributionStrategies(ctx, s, findDistributionStrategiesArgs{GroupID: uuid.NewString()})
	refusals(t, err, "file group not found")
}

// A list too large for one answer is cut and says so; strategy_id then reads
// one of them whole. A strategy's files are listed up to a limit, the rest
// counted.
func TestFindDistributionStrategiesCut(t *testing.T) {
	s, w, ctx := newKeptWorld(t, models.OperationRoleViewer, gqlctx.AgentInfo{})
	g2, n := keptID("g2"), 200
	for i := 0; i < n*5; i++ {
		f := models.OperationFile{FileID: keptID(fmt.Sprintf("many-%d", i)), OperationID: w.opID, GroupID: g2, Name: fmt.Sprintf("tool-%03d.exe", i%200),
			Size: 10, UploadedBy: models.ModuleActor{Name: "alice"}}
		w.files = append(w.files, f)
	}
	w.recount()
	for i := 0; i < 5; i++ {
		d := models.DistributionStrategy{StrategyID: keptID(fmt.Sprintf("many-s-%d", i)), OperationID: w.opID, GroupID: g2, Rolling: models.RollingInTurn,
			Channel: "http-1", Active: true, AvailableDownloads: 5, CreatedBy: models.ModuleActor{Name: "alice"}}
		for j := 0; j < n+5; j++ { // five more files than a view lists
			d.Files = append(d.Files, models.StrategyFile{FileID: keptID(fmt.Sprintf("many-%d", j))})
		}
		w.strategies = append(w.strategies, d)
	}
	res, err := handleFindDistributionStrategies(ctx, s, findDistributionStrategiesArgs{GroupID: g2.String()})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	if !strings.Contains(got, "Truncated to fit the response budget") || !strings.Contains(got, "strategy_id reads one of them") || !strings.Contains(got, `"moreFiles":5`) {
		t.Errorf("a cut list: %s", got)
	}
	res, err = handleFindDistributionStrategies(ctx, s, findDistributionStrategiesArgs{GroupID: g2.String(), StrategyID: keptID("many-s-4").String()})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"returned":1`) || !strings.Contains(got, `"id":"`+keptID("many-s-4").String()+`"`) {
		t.Errorf("one of them: %s", got)
	}
}

// A strategy whose files have long names is over the budget alone at the
// files a view lists: read by strategy_id, it is still shown, with fewer of
// its files and the rest counted, rather than cut from the list whole.
func TestFindDistributionStrategyLongNames(t *testing.T) {
	s, w, ctx := newKeptWorld(t, models.OperationRoleViewer, gqlctx.AgentInfo{})
	g2 := keptID("g2")
	d := models.DistributionStrategy{StrategyID: keptID("long-s"), OperationID: w.opID, GroupID: g2, Rolling: models.RollingInTurn,
		Channel: "http-1", Active: true, AvailableDownloads: 5, CreatedBy: models.ModuleActor{Name: "alice"}}
	for i := 0; i < strategyFilesShown+5; i++ {
		name := fmt.Sprintf("%03d-%s.exe", i, strings.Repeat("n", operationfiles.MaxNameLen-8))
		f := models.OperationFile{FileID: keptID(fmt.Sprintf("long-%d", i)), OperationID: w.opID, GroupID: g2, Name: name, Size: 10,
			UploadedBy: models.ModuleActor{Name: "alice"}}
		w.files = append(w.files, f)
		d.Files = append(d.Files, models.StrategyFile{FileID: f.FileID})
	}
	w.recount()
	w.strategies = append(w.strategies, d)
	res, err := handleFindDistributionStrategies(ctx, s, findDistributionStrategiesArgs{GroupID: g2.String(), StrategyID: d.StrategyID.String()})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	if len(got) > MaxResponseBytes || !strings.Contains(got, `"returned":1`) || !strings.Contains(got, `"id":"`+d.StrategyID.String()+`"`) {
		t.Fatalf("the strategy read alone (%d bytes): %.300s", len(got), got)
	}
	p := res.Payload.(page[distributionStrategyView])
	if v := p.Items[0]; len(v.Files) == 0 || len(v.Files)+v.MoreFiles != len(d.Files) {
		t.Errorf("%d files listed, %d more counted, of %d", len(v.Files), v.MoreFiles, len(d.Files))
	}
}

// A first page of records holds its facets too: the page is fitted with them
// in the answer, not before they are added.
func TestFindDistributionRecordsFacetsInBudget(t *testing.T) {
	s, w, ctx := newKeptWorld(t, models.OperationRoleViewer, gqlctx.AgentInfo{})
	g1 := keptID("g1")
	for i := 0; i < 60; i++ {
		r := models.DistributionRecord{RecordID: keptID(fmt.Sprintf("big-r-%d", i)), OperationID: w.opID, GroupID: g1,
			FileID: keptID(fmt.Sprintf("big-f-%d", i)), FileName: fmt.Sprintf("%03d-%s", i, strings.Repeat("n", operationfiles.MaxNameLen-4)),
			StrategyID: keptID("s1"), Channel: fmt.Sprintf("http-%02d-%s", i, strings.Repeat("c", 40)), ChannelKind: "http",
			Outcome: models.DistributionGranted, Details: models.JSONMap{"headers": map[string]any{"user-agent": strings.Repeat("u", 3000)}}}
		r.CreateAt = w.at.Add(time.Duration(i) * time.Second)
		w.records = append(w.records, r)
	}
	res, err := handleFindDistributionRecords(ctx, s, findDistributionRecordsArgs{GroupID: g1.String(), Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	if len(got) > MaxResponseBytes || !strings.Contains(got, `"facets":{`) || !strings.Contains(got, "Truncated to fit the response budget") {
		t.Errorf("a first page with its facets: %d bytes, over the %d budget", len(got), MaxResponseBytes)
	}

	// The next page starts after the last record shown, not after the 50 the
	// resolver read: the ones cut are on it. (The fake's cursors are the
	// records' places.)
	p := res.Payload.(struct {
		page[distributionRecordView]
		Facets *distributionFacetsView `json:"facets,omitempty"`
	})
	if p.Returned == 0 || p.Returned >= 50 || p.NextCursor != fmt.Sprint(p.Returned-1) {
		t.Errorf("%d shown, next from %q", p.Returned, p.NextCursor)
	}
}

// What a strategy's state asks for.
func TestStrategyNotes(t *testing.T) {
	until := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	for _, c := range []struct {
		name string
		d    *model.DistributionStrategy
		want string
	}{
		{"serving", &model.DistributionStrategy{State: model.DistributionStrategyStateActive}, ""},
		{"past its end", &model.DistributionStrategy{State: model.DistributionStrategyStateExpired, ActiveUntil: &until}, "past activeUntil: update_distribution_strategy moves it"},
		{"used up", &model.DistributionStrategy{State: model.DistributionStrategyStateUsedUp}, "no downloads left: update_distribution_strategy with available_downloads gives it more"},
		{"a dead channel", &model.DistributionStrategy{State: model.DistributionStrategyStateActive, Distributor: &model.DistributionChannel{Status: "dead"}},
			"the channel instance is dead: core tells it nothing until it registers again"},
		{"its problems first", &model.DistributionStrategy{State: model.DistributionStrategyStateInactive,
			Problems: []*model.DistributionStrategyProblem{{Message: "it has no files: add some of the group's"}}},
			"its problems keep it from being distributed: change what they name"},
	} {
		if got := strategyNote(c.d); got != c.want {
			t.Errorf("%s: %q, wanted %q", c.name, got, c.want)
		}
	}
	// Problems read one to a line, under their key where they name one.
	got := problemTexts([]*model.DistributionStrategyProblem{{Key: strPtr("path"), Message: "is required"}, {Message: "it has no files"}, nil})
	if len(got) != 2 || got[0] != "path: is required" || got[1] != "it has no files" {
		t.Errorf("problems: %v", got)
	}
	if problemTexts(nil) != nil {
		t.Error("no problem is no list")
	}
}

// find_distribution_records lists a group's records, newest first, with who
// asked and how each came out, and (on the first page) the files and
// channels they name; its filters reach the resolver.
func TestFindDistributionRecords(t *testing.T) {
	s, w, ctx := newKeptWorld(t, models.OperationRoleViewer, gqlctx.AgentInfo{})
	g1, g2 := keptID("g1").String(), keptID("g2").String()
	f1 := keptID("f1").String()
	res, err := handleFindDistributionRecords(ctx, s, findDistributionRecordsArgs{GroupID: g1})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	wantsIn(t, got, `"returned":2`,
		`"id":"`+keptID("r2").String()+`","createdAt":"2026-12-09T10:01:00Z","outcome":"REFUSED","fileId":"`+f1+`","fileName":"implant.exe","strategyId":"`+keptID("s1").String()+
			`","channel":"http-1","channelKind":"http","reason":"USED_UP"`,
		`"id":"`+keptID("r1").String()+`","createdAt":"2026-12-09T10:00:00Z","outcome":"GRANTED","fileId":"`+f1+`","fileName":"implant.exe","strategyId":"`+keptID("s1").String()+
			`","channel":"http-1","channelKind":"http","downloadsLeft":1,"address":"203.0.113.7",`+
			`"details":"headers.user-agent=curl/8.5.0 method=GET path=/updates/setup.exe"`,
		`"facets":{"files":[{"fileId":"`+f1+`","fileName":"implant.exe","records":2}],"channels":[{"channel":"http-1","channelKind":"http","records":2}]}`)
	if strings.Index(got, `"id":"`+keptID("r2").String()+`"`) > strings.Index(got, `"id":"`+keptID("r1").String()+`"`) {
		t.Error("newest first")
	}
	if res.Summary != "listed the distribution records of tools (2 shown of 2)" {
		t.Errorf("summary %q", res.Summary)
	}

	// The filters, as the resolver takes them; the facets on the first page alone.
	res, err = handleFindDistributionRecords(ctx, s, findDistributionRecordsArgs{GroupID: g1, Outcome: "refused", FileIDs: []string{f1}, Channels: []string{"http-1"},
		Search: " curl "})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"returned":1`) || !strings.Contains(got, `"outcome":"REFUSED"`) {
		t.Errorf("filtered: %s", got)
	}
	want := repository.DistributionRecordFilter{Outcome: models.DistributionRefused, FileIDs: []uuid.UUID{keptID("f1")}, Channels: []string{"http-1"}, Search: "curl"}
	if fmt.Sprint(w.gotFilter) != fmt.Sprint(want) {
		t.Errorf("the filter: %+v, wanted %+v", w.gotFilter, want)
	}
	res, err = handleFindDistributionRecords(ctx, s, findDistributionRecordsArgs{GroupID: g1, Cursor: "1"})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); strings.Contains(got, `"facets"`) {
		t.Errorf("facets on a later page: %s", got)
	}

	res, err = handleFindDistributionRecords(ctx, s, findDistributionRecordsArgs{GroupID: g2})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"returned":0`, "no distribution record: each fetch of a strategy's file, granted or refused, shows here",
		`"facets":{"files":[],"channels":[]}`)
	_, err = handleFindDistributionRecords(ctx, s, findDistributionRecordsArgs{GroupID: g1, Outcome: "MAYBE"})
	refusals(t, err, `"MAYBE" is not an outcome; one of: GRANTED, REFUSED`)
	_, err = handleFindDistributionRecords(ctx, s, findDistributionRecordsArgs{GroupID: g1, FileIDs: []string{"nope"}})
	refusals(t, err, `file_ids: "nope" is not an id`)
	_, err = handleFindDistributionRecords(ctx, s, findDistributionRecordsArgs{GroupID: uuid.NewString()})
	refusals(t, err, "file group not found")
}

// A record's details are one line as the search matches them, cut where a
// pair ends when long; the facet lists are cut past a limit and say so.
func TestCutDetailsAndFacets(t *testing.T) {
	// 3000 bytes of four-byte pairs: the cut lands where a pair ends.
	cut, truncated := cutDetails(strings.Repeat("a=1 ", 600))
	if !truncated || len(cut) > recordDetailsShown || !strings.HasSuffix(cut, "a=1") || strings.Count(cut, "a=1") != 512 {
		t.Errorf("cut at %d bytes, %d pairs", len(cut), strings.Count(cut, "a=1"))
	}
	if whole, truncated := cutDetails("a=1 b=2"); truncated || whole != "a=1 b=2" {
		t.Errorf("a short one is kept whole: %q %v", whole, truncated)
	}
	// One pair with no space to cut at: cut where the limit is.
	if cut, truncated := cutDetails(strings.Repeat("x", 3000) + "=1"); !truncated || len(cut) != recordDetailsShown {
		t.Errorf("one long pair: %d bytes, %v", len(cut), truncated)
	}

	facets := &model.DistributionRecordFacets{}
	for i := 0; i < facetsShown+2; i++ {
		facets.Files = append(facets.Files, &model.DistributionRecordFileFacet{FileID: fmt.Sprint(i), FileName: "f", Records: 1})
		facets.Channels = append(facets.Channels, &model.DistributionRecordChannelFacet{Channel: fmt.Sprint(i), Records: 1})
	}
	v := toDistributionFacetsView(facets)
	if len(v.Files) != facetsShown || v.MoreFiles != 2 || len(v.Channels) != facetsShown || v.MoreChannels != 2 {
		t.Errorf("facets cut: %d (+%d) files, %d (+%d) channels", len(v.Files), v.MoreFiles, len(v.Channels), v.MoreChannels)
	}
}

// Who may keep a file or set a strategy, as for every write: a read-only key
// nothing, whatever else it allows; and every change needs an operator's
// role. A key that allows writes makes them all.
func TestOperationFileWriteGates(t *testing.T) {
	g1, g2 := keptID("g1").String(), keptID("g2").String()
	on := true
	changes := []struct {
		name string
		call func(ctx context.Context, s *Server) (toolResult, error)
	}{
		{"upload_operation_file", func(ctx context.Context, s *Server) (toolResult, error) {
			return invoke(ctx, s, "upload_operation_file", writeTool, uploadOperationFileArgs{Name: "x.txt", Content: "x"}, handleUploadOperationFile)
		}},
		{"rename_operation_file", func(ctx context.Context, s *Server) (toolResult, error) {
			return invoke(ctx, s, "rename_operation_file", writeTool, renameOperationFileArgs{FileID: keptID("f4").String(), Name: "x.txt"}, handleRenameOperationFile)
		}},
		{"move_operation_file", func(ctx context.Context, s *Server) (toolResult, error) {
			return invoke(ctx, s, "move_operation_file", writeTool, moveOperationFileArgs{FileID: keptID("f4").String(), GroupID: g1}, handleMoveOperationFile)
		}},
		{"delete_operation_file", func(ctx context.Context, s *Server) (toolResult, error) {
			return invoke(ctx, s, "delete_operation_file", writeTool, deleteOperationFileArgs{FileID: keptID("f1").String()}, handleDeleteOperationFile)
		}},
		{"rename_file_group", func(ctx context.Context, s *Server) (toolResult, error) {
			return invoke(ctx, s, "rename_file_group", writeTool, renameFileGroupArgs{GroupID: g1, Name: "tools 2"}, handleRenameFileGroup)
		}},
		{"delete_file_group", func(ctx context.Context, s *Server) (toolResult, error) {
			return invoke(ctx, s, "delete_file_group", writeTool, deleteFileGroupArgs{GroupID: g1}, handleDeleteFileGroup)
		}},
		{"create_distribution_strategy", func(ctx context.Context, s *Server) (toolResult, error) {
			return invoke(ctx, s, "create_distribution_strategy", writeTool, createDistributionStrategyArgs{GroupID: g2, FileIDs: []string{keptID("f3").String()},
				Channel: "http-1", AvailableDownloads: 1, Active: true}, handleCreateDistributionStrategy)
		}},
		{"update_distribution_strategy", func(ctx context.Context, s *Server) (toolResult, error) {
			return invoke(ctx, s, "update_distribution_strategy", writeTool, updateDistributionStrategyArgs{StrategyID: keptID("s1").String(), Active: &on}, handleUpdateDistributionStrategy)
		}},
		{"add_distribution_strategy_files", func(ctx context.Context, s *Server) (toolResult, error) {
			return invoke(ctx, s, "add_distribution_strategy_files", writeTool, distributionStrategyFilesArgs{StrategyID: keptID("s1").String(),
				FileIDs: []string{keptID("f3").String()}}, handleAddDistributionStrategyFiles)
		}},
		{"remove_distribution_strategy_files", func(ctx context.Context, s *Server) (toolResult, error) {
			return invoke(ctx, s, "remove_distribution_strategy_files", writeTool, distributionStrategyFilesArgs{StrategyID: keptID("s1").String(),
				FileIDs: []string{keptID("gone").String()}}, handleRemoveDistributionStrategyFiles)
		}},
		{"delete_distribution_strategy", func(ctx context.Context, s *Server) (toolResult, error) {
			return invoke(ctx, s, "delete_distribution_strategy", writeTool, deleteDistributionStrategyArgs{StrategyID: keptID("s2").String()}, handleDeleteDistributionStrategy)
		}},
	}
	for _, c := range []struct {
		name    string
		key     gqlctx.AgentInfo
		role    models.OperationRole
		refusal string
	}{
		{"a read-only key", gqlctx.AgentInfo{}, models.OperationRoleOperator, "read-only"},
		{"a key that allows commands alone", gqlctx.AgentInfo{AllowCommands: true}, models.OperationRoleOperator, "read-only"},
		{"a key that allows tunnels alone", gqlctx.AgentInfo{AllowTunnels: true}, models.OperationRoleOperator, "read-only"},
		{"a viewer's key, writes or not", gqlctx.AgentInfo{AllowWrites: true}, models.OperationRoleViewer, "role"},
	} {
		for _, ch := range changes {
			s, w, ctx := newKeptWorld(t, c.role, c.key)
			_, err := ch.call(ctx, s)
			if err == nil || !isRefusal(err) || !strings.Contains(err.Error(), c.refusal) || len(w.calls) != 0 {
				t.Errorf("%s: %s: %v (asked for %v)", c.name, ch.name, err, w.calls)
			}
		}
	}
	s, w, ctx := newKeptWorld(t, models.OperationRoleOperator, gqlctx.AgentInfo{AllowWrites: true})
	for _, ch := range changes {
		if _, err := ch.call(ctx, s); err != nil {
			t.Fatalf("%s: %v", ch.name, err)
		}
	}
	if len(w.calls) != len(changes) || w.calls[0] != "upload" || w.calls[len(w.calls)-1] != "delete_strategy" {
		t.Errorf("the changes that reached the resolver: %v, wanted %d", w.calls, len(changes))
	}

	// Each is registered as a write, so the dispatcher asks for writes before
	// any of them runs.
	surface := New(Deps{Logger: zap.NewNop()})
	t.Cleanup(surface.Close)
	for _, ch := range changes {
		registered := false
		for _, tool := range surface.tools {
			if tool.Name == ch.name {
				registered = tool.Write
			}
		}
		if !registered {
			t.Errorf("%s is not registered as a write", ch.name)
		}
	}
}

// upload_operation_file keeps a text file in a group, or in a new one named
// as asked or after the file; the file's text stays out of the audit row.
func TestUploadOperationFile(t *testing.T) {
	s, w, ctx := newKeptWorld(t, models.OperationRoleOperator, gqlctx.AgentInfo{AllowWrites: true})
	op, g2 := w.opID.String(), keptID("g2").String()
	res, err := handleUploadOperationFile(ctx, s, uploadOperationFileArgs{OperationID: op, Name: " report.md ", Content: "# Report\n"})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	if len(w.groups) != 3 || w.groups[2].Name != "report.md" || w.groups[2].Files != 1 || w.target.GroupID != uuid.Nil || w.target.GroupName != "report.md" {
		t.Errorf("a new group named after the file: %+v, target %+v", w.groups, w.target)
	}
	f := w.files[len(w.files)-1]
	sum := sha256.Sum256([]byte("# Report\n"))
	wantsIn(t, got, `"id":"`+f.FileID.String()+`","operationId":"`+op+`","groupId":"`+w.groups[2].GroupID.String()+`","name":"report.md","size":9,"sha256":"`+hex.EncodeToString(sum[:])+
		`","contentType":"text/plain; charset=utf-8",`+
		`"uploadedBy":"alice","createdAt":"2026-12-09T10:00:00Z","groupName":"report.md","note":"create_distribution_strategy hands it out by a channel; `+
		`read_operation_file reads it back, GET /api/v1/mcp/operation-files/`+f.FileID.String()+` downloads it"`)
	if string(w.bytes[f.FileID]) != "# Report\n" || w.actor.Type != "user" || w.actor.Name != "alice" || w.actor.ID == "" {
		t.Errorf("kept %q by %+v", w.bytes[f.FileID], w.actor)
	}
	if res.Summary != "uploaded the file report.md to report.md" {
		t.Errorf("summary %q", res.Summary)
	}

	_, err = handleUploadOperationFile(ctx, s, uploadOperationFileArgs{Name: "notes.txt", Content: "x", GroupName: "  "})
	if err != nil {
		t.Fatal(err)
	}
	if w.target.GroupName != "notes.txt" {
		t.Errorf("a blank group_name names the group after the file: %+v", w.target)
	}
	res, err = handleUploadOperationFile(ctx, s, uploadOperationFileArgs{Name: "notes.txt", Content: "x", GroupID: g2})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"groupId":"`+g2+`","name":"notes.txt","size":1,"sha256":"`, `"groupName":"loot"`)
	if res.Summary != "uploaded the file notes.txt to loot" {
		t.Errorf("summary %q", res.Summary)
	}
	_, err = handleUploadOperationFile(ctx, s, uploadOperationFileArgs{Name: "notes.txt", Content: "x", GroupName: "dropped"})
	if err != nil {
		t.Fatal(err)
	}
	if w.target.GroupName != "dropped" {
		t.Errorf("a new group as named: %+v", w.target)
	}

	for _, c := range []struct {
		name string
		args uploadOperationFileArgs
		want string
	}{
		{"no name", uploadOperationFileArgs{Content: "x"}, "name is required"},
		{"both", uploadOperationFileArgs{Name: "x.txt", GroupID: g2, GroupName: "new"}, "one of the two"},
		{"a bad group id", uploadOperationFileArgs{Name: "x.txt", GroupID: "g2"}, "is not a group id"},
	} {
		_, err = handleUploadOperationFile(ctx, s, c.args)
		refusals(t, err, c.want)
	}
	// Another operation, or none: not this key's to keep a file in.
	if err := invokeUploadFile(ctx, s, uploadOperationFileArgs{Name: "x.txt"}, uuid.NewString()); err == nil || isRefusal(err) {
		t.Errorf("an operation the key is not in: %v", err)
	}

	// What the service refuses comes back as the refusal it is.
	for _, c := range []struct {
		err  error
		want string
	}{
		{&operationfiles.NameError{Reason: "a file's name holds no slashes"}, "a file's name holds no slashes"},
		{operationfiles.ErrTooLarge, "over the largest an upload takes"},
		{operationfiles.ErrGroupGone, "the group is gone"},
	} {
		w.putErr = c.err
		_, err = handleUploadOperationFile(ctx, s, uploadOperationFileArgs{Name: "x.txt", GroupID: g2})
		if err == nil || !isRefusal(err) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: %v", c.err, err)
		}
	}
	w.putErr = errors.New("the store is down")
	if _, err = handleUploadOperationFile(ctx, s, uploadOperationFileArgs{Name: "x.txt"}); err == nil || isRefusal(err) || !strings.Contains(err.Error(), "failed to keep the file") {
		t.Errorf("a fault is an error: %v", err)
	}

	args := uploadOperationFileArgs{Name: "report.md", Content: "# Report\n", GroupID: g2}
	audit := mustJSON(t, auditForm(args))
	if strings.Contains(audit, "# Report") || strings.Contains(audit, "content") || !strings.Contains(audit, `"size_bytes":9`) || !strings.Contains(audit, `"group_id":"`+g2+`"`) {
		t.Errorf("the audit row: %s", audit)
	}
}

// invokeUploadFile runs upload_operation_file through the dispatcher, so the
// operation's scope is checked as it is for a call.
func invokeUploadFile(ctx context.Context, s *Server, args uploadOperationFileArgs, operationID string) error {
	args.OperationID = operationID
	_, err := invoke(ctx, s, "upload_operation_file", writeTool, args, handleUploadOperationFile)
	return err
}

// A file is renamed, moved and deleted, a group renamed and deleted; what
// goes with a delete or a move is said.
func TestFileChanges(t *testing.T) {
	s, w, ctx := newKeptWorld(t, models.OperationRoleOperator, gqlctx.AgentInfo{AllowWrites: true})
	op, g1, g2 := w.opID.String(), keptID("g1").String(), keptID("g2").String()
	f1, f2, f3, f4 := keptID("f1").String(), keptID("f2").String(), keptID("f3").String(), keptID("f4").String()

	res, err := handleRenameOperationFile(ctx, s, renameOperationFileArgs{FileID: f2, Name: " readme.txt "})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"id":"`+f2+`","operationId":"`+op+`","groupId":"`+g1+`","name":"readme.txt","size":37,"sha256":"`+w.file(keptID("f2")).SHA256+`","contentType":"text/plain"`)
	if res.Summary != "renamed the file notes.txt to readme.txt" || w.got != "readme.txt" {
		t.Errorf("%q %v", res.Summary, w.got)
	}
	_, err = handleRenameOperationFile(ctx, s, renameOperationFileArgs{FileID: f2, Name: "a/b"})
	refusals(t, err, "a file's name holds no slashes")
	_, err = handleRenameOperationFile(ctx, s, renameOperationFileArgs{FileID: f2, Name: " "})
	refusals(t, err, "name is required")
	_, err = handleRenameOperationFile(ctx, s, renameOperationFileArgs{FileID: uuid.NewString(), Name: "x"})
	refusals(t, err, "file not found")

	// Moved out of the group it was the only file of: the group goes with it.
	res, err = handleMoveOperationFile(ctx, s, moveOperationFileArgs{FileID: f4, GroupID: g1})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"groupId":"`+g1+`","name":"hashes.txt"`, `"groupName":"tools"`,
		`"notes":["it was the only file in loot: the group went with it"]`)
	if res.Summary != "moved the file hashes.txt to tools" || w.got != g1 {
		t.Errorf("%q %v", res.Summary, w.got)
	}
	_, err = handleMoveOperationFile(ctx, s, moveOperationFileArgs{FileID: f2, GroupID: g1})
	refusals(t, err, "the file is already in tools")
	_, err = handleMoveOperationFile(ctx, s, moveOperationFileArgs{FileID: f2, GroupID: uuid.NewString()})
	refusals(t, err, "file group not found")

	// A file two strategies hold; one of them holds it alone.
	w.strategies = append(w.strategies, models.DistributionStrategy{StrategyID: keptID("s9"), GroupID: keptID("g1"), Files: []models.StrategyFile{{FileID: keptID("f1")}}})
	res, err = handleDeleteOperationFile(ctx, s, deleteOperationFileArgs{FileID: f1})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"deleted":true,"fileId":"`+f1+`"`,
		`"notes":["2 distribution strategies of tools held it, and hold it no more; one is left with no file, serving nothing until it is given one"]`)
	if res.Summary != "deleted the file implant.exe" {
		t.Errorf("summary %q", res.Summary)
	}

	// One strategy holds it, and it alone: left with no file, it serves nothing.
	res, err = handleDeleteOperationFile(ctx, s, deleteOperationFileArgs{FileID: f3})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"fileId":"`+f3+`"`,
		`"notes":["one distribution strategy of tools held it, and holds it no more; one is left with no file, serving nothing until it is given one"]`)
	_, err = handleDeleteOperationFile(ctx, s, deleteOperationFileArgs{FileID: f1})
	refusals(t, err, "file not found")

	res, err = handleRenameFileGroup(ctx, s, renameFileGroupArgs{GroupID: g2, Name: " old loot "})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"id":"`+g2+`","operationId":"`+op+`","name":"old loot","files":0,"size":0,"createdBy":"alice"`)
	if res.Summary != "renamed the file group loot to old loot" {
		t.Errorf("summary %q", res.Summary)
	}
	_, err = handleRenameFileGroup(ctx, s, renameFileGroupArgs{GroupID: g2, Name: ""})
	refusals(t, err, "name is required")
	_, err = handleRenameFileGroup(ctx, s, renameFileGroupArgs{GroupID: uuid.NewString(), Name: "x"})
	refusals(t, err, "file group not found")

	res, err = handleDeleteFileGroup(ctx, s, deleteFileGroupArgs{GroupID: g2})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"deleted":true,"group":{"id":"`+g2+`","operationId":"`+op+`","name":"old loot","files":0,"size":0,"createdBy":"alice",`,
		`"notes":["its files went with it, for good, and its distribution strategies and records"]`)
	if len(w.groups) != 1 || res.Summary != "deleted the file group old loot" {
		t.Errorf("groups %d, summary %q", len(w.groups), res.Summary)
	}
	_, err = handleDeleteFileGroup(ctx, s, deleteFileGroupArgs{GroupID: g2})
	refusals(t, err, "file group not found")

	// A failure of the resolver is an error, not a silent success.
	w.err = errors.New("database down")
	if _, err = handleRenameOperationFile(ctx, s, renameOperationFileArgs{FileID: f4, Name: "x.png"}); err == nil || isRefusal(err) {
		t.Errorf("a fault: %v", err)
	}
}

// create_distribution_strategy gives a group a strategy of some of its
// files; what the resolver is given is what was sent, trimmed and in its
// terms, and a param that does not fit comes back naming each.
func TestCreateDistributionStrategy(t *testing.T) {
	s, w, ctx := newKeptWorld(t, models.OperationRoleOperator, gqlctx.AgentInfo{AllowWrites: true})
	op, g2 := w.opID.String(), w.groups[1].GroupID.String()
	f4, f3 := keptID("f4").String(), keptID("f3").String()
	until := "2099-12-31T00:00:00Z"
	perFile := 2
	res, err := handleCreateDistributionStrategy(ctx, s, createDistributionStrategyArgs{GroupID: g2, FileIDs: []string{f4, f3}, Rolling: " sequential ",
		PerFile: &perFile, Rules: []distributionRuleArgs{{Path: " headers.user-agent ", Op: "contains", Value: " curl "}, {Path: "address", Op: "in_network", Value: "10.0.0.0/8"}},
		RulesMatch: "any", Channel: " http-1 ", Params: map[string]any{"path": "/tools/x.exe"}, AvailableDownloads: 5, Active: true, ActiveUntil: until})
	if err != nil {
		t.Fatal(err)
	}
	in, ok := w.got.(model.DistributionStrategyInput)
	if !ok {
		t.Fatalf("the resolver was given %T", w.got)
	}
	for _, c := range []struct {
		what     string
		ok       bool
		received string
		wanted   string
	}{
		{"files", fmt.Sprint(in.FileIds) == fmt.Sprint([]string{f4, f3}), fmt.Sprint(in.FileIds), f4 + " " + f3},
		{"rolling", string(in.Rolling) == "SEQUENTIAL", string(in.Rolling), "SEQUENTIAL"},
		{"the share", in.PerFile != nil && *in.PerFile == 2, fmt.Sprint(in.PerFile), "2"},
		{"the first rule", len(in.Rules) == 2 && in.Rules[0].Path == "headers.user-agent" && in.Rules[0].Op == model.DistributionRuleOpContains && deref(in.Rules[0].Value) == " curl ",
			fmt.Sprint(in.Rules), `headers.user-agent CONTAINS " curl "`},
		{"the second rule", len(in.Rules) == 2 && in.Rules[1].Op == model.DistributionRuleOpInNetwork && deref(in.Rules[1].Value) == "10.0.0.0/8", fmt.Sprint(in.Rules), "address IN_NETWORK 10.0.0.0/8"},
		{"how the rules combine", in.RulesMatch != nil && *in.RulesMatch == model.DistributionRulesMatchAny, fmt.Sprint(in.RulesMatch), "ANY"},
		{"the channel", in.Channel == "http-1", in.Channel, "http-1"},
		{"the params", fmt.Sprint(in.Params) == fmt.Sprint(map[string]any{"path": "/tools/x.exe"}), fmt.Sprint(in.Params), "path:/tools/x.exe"},
		{"the downloads", in.AvailableDownloads == 5, fmt.Sprint(in.AvailableDownloads), "5"},
		{"on", in.Active, fmt.Sprint(in.Active), "true"},
		{"the end", in.ActiveUntil != nil && *in.ActiveUntil == until, fmt.Sprint(in.ActiveUntil), until},
	} {
		if !c.ok {
			t.Errorf("%s: got %s, wanted %s", c.what, c.received, c.wanted)
		}
	}
	d := w.strategies[len(w.strategies)-1]
	wantsIn(t, mustJSON(t, res.Payload), `"id":"`+d.StrategyID.String()+`","groupId":"`+g2+`","operationId":"`+op+`","files":[{"fileId":"`+f4+`","grants":0,"name":"hashes.txt"},{"fileId":"`+f3+
		`","grants":0,"name":"logo.png"}],"rolling":"SEQUENTIAL","perFile":2,"granted":0,"rules":[{"path":"headers.user-agent","op":"CONTAINS","value":" curl "},{"path":"address","op":"IN_NETWORK","value":"10.0.0.0/8"}],`+
		`"rulesMatch":"ANY","channel":"http-1","channelStatus":"registered","params":{"path":"/tools/x.exe"},"availableDownloads":5,"active":true,"activeUntil":"`+until+
		`","state":"ACTIVE","createdBy":"alice"`)
	if res.Summary != "created a distribution strategy of 2 files by http-1 for loot" {
		t.Errorf("summary %q", res.Summary)
	}

	// Defaults: in turn, all the rules, no end, no params set.
	res, err = handleCreateDistributionStrategy(ctx, s, createDistributionStrategyArgs{GroupID: g2, FileIDs: []string{f4}, Channel: "http-2", AvailableDownloads: 0, Active: false})
	if err != nil {
		t.Fatal(err)
	}
	in = w.got.(model.DistributionStrategyInput)
	if in.Rolling != "" || in.RulesMatch != nil || in.Params != nil || in.ActiveUntil != nil || len(in.Rules) != 0 || in.PerFile != nil {
		t.Errorf("the defaults: %+v", in)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"rolling":"IN_TURN","granted":0,"channel":"http-2","channelStatus":"dead","params":{},"availableDownloads":0,"active":false,"state":"INACTIVE",`+
		`"note":"turned off: update_distribution_strategy with active true turns it on"`)
	if res.Summary != "created a distribution strategy of one file by http-2 for loot" {
		t.Errorf("summary %q", res.Summary)
	}

	for _, c := range []struct {
		name string
		args createDistributionStrategyArgs
		want string
	}{
		{"no file", createDistributionStrategyArgs{Channel: "http-1"}, "file_ids: one of the group's files at least"},
		{"a bad file id", createDistributionStrategyArgs{FileIDs: []string{"nope"}, Channel: "http-1"}, `file_ids: "nope" is not an id`},
		{"no channel", createDistributionStrategyArgs{FileIDs: []string{f4}}, "channel is required"},
		{"fewer than no downloads", createDistributionStrategyArgs{FileIDs: []string{f4}, Channel: "http-1", AvailableDownloads: -1}, "available_downloads is 0 or more"},
	} {
		c.args.GroupID = g2
		_, err = handleCreateDistributionStrategy(ctx, s, c.args)
		refusals(t, err, c.want)
	}
	_, err = handleCreateDistributionStrategy(ctx, s, createDistributionStrategyArgs{GroupID: uuid.NewString(), FileIDs: []string{f4}, Channel: "http-1"})
	refusals(t, err, "file group not found")

	// A param the channel does not take: each problem, under its key.
	w.err = &gqlerror.Error{Message: "path: is required", Extensions: map[string]any{"code": apierr.CodeBadInput,
		"problems": map[string]string{"save_as": "at most 255 bytes", "path": "is required"}}}
	_, err = handleCreateDistributionStrategy(ctx, s, createDistributionStrategyArgs{GroupID: g2, FileIDs: []string{f4}, Channel: "http-1"})
	refusals(t, err, "path: is required: path: is required; save_as: at most 255 bytes")
}

// update_distribution_strategy changes only what is sent; what is left out
// stays as it was. Rules and params replace, [] and {} meaning none.
func TestUpdateDistributionStrategy(t *testing.T) {
	s, w, ctx := newKeptWorld(t, models.OperationRoleOperator, gqlctx.AgentInfo{AllowWrites: true})
	op, g1 := w.opID.String(), keptID("g1").String()
	s1, s3 := keptID("s1").String(), keptID("s3").String()
	f2, f3 := keptID("f2").String(), keptID("f3").String()
	off, more, noEnd, perFile, on, downloads := false, 10, "", 3, true, 5
	res, err := handleUpdateDistributionStrategy(ctx, s, updateDistributionStrategyArgs{StrategyID: s1, Active: &off, AvailableDownloads: &more,
		ActiveUntil: &noEnd, FileIDs: []string{f3, f2}})
	if err != nil {
		t.Fatal(err)
	}
	p, ok := w.got.(model.DistributionStrategyPatch)
	if !ok {
		t.Fatalf("the resolver was given %T", w.got)
	}
	if p.Active == nil || *p.Active || p.AvailableDownloads == nil || *p.AvailableDownloads != 10 || p.ActiveUntil == nil || *p.ActiveUntil != "" ||
		fmt.Sprint(p.FileIds) != fmt.Sprint([]string{f3, f2}) || p.Rolling != nil || p.PerFile != nil || p.Rules != nil || p.RulesMatch != nil || p.Channel != nil || p.Params != nil {
		t.Fatalf("what the resolver was given: %+v", p)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"id":"`+s1+`","groupId":"`+g1+`","operationId":"`+op+`","files":[{"fileId":"`+f3+
		`","grants":0,"name":"logo.png"},{"fileId":"`+f2+`","grants":0,"name":"notes.txt"}],"rolling":"IN_TURN","granted":3,"channel":"http-1","channelStatus":"registered",`+
		`"params":{"path":"/updates/setup.exe"},"availableDownloads":10,"active":false,"state":"INACTIVE","note":"turned off: update_distribution_strategy with active true turns it on"`)
	if !strings.Contains(res.Summary, "updated distribution strategy") {
		t.Errorf("summary %q", res.Summary)
	}

	// Rules replaced by none, params replaced by none set, an end set, a
	// sequential share, another channel.
	res, err = handleUpdateDistributionStrategy(ctx, s, updateDistributionStrategyArgs{StrategyID: s3, Rules: []distributionRuleArgs{}, Params: map[string]any{},
		Rolling: "SEQUENTIAL", PerFile: &perFile, Active: &on, AvailableDownloads: &downloads, ActiveUntil: ptr("2099-06-01T12:00:00+02:00"), Channel: "http-2"})
	if err != nil {
		t.Fatal(err)
	}
	p = w.got.(model.DistributionStrategyPatch)
	if p.Rules == nil || len(p.Rules) != 0 || p.Params == nil || fmt.Sprint(p.Params) != "map[]" || *p.Rolling != model.DistributionRollingSequential || *p.PerFile != 3 ||
		deref(p.ActiveUntil) != "2099-06-01T12:00:00+02:00" || deref(p.Channel) != "http-2" || p.FileIds != nil {
		t.Errorf("what the resolver was given: %+v", p)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"rolling":"SEQUENTIAL","perFile":3,"granted":0,"channel":"http-2","channelStatus":"dead","params":{},"availableDownloads":5,"active":true,"activeUntil":"2099-06-01T10:00:00Z","state":"ACTIVE",`+
		`"note":"the channel instance is dead: core tells it nothing until it registers again"`)

	_, err = handleUpdateDistributionStrategy(ctx, s, updateDistributionStrategyArgs{StrategyID: s1})
	refusals(t, err, "nothing to change")
	_, err = handleUpdateDistributionStrategy(ctx, s, updateDistributionStrategyArgs{StrategyID: s1, AvailableDownloads: ptr(-1)})
	refusals(t, err, "available_downloads is 0 or more")
	_, err = handleUpdateDistributionStrategy(ctx, s, updateDistributionStrategyArgs{StrategyID: uuid.NewString(), Active: &off})
	refusals(t, err, "distribution strategy not found")
	_, err = handleUpdateDistributionStrategy(ctx, s, updateDistributionStrategyArgs{StrategyID: "nope", Active: &off})
	refusals(t, err, "not a strategy id")
	_, err = handleUpdateDistributionStrategy(ctx, s, updateDistributionStrategyArgs{StrategyID: s1, FileIDs: []string{"nope"}})
	refusals(t, err, `file_ids: "nope" is not an id`)
	w.err = notFoundErr("the distribution strategy is gone")
	_, err = handleUpdateDistributionStrategy(ctx, s, updateDistributionStrategyArgs{StrategyID: s1, Active: &off})
	refusals(t, err, "the distribution strategy is gone")
}

// Files are added to a strategy after those it holds, and taken out; a
// strategy is deleted, its files staying.
func TestStrategyFilesAndDelete(t *testing.T) {
	s, w, ctx := newKeptWorld(t, models.OperationRoleOperator, gqlctx.AgentInfo{AllowWrites: true})
	s1, s2, s3 := keptID("s1").String(), keptID("s2").String(), keptID("s3").String()
	f3, gone := keptID("f3").String(), keptID("gone").String()
	res, err := handleAddDistributionStrategyFiles(ctx, s, distributionStrategyFilesArgs{StrategyID: s1, FileIDs: []string{f3}})
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(w.got) != fmt.Sprint([]string{f3}) || w.calls[len(w.calls)-1] != "add_files" {
		t.Errorf("what the resolver was given: %v", w.got)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"files":[{"fileId":"`+keptID("f1").String()+`","grants":3,"name":"implant.exe"},{"fileId":"`+gone+
		`","grants":0,"missing":true},{"fileId":"`+f3+`","grants":0,"name":"logo.png"}]`)
	if !strings.Contains(res.Summary, "added one file to the distribution strategy") {
		t.Errorf("summary %q", res.Summary)
	}
	_, err = handleAddDistributionStrategyFiles(ctx, s, distributionStrategyFilesArgs{StrategyID: s1})
	refusals(t, err, "file_ids: the files to add")

	res, err = handleRemoveDistributionStrategyFiles(ctx, s, distributionStrategyFilesArgs{StrategyID: s1, FileIDs: []string{gone}})
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(w.got) != fmt.Sprint([]string{gone}) || w.calls[len(w.calls)-1] != "remove_files" {
		t.Errorf("what the resolver was given: %v", w.got)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"files":[{"fileId":"`+keptID("f1").String()+`","grants":3,"name":"implant.exe"},{"fileId":"`+f3+`","grants":0,"name":"logo.png"}]`)
	_, err = handleRemoveDistributionStrategyFiles(ctx, s, distributionStrategyFilesArgs{StrategyID: s3, FileIDs: []string{f3}})
	refusals(t, err, "a strategy hands out one file at least: delete it to take them all out")
	_, err = handleRemoveDistributionStrategyFiles(ctx, s, distributionStrategyFilesArgs{StrategyID: uuid.NewString(), FileIDs: []string{f3}})
	refusals(t, err, "distribution strategy not found")

	res, err = handleDeleteDistributionStrategy(ctx, s, deleteDistributionStrategyArgs{StrategyID: s2})
	if err != nil {
		t.Fatal(err)
	}
	wantsIn(t, mustJSON(t, res.Payload), `"deleted":true,"strategyId":"`+s2+`","notes":["its files stay in the group"]`)
	if w.strategy(keptID("s2")) != nil || w.file(keptID("f2")) == nil || res.Summary != "deleted a distribution strategy" {
		t.Errorf("deleted: %v, the file stays: %v, summary %q", w.strategy(keptID("s2")), w.file(keptID("f2")), res.Summary)
	}
	_, err = handleDeleteDistributionStrategy(ctx, s, deleteDistributionStrategyArgs{StrategyID: s2})
	refusals(t, err, "distribution strategy not found")
}

// A strategy's param problems, a message by key, read as one refusal naming
// each; the builds' shape still reads.
func TestProblemLinesByKeys(t *testing.T) {
	if got := strings.Join(problemLines(map[string]string{"save_as": "too long", "path": "is required"}), "; "); got != "path: is required; save_as: too long" {
		t.Errorf("by key: %q", got)
	}
	if got := problemLines([]map[string]any{{"key": "values.url", "message": "not a URL"}, {"message": "none"}}); len(got) != 2 || got[0] != "values.url: not a URL" || got[1] != "none" {
		t.Errorf("the builds' shape: %v", got)
	}
	if problemLines("nothing") != nil || problemLines(nil) != nil {
		t.Error("another shape has no lines")
	}
}

// A kept file goes up as raw bytes, gated as upload_operation_file: an agent
// key that allows writes and an operator's role. It answers the file and
// the group it went into, as the tool does.
func TestOperationFileUploadHTTP(t *testing.T) {
	key := testAgentKey(models.OperationRoleOperator, true)
	s, w := newKeptBytesServer(t, key)
	r := keptBytesRouter(s, key)
	opID, g2 := w.opID.String(), keptID("g2").String()
	raw := []byte("PK\x00\x03zip bytes") // 13 bytes

	if res := postOperationFile(t, r, "/anon/operation-files", opID, "", "", "tool.zip", raw); res.Code != http.StatusForbidden {
		t.Errorf("no agent key: %d %s", res.Code, res.Body)
	}
	if res := postOperationFile(t, r, "/mcp/operation-files", opID, "", "", "", raw); res.Code != http.StatusBadRequest || !strings.Contains(res.Body.String(), "file is required") {
		t.Errorf("no file: %d %s", res.Code, res.Body)
	}
	key.AllowWrites = false
	if res := postOperationFile(t, r, "/mcp/operation-files", opID, "", "", "tool.zip", raw); res.Code != http.StatusUnprocessableEntity || !strings.Contains(res.Body.String(), "read-only") || len(w.calls) != 0 {
		t.Errorf("a read-only key: %d %s (%v)", res.Code, res.Body, w.calls)
	}
	key.AllowWrites = true

	// The operation id may be left out by a key scoped to one operation.
	res := postOperationFile(t, r, "/mcp/operation-files", "", "", "dropped", "tool.zip", raw)
	if res.Code != http.StatusCreated {
		t.Fatalf("uploaded: %d %s", res.Code, res.Body)
	}
	f := w.files[len(w.files)-1]
	if len(w.groups) != 3 || w.groups[2].Name != "dropped" || string(w.bytes[f.FileID]) != string(raw) || f.Name != "tool.zip" ||
		*w.actor != (models.ModuleActor{Type: "user", ID: key.UserID.String(), Name: "alice"}) {
		t.Errorf("kept: %+v in %+v by %+v", f, w.groups[2], w.actor)
	}
	wantsIn(t, res.Body.String(), `"name":"tool.zip","size":13`, `"groupName":"dropped","note":"create_distribution_strategy hands it out`)

	res = postOperationFile(t, r, "/mcp/operation-files", opID, g2, "", "tool.zip", raw)
	if res.Code != http.StatusCreated || !strings.Contains(res.Body.String(), `"groupName":"loot"`) || w.files[len(w.files)-1].GroupID != keptID("g2") {
		t.Errorf("into a group: %d %s", res.Code, res.Body)
	}
	// No group named: one is made, named after the file; a path keeps its last part.
	res = postOperationFile(t, r, "/mcp/operation-files", opID, "", "", "../../etc/passwd", []byte("root:x:0:0"))
	if res.Code != http.StatusCreated {
		t.Fatalf("uploaded: %d %s", res.Code, res.Body)
	}
	f = w.files[len(w.files)-1]
	if f.Name != "passwd" || w.groups[len(w.groups)-1].Name != "passwd" {
		t.Errorf("a path for a name: %+v in %+v", f, w.groups[len(w.groups)-1])
	}

	for _, c := range []struct {
		err  error
		code int
		want string
	}{
		{&operationfiles.NameError{Reason: "a file's name holds no control characters"}, http.StatusUnprocessableEntity, "control characters"},
		{operationfiles.ErrGroupGone, http.StatusNotFound, "the group is gone"},
	} {
		w.putErr = c.err
		if res := postOperationFile(t, r, "/mcp/operation-files", opID, g2, "", "tool.zip", raw); res.Code != c.code || !strings.Contains(res.Body.String(), c.want) {
			t.Errorf("%v: %d %s", c.err, res.Code, res.Body)
		}
	}
	w.putErr, w.maxSize = nil, 5
	if res := postOperationFile(t, r, "/mcp/operation-files", opID, "", "", "tool.zip", raw); res.Code != http.StatusRequestEntityTooLarge || !strings.Contains(res.Body.String(), "the limit is 5") {
		t.Errorf("too large: %d %s", res.Code, res.Body)
	}
}

// A kept file comes down whole for any key that may see its operation, a
// read-only one too: recorded as a read, served as an attachment.
func TestOperationFileDownloadHTTP(t *testing.T) {
	key := testAgentKey(models.OperationRoleViewer, false)
	s, w := newKeptBytesServer(t, key)
	r := keptBytesRouter(s, key)
	f2 := keptID("f2").String()

	if res := getArtifact(t, r, "/anon/operation-files/"+f2); res.Code != http.StatusForbidden {
		t.Errorf("no agent key: %d %s", res.Code, res.Body)
	}
	if res := getArtifact(t, r, "/mcp/operation-files/nope"); res.Code != http.StatusUnprocessableEntity || !strings.Contains(res.Body.String(), "not a file id") {
		t.Errorf("a bad id: %d %s", res.Code, res.Body)
	}
	if res := getArtifact(t, r, "/mcp/operation-files/"+uuid.NewString()); res.Code != http.StatusNotFound || !strings.Contains(res.Body.String(), "file not found") {
		t.Errorf("unknown: %d %s", res.Code, res.Body)
	}
	res := getArtifact(t, r, "/mcp/operation-files/"+f2)
	if res.Code != http.StatusOK || res.Body.String() != "line one\nFirefox was here\nline three\n" {
		t.Fatalf("downloaded: %d %q", res.Code, res.Body)
	}
	f := w.file(keptID("f2"))
	for header, want := range map[string]string{
		"Content-Type":        "application/octet-stream",
		"Content-Disposition": `attachment; filename="notes.txt"`,
		"Content-Length":      "37",
		"Etag":                `"` + f.SHA256 + `"`,
		"Cache-Control":       "private, no-store",
	} {
		if got := res.Header().Get(header); got != want {
			t.Errorf("%s: %q, wanted %q", header, got, want)
		}
	}
}

// Through the transport, as a model calls it: upload_operation_file takes a
// file's text in the call, gated as a write.
func TestHandler_UploadOperationFileDecodesItsArguments(t *testing.T) {
	key := testAgentKey(models.OperationRoleOperator, true)
	base, w, _ := newKeptWorldOf(t, key.UserID, models.OperationRoleOperator, gqlctx.AgentInfo{AllowWrites: true})
	key.OperationScopes = []uuid.UUID{w.opID}
	s := New(Deps{Logger: zap.NewNop(), Cache: newMemCache(), OperationRepo: base.deps.OperationRepo, OperationFiles: w, OperationFileBytes: w})
	t.Cleanup(s.Close)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/mcp", func(c *gin.Context) {
		c.Set("userID", key.UserID.String())
		c.Set("username", "alice")
		c.Set("roles", []string{"user"})
		c.Set(middleware.AgentAuthFlag, true)
		c.Set(middleware.AgentInfoKey, key)
		c.Next()
	}, s.Handler())
	post(t, r, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},`+
		`"clientInfo":{"name":"test","version":"1"}}}`)
	call := func(args string) string {
		return strings.ReplaceAll(post(t, r, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"upload_operation_file","arguments":`+
			args+`}}`).Body.String(), "\\", "")
	}
	args := `{"operation_id":"` + w.opID.String() + `","group_id":"` + keptID("g2").String() + `","name":"report.md","content":"# Report\n"}`

	key.AllowWrites = false
	if out := call(args); !strings.Contains(out, `"isError":true`) || !strings.Contains(out, "read-only") || len(w.calls) != 0 {
		t.Fatalf("a read-only key: %s (%v)", out, w.calls)
	}
	key.AllowWrites = true
	out := call(args)
	if strings.Contains(out, `"isError":true`) || !strings.Contains(out, `"name":"report.md","size":9`) || !strings.Contains(out, `"groupName":"loot"`) {
		t.Fatalf("%s", out)
	}
	f := w.files[len(w.files)-1]
	if string(w.bytes[f.FileID]) != "# Report\n" || f.GroupID != keptID("g2") {
		t.Errorf("kept %q in %s", w.bytes[f.FileID], f.GroupID)
	}
}
