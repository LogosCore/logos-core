package resolver

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/regbrowser"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/taskdata"
)

// TaskRegBrowser reads Windows registry snapshots (regbrowser.Service).
type TaskRegBrowser interface {
	Scopes(ctx context.Context, op uuid.UUID, machine string) ([]models.RegHKCUScope, error)
	MachineMeta(ctx context.Context, op uuid.UUID, machine string) (*models.RegMachineMeta, error)
	ResolveHKCUScope(ctx context.Context, op uuid.UUID, machine, user string) (string, error)
	Key(ctx context.Context, op uuid.UUID, machine, scopeKey, path string) (*models.RegKeyEntry, error)
	Keys(ctx context.Context, op uuid.UUID, machine, scopeKey, parentPath string, q repository.RegKeyQuery) ([]models.RegKeyEntry, string, error)
	Values(ctx context.Context, op uuid.UUID, machine, scopeKey, keyPath string, q repository.RegValueQuery) ([]models.RegValueEntry, string, error)
	Search(ctx context.Context, op uuid.UUID, machine, scopeKey, rootPath, query string, showDeleted bool, after string, first int64) ([]repository.RegSearchHit, string, error)
	DeleteTree(ctx context.Context, op uuid.UUID, machine, requestedScope, rawPath string) (scopeKey, normPath string, deletedKeys, deletedValues int64, err error)
}

func (r *minionTaskResolver) regMachineOf(ctx context.Context, sessionID string) (*models.MinionSession, string, []models.MinionSession, error) {
	if r.regBrowser == nil || r.fileBrowser == nil {
		return nil, "", nil, fmt.Errorf("the registry browser is not running")
	}
	return r.machineOf(ctx, sessionID)
}

func (r *minionTaskResolver) RegistryBrowser(ctx context.Context, sessionID string) (*model.RegMachine, error) {
	_, key, sessions, err := r.regMachineOf(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	winSessions := make([]*model.RegMachineSession, 0, len(sessions))
	var opID uuid.UUID
	now := time.Now().UTC()
	for i := range sessions {
		s := &sessions[i]
		if s.Hello.OS != "windows" {
			continue
		}
		opID = s.OperationID
		state := "OPEN"
		if s.Closed(now) {
			state = "CLOSED"
		}
		var actingUser *string
		if s.Acting != nil && s.Acting.User != "" {
			u := s.Acting.User
			actingUser = &u
		}
		winSessions = append(winSessions, &model.RegMachineSession{
			ID:         s.SessionID.String(),
			Number:     int(s.Number),
			Host:       strPtr(s.Hello.Host),
			User:       strPtr(s.Hello.User),
			ActingUser: actingUser,
			State:      state,
			LastSeenAt: taskTime(s.LastSeenAt),
		})
	}
	var scopesModel []*model.RegHKCUScope
	var usersListedAt *string
	var usersListedBy *model.FsTaskRef
	if opID != uuid.Nil {
		scopes, err := r.regBrowser.Scopes(ctx, opID, key)
		if err != nil {
			return nil, err
		}
		scopesModel = make([]*model.RegHKCUScope, 0, len(scopes))
		for _, sc := range scopes {
			scopesModel = append(scopesModel, &model.RegHKCUScope{
				ScopeKey:    sc.ScopeKey,
				User:        strPtr(sc.User),
				Sid:         strPtr(sc.SID),
				ProfilePath: strPtr(sc.ProfilePath),
				Loaded:      sc.Loaded,
				LastSeenAt:  sc.LastSeenAt.UTC().Format(time.RFC3339Nano),
			})
		}
		meta, err := r.regBrowser.MachineMeta(ctx, opID, key)
		if err != nil {
			return nil, err
		}
		if meta != nil {
			usersListedAt = taskTime(meta.UsersListedAt)
			usersListedBy = fsRefModel(meta.UsersListedBy)
		}
	}
	return &model.RegMachine{
		Key:           key,
		Sessions:      winSessions,
		Scopes:        scopesModel,
		UsersListedAt: usersListedAt,
		UsersListedBy: usersListedBy,
	}, nil
}

func (r *minionTaskResolver) RegistryBrowserKeys(ctx context.Context, sessionID, parentPath string, hkcuScope, after *string,
	first *int, search *string, showDeleted *bool) (*model.RegKeyPage, error) {
	s, key, _, err := r.regMachineOf(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	scope, err := r.resolveRegScope(ctx, s, key, deref(hkcuScope))
	if err != nil {
		return nil, err
	}
	q := repository.RegKeyQuery{
		Search:      deref(search),
		ShowDeleted: derefBool(showDeleted),
		After:       deref(after),
	}
	if first != nil {
		q.First = int64(*first)
	}
	nodes, next, err := r.regBrowser.Keys(ctx, s.OperationID, key, scope, parentPath, q)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
	}
	parent, err := r.regBrowser.Key(ctx, s.OperationID, key, scope, parentPath)
	if err != nil {
		return nil, err
	}
	out := &model.RegKeyPage{
		Nodes:    regKeysModel(nodes),
		PageInfo: forwardPage(next, deref(after)),
	}
	if parent != nil {
		out.Key = regKeyModel(*parent)
	}
	return out, nil
}

func (r *minionTaskResolver) RegistryBrowserValues(ctx context.Context, sessionID, keyPath string, hkcuScope, after *string,
	first *int, search, sort *string, desc, showDeleted *bool) (*model.RegValuePage, error) {
	s, key, _, err := r.regMachineOf(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	scope, err := r.resolveRegScope(ctx, s, key, deref(hkcuScope))
	if err != nil {
		return nil, err
	}
	q := repository.RegValueQuery{
		Sort:        deref(sort),
		Desc:        derefBool(desc),
		Search:      deref(search),
		ShowDeleted: derefBool(showDeleted),
		After:       deref(after),
	}
	if first != nil {
		q.First = int64(*first)
	}
	nodes, next, err := r.regBrowser.Values(ctx, s.OperationID, key, scope, keyPath, q)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
	}
	parent, err := r.regBrowser.Key(ctx, s.OperationID, key, scope, keyPath)
	if err != nil {
		return nil, err
	}
	out := &model.RegValuePage{
		Nodes:    regValuesModel(nodes),
		PageInfo: forwardPage(next, deref(after)),
	}
	if parent != nil {
		out.Key = regKeyModel(*parent)
	}
	return out, nil
}

func (r *minionTaskResolver) RegistryBrowserSearch(ctx context.Context, sessionID, query string, rootPath, hkcuScope, after *string,
	first *int, showDeleted *bool) (*model.RegSearchPage, error) {
	s, key, _, err := r.regMachineOf(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if len(query) < 2 {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "search for two characters at least")
	}
	scope := deref(hkcuScope)
	if scope == "" && deref(rootPath) != "" {
		if resolved, err := r.resolveRegScope(ctx, s, key, ""); err == nil {
			scope = resolved
		}
	}
	var n int64
	if first != nil {
		n = int64(*first)
	}
	hits, next, err := r.regBrowser.Search(ctx, s.OperationID, key, scope, deref(rootPath), query, derefBool(showDeleted), deref(after), n)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
	}
	out := make([]*model.RegSearchHit, 0, len(hits))
	for _, h := range hits {
		item := &model.RegSearchHit{Kind: h.Kind, ScopeKey: h.ScopeKey}
		if h.Key != nil {
			item.Key = regKeyModel(*h.Key)
		}
		if h.Value != nil {
			item.Value = regValueModel(*h.Value)
		}
		out = append(out, item)
	}
	return &model.RegSearchPage{
		Nodes:    out,
		PageInfo: forwardPage(next, deref(after)),
	}, nil
}

func (r *minionTaskResolver) resolveRegScope(ctx context.Context, s *models.MinionSession, machine, requested string) (string, error) {
	if requested != "" {
		return requested, nil
	}
	return r.regBrowser.ResolveHKCUScope(ctx, s.OperationID, machine, regbrowser.EffectiveUser(nil, s))
}

func regKeysModel(ks []models.RegKeyEntry) []*model.RegKeyEntry {
	out := make([]*model.RegKeyEntry, 0, len(ks))
	for _, k := range ks {
		out = append(out, regKeyModel(k))
	}
	return out
}

func regKeyModel(k models.RegKeyEntry) *model.RegKeyEntry {
	var mod *int
	if k.Modified != nil {
		n := int(*k.Modified)
		mod = &n
	}
	return &model.RegKeyEntry{
		ScopeKey:  k.ScopeKey,
		Hive:      k.Hive,
		Path:      k.Path,
		Name:      k.Name,
		Parent:    strPtr(k.Parent),
		Modified:  mod,
		Known:     k.Known,
		SeenAt:    taskTime(k.SeenAt),
		SeenBy:    fsRefModel(k.SeenBy),
		GoneAt:    taskTime(k.GoneAt),
		GoneBy:    fsRefModel(k.GoneBy),
		GoneHow:   strPtr(k.GoneHow),
		ListedAt:  taskTime(k.ListedAt),
		ListedBy:  fsRefModel(k.ListedBy),
		ListErr:   strPtr(k.ListErr),
		ListErrAt: taskTime(k.ListErrAt),
		ListErrBy: fsRefModel(k.ListErrBy),
	}
}

func regValuesModel(vs []models.RegValueEntry) []*model.RegValueEntry {
	out := make([]*model.RegValueEntry, 0, len(vs))
	for _, v := range vs {
		out = append(out, regValueModel(v))
	}
	return out
}

func regValueModel(v models.RegValueEntry) *model.RegValueEntry {
	var rawType *int
	if v.RawType != nil {
		n := int(*v.RawType)
		rawType = &n
	}
	var sz *int
	if v.Size != nil {
		n := int(*v.Size)
		sz = &n
	}
	var data any
	if v.Data != nil {
		data = taskdata.Value(v.Data)
	}
	return &model.RegValueEntry{
		ScopeKey:  v.ScopeKey,
		KeyPath:   v.KeyPath,
		Name:      v.Name,
		Type:      v.Type,
		RawType:   rawType,
		Size:      sz,
		Data:      data,
		Truncated: v.Truncated,
		SeenAt:    taskTime(v.SeenAt),
		SeenBy:    fsRefModel(v.SeenBy),
		WrittenAt: taskTime(v.WrittenAt),
		WrittenBy: fsRefModel(v.WrittenBy),
		GoneAt:    taskTime(v.GoneAt),
		GoneBy:    fsRefModel(v.GoneBy),
		GoneHow:   strPtr(v.GoneHow),
	}
}
