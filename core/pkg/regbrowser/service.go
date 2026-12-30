// Package regbrowser keeps what core's minions have seen and changed of each
// Windows machine's registry (docs: contracts/registry-browser.md).
package regbrowser

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// Tasks reads a task's parts.
type Tasks interface {
	Parts(ctx context.Context, taskID uuid.UUID) ([]models.MinionTaskPart, error)
}

// Sessions reads a task's session, and a machine's sessions.
type Sessions interface {
	FindBySessionID(ctx context.Context, sessionID uuid.UUID) (*models.MinionSession, error)
	ByMachine(ctx context.Context, operationID uuid.UUID, machineID string) ([]models.MinionSession, error)
}

type Service struct {
	entries  repository.IRegEntryRepository
	listings repository.IRegListingRepository
	tasks    Tasks
	sessions Sessions
	bus      eventbus.IEventBus
	logger   *zap.Logger
}

func NewService(entries repository.IRegEntryRepository, listings repository.IRegListingRepository,
	tasks Tasks, sessions Sessions, bus eventbus.IEventBus, logger *zap.Logger) *Service {
	return &Service{
		entries:  entries,
		listings: listings,
		tasks:    tasks,
		sessions: sessions,
		bus:      bus,
		logger:   logger.Named("regbrowser"),
	}
}

// EffectiveUser returns the effective host user for a task on session.
func EffectiveUser(t *models.MinionTask, session *models.MinionSession) string {
	if t != nil && t.As != nil && t.As.User != "" {
		return t.As.User
	}
	if session != nil {
		if session.Acting != nil && session.Acting.User != "" {
			return session.Acting.User
		}
		return session.Hello.User
	}
	return ""
}

// Listings takes a result part's registry listing pieces into the snapshot as
// they come.
func (s *Service) Listings(ctx context.Context, t *models.MinionTask, session *models.MinionSession, pieces []protocol.RegPiece, now time.Time) {
	if len(pieces) == 0 {
		return
	}
	machine := models.FsMachineKey(*session)
	user := EffectiveUser(t, session)
	ref := models.FsTaskRef{TaskID: t.TaskID, SessionID: session.SessionID, Number: session.Number, User: user}
	type change struct{ scope, path string }
	changed := map[change]bool{}
	for _, p := range pieces {
		scopeKey, path, err := s.piece(ctx, t, machine, user, ref, p, now)
		if err != nil {
			s.logger.Warn("registry browser: a listing piece", zap.String("task_id", t.TaskID.String()),
				zap.Uint64("listing", p.ID), zap.Uint64("part", p.Part), zap.Error(err))
			continue
		}
		if path != "" {
			changed[change{scope: scopeKey, path: path}] = true
		}
	}
	if s.bus == nil {
		return
	}
	for ch := range changed {
		s.bus.Publish(eventbus.NewRegBrowserChangedEvent(eventbus.RegBrowserEventPayload{
			OperationID: t.OperationID.String(),
			Machine:     machine,
			ScopeKey:    ch.scope,
			KeyPath:     ch.path,
		}))
	}
}

func (s *Service) piece(ctx context.Context, t *models.MinionTask, machine, user string, ref models.FsTaskRef,
	p protocol.RegPiece, now time.Time) (string, string, error) {
	op := t.OperationID
	l, err := s.listings.Piece(ctx, t.TaskID, p, now)
	if err != nil {
		return "", "", err
	}
	if l.Path == "" {
		return "", "", s.listings.Stash(ctx, t.TaskID, p)
	}
	key, chain, err := keyAndAncestors(l.Path)
	if err != nil {
		return "", "", err
	}
	key.Modified = l.Modified
	targetUser, targetSID := resolveTargetUser(t, user, l.User, l.SID)
	scopeKey, err := s.scopeForHive(ctx, op, machine, key.Hive, targetUser, targetSID, l.At)
	if err != nil {
		return "", "", err
	}
	parts := []uint64{p.Part}
	if p.Part == 0 {
		if err := s.entries.EnsureKeys(ctx, op, machine, scopeKey, chain); err != nil {
			return "", "", err
		}
		if l.Err != "" {
			if err := s.entries.ListingFailed(ctx, op, machine, scopeKey, key, l.Err, l.At, ref); err != nil {
				return "", "", err
			}
		}
	}
	subkeys := p.Subkeys
	values := p.Values
	if p.Part == 0 {
		pending, err := s.listings.TakePending(ctx, t.TaskID, p.ID)
		if err != nil {
			return "", "", err
		}
		for _, q := range pending {
			subkeys = append(subkeys, q.Subkeys...)
			values = append(values, q.Values...)
			parts = append(parts, q.Part)
		}
	}
	if l.Err == "" {
		subEntries := make([]models.RegKeyEntry, 0, len(subkeys))
		for _, sk := range subkeys {
			subEntries = append(subEntries, subkeyEntry(key, sk))
		}
		valEntries := make([]models.RegValueEntry, 0, len(values))
		for _, v := range values {
			valEntries = append(valEntries, valueEntry(key, v))
		}
		if err := s.entries.ListingPiece(ctx, op, machine, scopeKey, key, subEntries, valEntries, l.At, ref); err != nil {
			return "", "", err
		}
	}
	l, err = s.listings.Applied(ctx, t.TaskID, p.ID, parts)
	if err != nil {
		return "", "", err
	}
	if l.Complete() && !l.Partial && l.Err == "" {
		claimed, err := s.listings.ClaimWhole(ctx, t.TaskID, p.ID)
		if err != nil {
			return "", "", err
		}
		if claimed {
			if err := s.entries.ListingWhole(ctx, op, machine, scopeKey, key, l.At, ref); err != nil {
				return "", "", err
			}
		}
	}
	return scopeKey, key.Path, nil
}

// TaskEnded takes what a task that ended done says of its machine's registry.
func (s *Service) TaskEnded(ctx context.Context, t *models.MinionTask) {
	if t.State != models.MinionTaskDone || t.DoneAt == nil {
		return
	}
	switch {
	case t.Action == protocol.ActionCreateRegKey,
		t.Action == protocol.ActionDeleteRegKey,
		t.Action == protocol.ActionSetRegValue,
		t.Action == protocol.ActionDeleteRegValue,
		t.Result == protocol.ResultRegKey,
		t.Result == protocol.ResultRegUsers:
	default:
		return
	}
	session, err := s.sessions.FindBySessionID(ctx, t.SessionID)
	if err != nil {
		s.logger.Warn("registry browser: task session", zap.String("task_id", t.TaskID.String()), zap.Error(err))
		return
	}
	machine := models.FsMachineKey(*session)
	user := EffectiveUser(t, session)
	ref := models.FsTaskRef{TaskID: t.TaskID, SessionID: session.SessionID, Number: session.Number, User: user}
	at := *t.DoneAt

	var scopeKey, changedPath string
	var notifyMachine bool
	switch {
	case t.Result == protocol.ResultRegUsers:
		err = s.takeRegUsers(ctx, t, machine, ref, at)
		notifyMachine = err == nil
	case t.Result == protocol.ResultRegKey && t.Action != protocol.ActionCreateRegKey &&
		t.Action != protocol.ActionDeleteRegKey && t.Action != protocol.ActionSetRegValue &&
		t.Action != protocol.ActionDeleteRegValue:
		scopeKey, changedPath, err = s.takeRegKeyResult(ctx, t, machine, user, ref, at)
	default:
		scopeKey, changedPath, err = s.takeAction(ctx, t, machine, user, ref, at)
	}
	if err != nil {
		s.logger.Warn("registry browser: task result", zap.String("task_id", t.TaskID.String()), zap.Error(err))
		return
	}
	if (changedPath != "" || notifyMachine) && s.bus != nil {
		s.bus.Publish(eventbus.NewRegBrowserChangedEvent(eventbus.RegBrowserEventPayload{
			OperationID: t.OperationID.String(),
			Machine:     machine,
			ScopeKey:    scopeKey,
			KeyPath:     changedPath,
		}))
	}
}

func (s *Service) takeRegKeyResult(ctx context.Context, t *models.MinionTask, machine, user string, ref models.FsTaskRef, at time.Time) (string, string, error) {
	parts, err := s.tasks.Parts(ctx, t.TaskID)
	if err != nil {
		return "", "", err
	}
	var joined protocol.RegKey
	found := false
	for _, p := range parts {
		if len(p.DataCBOR) == 0 {
			continue
		}
		k, err := protocol.ReadRegKey(p.Seq, p.DataCBOR)
		if err != nil {
			return "", "", err
		}
		found = true
		if p.Seq == 0 {
			joined.Path, joined.Parent, joined.Modified, joined.SID, joined.User = k.Path, k.Parent, k.Modified, k.SID, k.User
		}
		joined.Subkeys = append(joined.Subkeys, k.Subkeys...)
		joined.Values = append(joined.Values, k.Values...)
	}
	if !found {
		return "", "", nil
	}
	key, chain, err := keyAndAncestors(joined.Path)
	if err != nil {
		return "", "", err
	}
	key.Modified = joined.Modified
	targetUser, targetSID := resolveTargetUser(t, user, joined.User, joined.SID)
	scopeKey, err := s.scopeForHive(ctx, t.OperationID, machine, key.Hive, targetUser, targetSID, at)
	if err != nil {
		return "", "", err
	}
	if err := s.entries.EnsureKeys(ctx, t.OperationID, machine, scopeKey, chain); err != nil {
		return "", "", err
	}
	subEntries := make([]models.RegKeyEntry, 0, len(joined.Subkeys))
	for _, sk := range joined.Subkeys {
		subEntries = append(subEntries, subkeyEntry(key, sk))
	}
	valEntries := make([]models.RegValueEntry, 0, len(joined.Values))
	for _, v := range joined.Values {
		valEntries = append(valEntries, valueEntry(key, v))
	}
	if err := s.entries.ListingPiece(ctx, t.OperationID, machine, scopeKey, key, subEntries, valEntries, at, ref); err != nil {
		return "", "", err
	}
	if err := s.entries.ListingWhole(ctx, t.OperationID, machine, scopeKey, key, at, ref); err != nil {
		return "", "", err
	}
	return scopeKey, key.Path, nil
}

func (s *Service) takeAction(ctx context.Context, t *models.MinionTask, machine, user string, ref models.FsTaskRef, at time.Time) (string, string, error) {
	rawPath, _ := t.Args["path"].(string)
	key, chain, err := keyAndAncestors(rawPath)
	if err != nil {
		return "", "", err
	}
	targetUser, _ := resolveTargetUser(t, user, "", "")
	scopeKey, err := s.scopeForHive(ctx, t.OperationID, machine, key.Hive, targetUser, "", at)
	if err != nil {
		return "", "", err
	}
	switch t.Action {
	case protocol.ActionCreateRegKey:
		if err := s.entries.CreateKey(ctx, t.OperationID, machine, scopeKey, key, chain, at, ref); err != nil {
			return "", "", err
		}
		return scopeKey, key.Parent, nil
	case protocol.ActionDeleteRegKey:
		if key.Parent == "" {
			return "", "", nil
		}
		if err := s.entries.DeleteKey(ctx, t.OperationID, machine, scopeKey, key, at, ref); err != nil {
			return "", "", err
		}
		return scopeKey, key.Parent, nil
	case protocol.ActionSetRegValue:
		arg, err := protocol.ParseRegValueArg(t.Args["value"])
		if err != nil {
			return "", "", err
		}
		name, _ := t.Args["name"].(string)
		val := valueEntry(key, protocol.RegValue{
			Name: name,
			Type: protocol.RegTypeName(arg.Type),
			Data: arg.Data,
		})
		sz := int64(regDataSize(arg.Data))
		val.Size = &sz
		val.SizeKey = repository.RegSizeKey(&sz)
		if err := s.entries.SetValue(ctx, t.OperationID, machine, scopeKey, key, chain, val, at, ref); err != nil {
			return "", "", err
		}
		return scopeKey, key.Path, nil
	case protocol.ActionDeleteRegValue:
		name, _ := t.Args["name"].(string)
		if err := s.entries.DeleteValue(ctx, t.OperationID, machine, scopeKey, key.PathKey, strings.ToLower(name), at, ref); err != nil {
			return "", "", err
		}
		return scopeKey, key.Path, nil
	}
	return "", "", nil
}

func (s *Service) scopeForHive(ctx context.Context, op uuid.UUID, machine, hive, user, sid string, at time.Time) (string, error) {
	if hive != "HKCU" {
		return models.RegSharedScope, nil
	}
	return s.entries.ResolveHKCUScope(ctx, op, machine, user, sid, at)
}

// Scopes returns all HKCU scopes seen for the machine.
func (s *Service) Scopes(ctx context.Context, op uuid.UUID, machine string) ([]models.RegHKCUScope, error) {
	return s.entries.ListHKCUScopes(ctx, op, machine)
}

// MachineMeta returns machine-level registry metadata (when user hives were last listed).
func (s *Service) MachineMeta(ctx context.Context, op uuid.UUID, machine string) (*models.RegMachineMeta, error) {
	return s.entries.GetMachineMeta(ctx, op, machine)
}

func (s *Service) takeRegUsers(ctx context.Context, t *models.MinionTask, machine string, ref models.FsTaskRef, at time.Time) error {
	parts, err := s.tasks.Parts(ctx, t.TaskID)
	if err != nil {
		return err
	}
	var users []protocol.RegUser
	found := false
	for _, p := range parts {
		if len(p.DataCBOR) == 0 {
			continue
		}
		u, err := protocol.ReadRegUsers(p.Seq, p.DataCBOR)
		if err != nil {
			return err
		}
		found = true
		users = append(users, u.Users...)
	}
	if !found {
		return nil
	}
	return s.entries.UpsertRegUsers(ctx, t.OperationID, machine, users, at, ref)
}

func resolveTargetUser(t *models.MinionTask, fallbackUser, pieceUser, pieceSID string) (string, string) {
	if pieceUser != "" || pieceSID != "" {
		return pieceUser, pieceSID
	}
	if t != nil {
		if argUser, _ := t.Args["user"].(string); argUser != "" {
			return argUser, ""
		}
	}
	return fallbackUser, ""
}

// ResolveHKCUScope resolves (and records if needed) an HKCU scope for a user.
func (s *Service) ResolveHKCUScope(ctx context.Context, op uuid.UUID, machine, user string) (string, error) {
	return s.entries.ResolveHKCUScope(ctx, op, machine, user, "", time.Now().UTC())
}

// Key returns a single key entry from the snapshot.
func (s *Service) Key(ctx context.Context, op uuid.UUID, machine, scopeKey, path string) (*models.RegKeyEntry, error) {
	norm, _, err := protocol.NormalizeRegPath(path)
	if err != nil {
		return nil, err
	}
	return s.entries.GetKey(ctx, op, machine, scopeForPath(norm, scopeKey), strings.ToLower(norm))
}

// Keys returns paged subkeys of parentPath.
func (s *Service) Keys(ctx context.Context, op uuid.UUID, machine, scopeKey, parentPath string, q repository.RegKeyQuery) ([]models.RegKeyEntry, string, error) {
	norm, _, err := protocol.NormalizeRegPath(parentPath)
	if err != nil {
		return nil, "", err
	}
	return s.entries.Keys(ctx, op, machine, scopeForPath(norm, scopeKey), strings.ToLower(norm), q)
}

// Values returns paged values of keyPath.
func (s *Service) Values(ctx context.Context, op uuid.UUID, machine, scopeKey, keyPath string, q repository.RegValueQuery) ([]models.RegValueEntry, string, error) {
	norm, _, err := protocol.NormalizeRegPath(keyPath)
	if err != nil {
		return nil, "", err
	}
	return s.entries.Values(ctx, op, machine, scopeForPath(norm, scopeKey), strings.ToLower(norm), q)
}

// Search searches keys and values in the snapshot.
func (s *Service) Search(ctx context.Context, op uuid.UUID, machine, scopeKey, rootPath, query string, showDeleted bool, after string, first int64) ([]repository.RegSearchHit, string, error) {
	var rootKey string
	if rootPath != "" {
		norm, _, err := protocol.NormalizeRegPath(rootPath)
		if err != nil {
			return nil, "", err
		}
		rootKey = strings.ToLower(norm)
		scopeKey = scopeForPath(norm, scopeKey)
	}
	pattern := regGlobToRegex(strings.ToLower(query))
	return s.entries.Search(ctx, op, machine, scopeKey, rootKey, pattern, showDeleted, after, first)
}

// DeleteTree hard-deletes rawPath and all subkeys and values under it from
// machine's registry snapshot.
func (s *Service) DeleteTree(ctx context.Context, op uuid.UUID, machine, requestedScope, rawPath string) (string, string, int64, int64, error) {
	norm, parent, err := protocol.NormalizeRegPath(rawPath)
	if err != nil {
		return "", "", 0, 0, err
	}
	scopeKey := scopeForPath(norm, requestedScope)
	hive, _, _ := strings.Cut(norm, `\`)
	if hive == "HKCU" && scopeKey == "" {
		return "", "", 0, 0, fmt.Errorf("hkcuScope is required for HKCU paths")
	}
	deletedKeys, deletedValues, err := s.entries.DeleteTree(ctx, op, machine, scopeKey, strings.ToLower(norm))
	if err != nil {
		return "", "", 0, 0, err
	}
	if s.bus != nil {
		changedKey := parent
		if changedKey == "" {
			changedKey = norm
		}
		s.bus.Publish(eventbus.NewRegBrowserChangedEvent(eventbus.RegBrowserEventPayload{
			OperationID: op.String(),
			Machine:     machine,
			ScopeKey:    scopeKey,
			KeyPath:     changedKey,
		}))
	}
	return scopeKey, norm, deletedKeys, deletedValues, nil
}

func scopeForPath(normPath, hkcuScope string) string {
	hive, _, _ := strings.Cut(normPath, `\`)
	if hive == "HKCU" {
		return hkcuScope
	}
	return models.RegSharedScope
}

func keyAndAncestors(raw string) (models.RegKeyEntry, []models.RegKeyEntry, error) {
	norm, parent, err := protocol.NormalizeRegPath(raw)
	if err != nil {
		return models.RegKeyEntry{}, nil, err
	}
	entry := makeKeyEntry(norm, parent)
	var chain []models.RegKeyEntry
	cur := parent
	for cur != "" {
		cp := ""
		if idx := strings.LastIndex(cur, `\`); idx >= 0 {
			cp = cur[:idx]
		}
		chain = append([]models.RegKeyEntry{makeKeyEntry(cur, cp)}, chain...)
		cur = cp
	}
	return entry, chain, nil
}

func makeKeyEntry(norm, parent string) models.RegKeyEntry {
	hive, _, _ := strings.Cut(norm, `\`)
	name := norm
	if idx := strings.LastIndex(norm, `\`); idx >= 0 {
		name = norm[idx+1:]
	}
	return models.RegKeyEntry{
		Hive:      hive,
		Path:      norm,
		PathKey:   strings.ToLower(norm),
		Parent:    parent,
		ParentKey: strings.ToLower(parent),
		Name:      name,
		NameKey:   strings.ToLower(name),
	}
}

func subkeyEntry(parent models.RegKeyEntry, sk protocol.RegSubkey) models.RegKeyEntry {
	p := parent.Path + `\` + sk.Name
	e := makeKeyEntry(p, parent.Path)
	e.Modified = sk.Modified
	return e
}

func valueEntry(key models.RegKeyEntry, v protocol.RegValue) models.RegValueEntry {
	rank := 1
	if v.Name == "" {
		rank = 0
	}
	var szPtr *int64
	if v.Size != nil {
		n := int64(min(*v.Size, math.MaxInt64))
		szPtr = &n
	}
	return models.RegValueEntry{
		KeyPath:     key.Path,
		KeyPathKey:  key.PathKey,
		Name:        v.Name,
		NameKey:     strings.ToLower(v.Name),
		DefaultRank: rank,
		Type:        v.Type,
		RawType:     v.RawType,
		Size:        szPtr,
		SizeKey:     repository.RegSizeKey(szPtr),
		Data:        v.Data,
		DataText:    regDataText(v.Type, v.Data),
		Truncated:   v.Truncated,
	}
}

func regDataText(typ string, data any) string {
	switch typ {
	case "sz", "expand_sz", "link":
		s, _ := data.(string)
		return strings.ToLower(s)
	case "multi_sz":
		switch list := data.(type) {
		case []string:
			return strings.ToLower(strings.Join(list, "\n"))
		case []any:
			parts := make([]string, 0, len(list))
			for _, it := range list {
				if s, ok := it.(string); ok {
					parts = append(parts, s)
				}
			}
			return strings.ToLower(strings.Join(parts, "\n"))
		}
	case "dword", "dword_be", "qword":
		return fmt.Sprintf("%v", data)
	}
	return ""
}

func regDataSize(data any) int {
	switch d := data.(type) {
	case string:
		return (len(d) + 1) * 2
	case []string:
		n := 2
		for _, s := range d {
			n += (len(s) + 1) * 2
		}
		return n
	case uint64:
		return 8
	case []byte:
		return len(d)
	}
	return 0
}

func regGlobToRegex(q string) string {
	if !strings.ContainsAny(q, "*?") {
		return regexpQuote(q)
	}
	var b strings.Builder
	for _, r := range q {
		switch r {
		case '*':
			b.WriteString(".*")
		case '?':
			b.WriteByte('.')
		default:
			b.WriteString(regexpQuote(string(r)))
		}
	}
	return b.String()
}

func regexpQuote(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '.', '+', '*', '?', '(', ')', '|', '[', ']', '{', '}', '^', '$', '\\':
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}
