package operationfiles

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/messaging"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// A group's distribution strategies (docs: contracts/file-distribution):
// each holds some of the group's files and names the channel instance that
// distributes them by it, with that channel's params, checked against what
// the instance declared. A change that may bring one to serve, or stop it,
// is told to the Notifier, which tells the instance what it serves; and the
// instance's fetches are granted here (Fetch), core picking the file of each
// by the strategy's rolling, one download taken off for each. The channel
// knows the strategy alone: never how many files are behind it.

// ErrStrategyGone is a distribution strategy that is not there (any more),
// or whose group is gone.
var ErrStrategyGone = errors.New("the distribution strategy is gone")

// MaxStrategiesPerGroup is the most distribution strategies a group takes:
// a group's are read whole, not a page at a time.
const MaxStrategiesPerGroup = 100

// MaxFilesPerStrategy is the most files one strategy holds.
const MaxFilesPerStrategy = 1000

// maxWriteTries is how many times a grant or a change of a strategy is
// tried while other writes move it under it (a grant picks its file from the
// strategy as read).
const maxWriteTries = 8

// DistributionLinkTTL is how long the link a granted fetch carries is good
// for: the channel GETs it right after.
const DistributionLinkTTL = 10 * time.Minute

// Registry is the module registry, as strategies read it: the instance a
// strategy names, and its declaration (repository.IModuleRegistryRepository).
type Registry interface {
	FindByInstance(ctx context.Context, instance string) (models.Module, error)
}

// Notifier tells channel instances which strategies naming them are active
// (distribution.Notifier).
type Notifier interface {
	// Changed: strategies ids of instance changed, or no longer name it;
	// the instance is told what that changes in the set it serves.
	Changed(instance string, ids ...uuid.UUID)
	// ResyncAll gives every distributing instance its whole set again, for
	// a change to many strategies at once.
	ResyncAll()
}

// Signer signs the links to the files of granted fetches, and checks them
// when a channel follows one (builds.Links).
type Signer interface {
	Sign(path string, expires time.Time) string
	Check(path, expires, sig string, now time.Time) error
}

// WithDistribution lets strategies name channel instances, checked against
// registry, tells notifier about their changes, and signs the links of
// granted fetches with links. Without it, a strategy naming a channel is
// refused.
func (s *Service) WithDistribution(registry Registry, notifier Notifier, links Signer) *Service {
	s.registry, s.notifier, s.links = registry, notifier, links
	return s
}

// StrategyInput is what an operator sets on a distribution strategy.
type StrategyInput struct {
	// Files are the files it hands out, of its group, in its order: one at
	// least, each once.
	Files []uuid.UUID
	// Rolling is how core picks the file of each fetch; "" is in turn.
	Rolling models.DistributionRolling
	// PerFile is, for a sequential one, how many downloads each file gets
	// before the next: 1 or more. The others ignore it.
	PerFile int64
	// Rules are what a fetch's recipient must be for core to grant it,
	// combined by RulesMatch ("" is all); none: anyone.
	Rules      []models.DistributionRule
	RulesMatch models.DistributionRulesMatch
	// Channel is the channel instance that distributes the files by it: one
	// that declares distribution.
	Channel string
	// Params are the channel's params, by key; nil, "" and [] leave one
	// unset (its default applies).
	Params map[string]any
	// AvailableDownloads is how many downloads it has left: 0 or more.
	AvailableDownloads int64
	Active             bool
	// ActiveUntil is when it ends; nil, it does not. Any time: one past is
	// a strategy ended.
	ActiveUntil *time.Time
}

// StrategyError is a strategy's input refused, and why: Problems by param
// key when it is the params.
type StrategyError struct {
	Reason   string
	Problems map[string]string
}

func (e *StrategyError) Error() string { return e.Reason }

func (in StrategyInput) check() error {
	if in.AvailableDownloads < 0 {
		return &StrategyError{Reason: "the available downloads are 0 or more"}
	}
	if err := checkFileIDs(in.Files); err != nil {
		return err
	}
	if !in.rolling().Valid() {
		return &StrategyError{Reason: fmt.Sprintf("no rolling %q: in turn, random, least downloaded or sequential", in.Rolling)}
	}
	if in.rolling() == models.RollingSequential && in.PerFile < 1 {
		return &StrategyError{Reason: "a sequential strategy gives each file 1 download or more"}
	}
	if why := models.CheckDistributionRules(in.Rules, in.RulesMatch); why != "" {
		return &StrategyError{Reason: why}
	}
	return nil
}

// rules are in's rules as a strategy keeps them: none as nil, its match
// "" for none and ALL when unset.
func (in StrategyInput) rules() ([]models.DistributionRule, models.DistributionRulesMatch) {
	if len(in.Rules) == 0 {
		return nil, ""
	}
	match := in.RulesMatch
	if match == "" {
		match = models.RulesMatchAll
	}
	return in.Rules, match
}

// rolling is in's rolling: in turn when unset.
func (in StrategyInput) rolling() models.DistributionRolling {
	if in.Rolling == "" {
		return models.RollingInTurn
	}
	return in.Rolling
}

// perFile is in's per-file share, kept for a sequential strategy alone.
func (in StrategyInput) perFile() int64 {
	if in.rolling() != models.RollingSequential {
		return 0
	}
	return in.PerFile
}

// strategyFiles are ids as a strategy keeps them, in their order, each
// with the grants was (the strategy's files before) had of it.
func strategyFiles(ids []uuid.UUID, was []models.StrategyFile) []models.StrategyFile {
	grants := make(map[uuid.UUID]int64, len(was))
	for _, f := range was {
		grants[f.FileID] = f.Grants
	}
	out := make([]models.StrategyFile, len(ids))
	for i, id := range ids {
		out[i] = models.StrategyFile{FileID: id, Grants: grants[id]}
	}
	return out
}

// checkFiles refuses files that are not the group's: gone, being deleted,
// or of another group.
func (s *Service) checkFiles(ctx context.Context, groupID uuid.UUID, ids []uuid.UUID) error {
	found, err := s.files.FindByFileIDs(ctx, ids)
	if err != nil {
		return err
	}
	ours := make(map[uuid.UUID]bool, len(found))
	for _, f := range found {
		if f.DeletedAt == nil && f.GroupID == groupID {
			ours[f.FileID] = true
		}
	}
	for _, id := range ids {
		if !ours[id] {
			return &StrategyError{Reason: fmt.Sprintf("file %s is not one of the group's (any more)", id)}
		}
	}
	return nil
}

// until is an end as a strategy keeps it: UTC, to the millisecond (BSON's).
func (in StrategyInput) until() *time.Time {
	if in.ActiveUntil == nil {
		return nil
	}
	t := in.ActiveUntil.UTC().Truncate(time.Millisecond)
	return &t
}

// cleanParams are params as a strategy keeps them: those left unset (nil,
// "", an empty list) out.
func cleanParams(params map[string]any) models.JSONMap {
	out := models.JSONMap{}
	for k, v := range params {
		switch x := v.(type) {
		case nil:
			continue
		case string:
			if x == "" {
				continue
			}
		case []any:
			if len(x) == 0 {
				continue
			}
		}
		out[k] = v
	}
	return out
}

// distribution is what channel instance declared to distribute files by;
// a *StrategyError when it is none that does.
func (s *Service) distribution(ctx context.Context, instance string) (*protocol.DistributionSchema, error) {
	if instance == "" {
		return nil, &StrategyError{Reason: "a strategy names the channel instance that distributes its file"}
	}
	if s.registry == nil {
		return nil, &StrategyError{Reason: "core distributes no files"}
	}
	mod, err := s.registry.FindByInstance(ctx, instance)
	if repository.IsNotFound(err) {
		return nil, &StrategyError{Reason: fmt.Sprintf("there is no channel instance %q", instance)}
	}
	if err != nil {
		return nil, err
	}
	if mod.Type != protocol.ServiceChannel || mod.Distribution == nil {
		return nil, &StrategyError{Reason: fmt.Sprintf("%s does not distribute files", instance)}
	}
	return &mod.Distribution.DistributionSchema, nil
}

// checkInput checks in, and its params against its channel's declaration:
// the params as the strategy keeps them.
func (s *Service) checkInput(ctx context.Context, in StrategyInput) (models.JSONMap, error) {
	if err := in.check(); err != nil {
		return nil, err
	}
	schema, err := s.distribution(ctx, in.Channel)
	if err != nil {
		return nil, err
	}
	params := cleanParams(in.Params)
	if problems := protocol.ValidateDistributionParams(*schema, params); problems != nil {
		keys := protocol.SortedProblemKeys(problems)
		return nil, &StrategyError{Reason: fmt.Sprintf("%s: %s", keys[0], problems[keys[0]]), Problems: problems}
	}
	return params, nil
}

// StrategyProblem is what is wrong with a strategy as it is read: Key is
// the param it is about, "" for the strategy's channel.
type StrategyProblem struct {
	Key     string
	Message string
}

// StrategyProblems says what keeps a strategy from being distributed as it
// is: none of its files there (files: how many are), no channel, a channel
// gone or that no longer distributes, params that no longer fit its
// declaration (mod: the instance it names; nil when it is not in the
// registry). None: it is distributed as it is.
func StrategyProblems(d *models.DistributionStrategy, mod *models.Module, files int) []StrategyProblem {
	out := []StrategyProblem{}
	if files == 0 {
		out = append(out, StrategyProblem{Message: "it has no files: add some of the group's"})
	}
	switch {
	case d.Channel == "":
		return append(out, StrategyProblem{Message: "it names no channel instance: pick the one that distributes the files"})
	case mod == nil:
		return append(out, StrategyProblem{Message: fmt.Sprintf("the channel instance %s is gone", d.Channel)})
	case mod.Type != protocol.ServiceChannel || mod.Distribution == nil:
		return append(out, StrategyProblem{Message: fmt.Sprintf("%s does not distribute files (any more)", d.Channel)})
	}
	problems := protocol.ValidateDistributionParams(mod.Distribution.DistributionSchema, d.Params)
	for _, k := range protocol.SortedProblemKeys(problems) {
		out = append(out, StrategyProblem{Key: k, Message: problems[k]})
	}
	return out
}

// Strategies is a group's distribution strategies, oldest first;
// ErrGroupGone when the group is gone.
func (s *Service) Strategies(ctx context.Context, groupID uuid.UUID) ([]models.DistributionStrategy, error) {
	if _, err := s.Group(ctx, groupID); err != nil {
		return nil, err
	}
	return s.strategies.ListByGroup(ctx, groupID)
}

// StrategyFiles are the files of strategies that are there, by id: not
// deleted (nor being deleted), and of the strategy's group.
func (s *Service) StrategyFiles(ctx context.Context, list []models.DistributionStrategy) (map[uuid.UUID]*models.OperationFile, error) {
	groupOf := map[uuid.UUID]uuid.UUID{}
	ids := []uuid.UUID{}
	for _, d := range list {
		for _, f := range d.Files {
			if _, seen := groupOf[f.FileID]; !seen {
				groupOf[f.FileID] = d.GroupID
				ids = append(ids, f.FileID)
			}
		}
	}
	found, err := s.files.FindByFileIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]*models.OperationFile, len(found))
	for i := range found {
		if f := &found[i]; f.DeletedAt == nil && f.GroupID == groupOf[f.FileID] {
			out[f.FileID] = f
		}
	}
	return out, nil
}

// liveFiles are d's files that are there (StrategyFiles), by id, and
// their indexes in d.Files, in its order: what its rolling picks from.
func (s *Service) liveFiles(ctx context.Context, d *models.DistributionStrategy) (map[uuid.UUID]*models.OperationFile, []int, error) {
	files, err := s.StrategyFiles(ctx, []models.DistributionStrategy{*d})
	if err != nil {
		return nil, nil, err
	}
	live := make([]int, 0, len(d.Files))
	for i, f := range d.Files {
		if files[f.FileID] != nil {
			live = append(live, i)
		}
	}
	return files, live, nil
}

// Strategy is one distribution strategy; ErrStrategyGone when there is
// none, or its group is gone.
func (s *Service) Strategy(ctx context.Context, strategyID uuid.UUID) (*models.DistributionStrategy, error) {
	d, err := s.strategies.FindByID(ctx, strategyID)
	if repository.IsNotFound(err) {
		return nil, ErrStrategyGone
	}
	if err != nil {
		return nil, err
	}
	if _, err := s.Group(ctx, d.GroupID); errors.Is(err, ErrGroupGone) {
		return nil, ErrStrategyGone
	} else if err != nil {
		return nil, err
	}
	return d, nil
}

// CreateStrategy gives a group a distribution strategy of some of its
// files; ErrGroupGone when the group is gone, a *StrategyError for input
// refused (a file not the group's, one strategy too many).
func (s *Service) CreateStrategy(ctx context.Context, groupID uuid.UUID, by models.ModuleActor, in StrategyInput) (*models.DistributionStrategy, error) {
	params, err := s.checkInput(ctx, in)
	if err != nil {
		return nil, err
	}
	g, err := s.Group(ctx, groupID)
	if err != nil {
		return nil, err
	}
	if err := s.checkFiles(ctx, g.GroupID, in.Files); err != nil {
		return nil, err
	}
	n, err := s.strategies.CountByGroup(ctx, groupID)
	if err != nil {
		return nil, err
	}
	if n >= MaxStrategiesPerGroup {
		return nil, &StrategyError{Reason: fmt.Sprintf("a group has at most %d distribution strategies", MaxStrategiesPerGroup)}
	}
	rules, match := in.rules()
	d := &models.DistributionStrategy{StrategyID: uuid.New(), OperationID: g.OperationID, GroupID: g.GroupID,
		Files: strategyFiles(in.Files, nil), Rolling: in.rolling(), PerFile: in.perFile(), Rules: rules, RulesMatch: match, Channel: in.Channel,
		Params: params, AvailableDownloads: in.AvailableDownloads, Active: in.Active, ActiveUntil: in.until(), CreatedBy: by}
	if err := s.strategies.Insert(ctx, d); err != nil {
		return nil, fmt.Errorf("keep the distribution strategy: %w", err)
	}
	s.logger.Info("distribution strategy created", zap.String("strategy_id", d.StrategyID.String()), zap.String("group_id", groupID.String()),
		zap.Int("files", len(d.Files)), zap.String("rolling", string(d.Rolling)), zap.String("channel", d.Channel), zap.String("by", by.Name))
	s.tell(d.Channel, d.StrategyID)
	s.strategiesChanged(g.OperationID, g.GroupID)
	return d, nil
}

// StrategyPatch is a change of a distribution strategy: each field it sets
// is set, each it leaves nil stays as it is, so a change never puts back
// what it did not mean to (a download granted since it was read).
type StrategyPatch struct {
	// Files replaces its files, in order: one at least, each once, of its
	// group. A file kept keeps the downloads granted of it.
	Files *[]uuid.UUID
	// Rolling "" is in turn.
	Rolling *models.DistributionRolling
	PerFile *int64
	// Rules replaces its rules (none: anyone); RulesMatch, how they combine.
	Rules      *[]models.DistributionRule
	RulesMatch *models.DistributionRulesMatch
	Channel    *string
	// Params replaces its params (an empty map: none set).
	Params             *map[string]any
	AvailableDownloads *int64
	Active             *bool
	// SetActiveUntil sets its end to ActiveUntil (nil: none).
	SetActiveUntil bool
	ActiveUntil    *time.Time
}

// checkFileIDs refuses a file list a strategy cannot hold: none, too many,
// one twice.
func checkFileIDs(ids []uuid.UUID) error {
	if len(ids) == 0 {
		return &StrategyError{Reason: "a strategy hands out one file at least"}
	}
	if len(ids) > MaxFilesPerStrategy {
		return &StrategyError{Reason: fmt.Sprintf("a strategy holds at most %d files", MaxFilesPerStrategy)}
	}
	seen := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		if seen[id] {
			return &StrategyError{Reason: fmt.Sprintf("file %s comes twice", id)}
		}
		seen[id] = true
	}
	return nil
}

// apply is d with p applied, as the write sets it. What p sets is checked,
// and what it changes depends on (a new channel's params, a new rolling's
// share); what it leaves stays as it is, checked or not since (params a
// channel no longer declares, a file gone and not yet let go).
func (s *Service) apply(ctx context.Context, d *models.DistributionStrategy, p StrategyPatch) (repository.StrategySet, error) {
	set := repository.StrategySet{Files: d.Files, Rolling: d.Rolling, PerFile: d.PerFile, Rules: d.Rules, RulesMatch: d.RulesMatch,
		Channel: d.Channel, Params: d.Params, AvailableDownloads: d.AvailableDownloads, Active: d.Active, ActiveUntil: d.ActiveUntil}
	if p.Files != nil {
		if err := checkFileIDs(*p.Files); err != nil {
			return set, err
		}
		// Those it holds already are its own; the others must be the group's.
		held := make(map[uuid.UUID]bool, len(d.Files))
		for _, f := range d.Files {
			held[f.FileID] = true
		}
		var added []uuid.UUID
		for _, id := range *p.Files {
			if !held[id] {
				added = append(added, id)
			}
		}
		if len(added) > 0 {
			if err := s.checkFiles(ctx, d.GroupID, added); err != nil {
				return set, err
			}
		}
		set.Files = strategyFiles(*p.Files, d.Files)
	}
	if p.Rolling != nil {
		set.Rolling = *p.Rolling
		if set.Rolling == "" {
			set.Rolling = models.RollingInTurn
		}
		if !set.Rolling.Valid() {
			return set, &StrategyError{Reason: fmt.Sprintf("no rolling %q: in turn, random, least downloaded or sequential", *p.Rolling)}
		}
	}
	if p.PerFile != nil {
		set.PerFile = *p.PerFile
	}
	if set.Rolling != models.RollingSequential {
		set.PerFile = 0
	} else if set.PerFile < 1 {
		return set, &StrategyError{Reason: "a sequential strategy gives each file 1 download or more"}
	}
	if p.Rules != nil || p.RulesMatch != nil {
		if p.Rules != nil {
			set.Rules = *p.Rules
		}
		if p.RulesMatch != nil {
			set.RulesMatch = *p.RulesMatch
		}
		if why := models.CheckDistributionRules(set.Rules, set.RulesMatch); why != "" {
			return set, &StrategyError{Reason: why}
		}
		set.Rules, set.RulesMatch = StrategyInput{Rules: set.Rules, RulesMatch: set.RulesMatch}.rules()
	}
	if p.Channel != nil || p.Params != nil {
		if p.Channel != nil {
			set.Channel = *p.Channel
		}
		if p.Params != nil {
			set.Params = cleanParams(*p.Params)
		}
		schema, err := s.distribution(ctx, set.Channel)
		if err != nil {
			return set, err
		}
		if problems := protocol.ValidateDistributionParams(*schema, set.Params); problems != nil {
			keys := protocol.SortedProblemKeys(problems)
			return set, &StrategyError{Reason: fmt.Sprintf("%s: %s", keys[0], problems[keys[0]]), Problems: problems}
		}
	}
	if p.AvailableDownloads != nil {
		if *p.AvailableDownloads < 0 {
			return set, &StrategyError{Reason: "the available downloads are 0 or more"}
		}
		set.AvailableDownloads = *p.AvailableDownloads
	}
	if p.Active != nil {
		set.Active = *p.Active
	}
	if p.SetActiveUntil {
		set.ActiveUntil = StrategyInput{ActiveUntil: p.ActiveUntil}.until()
	}
	return set, nil
}

// patchStrategy changes a strategy by the patch patchOf makes of it as it
// is read (nil: nothing to change, it is returned as it is), in one write
// that holds only while it has not moved since (a grant, another change):
// read and made again when it has. ErrStrategyGone when it, or its group,
// is gone.
func (s *Service) patchStrategy(ctx context.Context, strategyID uuid.UUID,
	patchOf func(d *models.DistributionStrategy) (*StrategyPatch, error)) (*models.DistributionStrategy, error) {
	for range maxWriteTries {
		d, err := s.Strategy(ctx, strategyID)
		if err != nil {
			return nil, err
		}
		p, err := patchOf(d)
		if err != nil {
			return nil, err
		}
		if p == nil {
			return d, nil
		}
		set, err := s.apply(ctx, d, *p)
		if err != nil {
			return nil, err
		}
		updated, ok, err := s.strategies.Update(ctx, strategyID, d.Revision, set)
		if err != nil {
			return nil, err
		}
		if !ok {
			// Granted from, or changed, since it was read: again.
			continue
		}
		// One that moved to another instance leaves the one it named.
		if d.Channel != updated.Channel {
			s.tell(d.Channel, strategyID)
		}
		s.tell(updated.Channel, strategyID)
		s.strategiesChanged(updated.OperationID, updated.GroupID)
		return updated, nil
	}
	return nil, fmt.Errorf("distribution strategy %s changed under %d tries to change it", strategyID, maxWriteTries)
}

// UpdateStrategy changes what p sets of a distribution strategy, and
// nothing else (a download granted meanwhile stays taken); ErrStrategyGone
// when it, or its group, is gone, a *StrategyError for what p sets refused.
func (s *Service) UpdateStrategy(ctx context.Context, strategyID uuid.UUID, p StrategyPatch) (*models.DistributionStrategy, error) {
	return s.patchStrategy(ctx, strategyID, func(*models.DistributionStrategy) (*StrategyPatch, error) { return &p, nil })
}

// AddStrategyFiles adds files of its group to a strategy, after those it
// holds, in their order; those it holds already, or that come twice, are
// added once. Nothing to add: it is returned as it is.
func (s *Service) AddStrategyFiles(ctx context.Context, strategyID uuid.UUID, ids []uuid.UUID) (*models.DistributionStrategy, error) {
	return s.patchStrategy(ctx, strategyID, func(d *models.DistributionStrategy) (*StrategyPatch, error) {
		files := d.FileIDs()
		have := make(map[uuid.UUID]bool, len(files)+len(ids))
		for _, id := range files {
			have[id] = true
		}
		for _, id := range ids {
			if !have[id] {
				have[id] = true
				files = append(files, id)
			}
		}
		if len(files) == len(d.Files) {
			return nil, nil
		}
		return &StrategyPatch{Files: &files}, nil
	})
}

// RemoveStrategyFiles takes files out of a strategy (those it does not hold
// are none of its); the downloads granted of them go with them. It keeps
// one file at least: one to take them all out is refused (delete it
// instead). Nothing to take out: it is returned as it is.
func (s *Service) RemoveStrategyFiles(ctx context.Context, strategyID uuid.UUID, ids []uuid.UUID) (*models.DistributionStrategy, error) {
	return s.patchStrategy(ctx, strategyID, func(d *models.DistributionStrategy) (*StrategyPatch, error) {
		out := make(map[uuid.UUID]bool, len(ids))
		for _, id := range ids {
			out[id] = true
		}
		var files []uuid.UUID
		for _, id := range d.FileIDs() {
			if !out[id] {
				files = append(files, id)
			}
		}
		switch {
		case len(files) == len(d.Files):
			return nil, nil
		case len(files) == 0:
			return nil, &StrategyError{Reason: "a strategy hands out one file at least: delete it to take them all out"}
		}
		return &StrategyPatch{Files: &files}, nil
	})
}

// DeleteStrategy removes a distribution strategy (its files stay);
// ErrStrategyGone when it, or its group, is gone.
func (s *Service) DeleteStrategy(ctx context.Context, strategyID uuid.UUID) error {
	d, err := s.Strategy(ctx, strategyID)
	if err != nil {
		return err
	}
	gone, err := s.strategies.Delete(ctx, strategyID)
	if err != nil {
		return err
	}
	if !gone {
		return ErrStrategyGone
	}
	s.logger.Info("distribution strategy deleted", zap.String("strategy_id", strategyID.String()), zap.String("group_id", d.GroupID.String()))
	s.tell(d.Channel, strategyID)
	s.strategiesChanged(d.OperationID, d.GroupID)
	return nil
}

// tell has the instance a strategy names told it changed (or went).
func (s *Service) tell(instance string, ids ...uuid.UUID) {
	if s.notifier != nil && instance != "" && len(ids) > 0 {
		s.notifier.Changed(instance, ids...)
	}
}

// dropFile takes a file (deleted, or moved to another group) out of the
// strategies that held it, and has the instances they name told: one it was
// the last file there of stops. A failure is left to the file's purge, or
// to the repair: a strategy never gives a file that is not its group's.
func (s *Service) dropFile(ctx context.Context, fileID uuid.UUID) {
	list, err := s.strategies.ListByFile(ctx, fileID)
	if err != nil {
		s.logger.Warn("operation files: the strategies of a changed file", zap.String("file_id", fileID.String()), zap.Error(err))
		// Their channels' next sync puts them right.
		s.resyncAll()
		return
	}
	if len(list) == 0 {
		return
	}
	if err := s.strategies.RemoveFile(ctx, fileID); err != nil {
		s.logger.Warn("operation files: take a file out of its strategies", zap.String("file_id", fileID.String()), zap.Error(err))
	}
	if s.notifier == nil {
		return
	}
	byChannel := map[string][]uuid.UUID{}
	for _, d := range list {
		byChannel[d.Channel] = append(byChannel[d.Channel], d.StrategyID)
	}
	for _, ch := range slices.Sorted(maps.Keys(byChannel)) {
		s.tell(ch, byChannel[ch]...)
	}
}

// resyncAll has every distributing instance given its whole set again.
func (s *Service) resyncAll() {
	if s.notifier != nil {
		s.notifier.ResyncAll()
	}
}

// DistributionPath is the path of the link to file, granted for strategy:
// GET, on core's address.
func DistributionPath(strategyID, fileID uuid.UUID) string {
	return "/api/channel/distribution/" + strategyID.String() + "/" + fileID.String()
}

// Grant is a fetch core granted: the strategy after its download was taken,
// its file, and the link to it.
type Grant struct {
	Strategy  *models.DistributionStrategy
	File      *models.OperationFile
	URL       string
	ExpiresAt time.Time
}

// FetchRefusal is a fetch core refuses: Code is the protocol's
// (protocol.CodeNotFound, protocol.CodeUnknownInstance,
// protocol.CodeValidationFailed), Reason what the channel is told.
type FetchRefusal struct {
	Code   string
	Reason string
}

func (e *FetchRefusal) Error() string { return e.Code + ": " + e.Reason }

// WithRecords keeps a record of every fetch decided, granted or refused, in
// records (docs: contracts/file-distribution, What core records).
func (s *Service) WithRecords(records repository.IDistributionRecordRepository) *Service {
	s.records = records
	return s
}

// Fetch decides channel instance's fetch of a strategy's file for to (who
// it is for; nil, the channel did not say): granted when the strategy names
// the instance, a registered channel that declares distribution, it is
// active, to meets its rules and it has a file there, giving the file its
// rolling picks and taking
// one download off in one write that holds only while it still is (and has
// not moved since the file was picked); else a *FetchRefusal. A strategy
// that is not the instance's, or not active (off, ended, used up), or with
// none of its files there is protocol.CodeNotFound alike: the channel is
// never told which, as it is never told a strategy's state or its files.
// Each decision about a strategy core has is recorded (WithRecords), with
// the file given and the reason a refusal had.
func (s *Service) Fetch(ctx context.Context, instance string, strategyID uuid.UUID, to *protocol.DistributionRecipient) (*Grant, error) {
	if s.registry == nil || s.links == nil {
		return nil, &FetchRefusal{Code: protocol.CodeValidationFailed, Reason: "core distributes no files"}
	}
	d, err := s.strategies.FindByID(ctx, strategyID)
	switch {
	case repository.IsNotFound(err):
		d = nil
	case err != nil:
		return nil, err
	}
	// What is recorded of the fetch: none for a strategy core does not have.
	// kind is the asking instance's module name, once it is known.
	kind := ""
	refuseFor := func(refusal *FetchRefusal, why models.DistributionRefusal, detail string) (*Grant, error) {
		if d != nil {
			s.record(ctx, instance, kind, d, nil, to, models.DistributionRefused, why, detail, nil)
		}
		return nil, refusal
	}
	refuse := func(refusal *FetchRefusal, why models.DistributionRefusal) (*Grant, error) {
		return refuseFor(refusal, why, "")
	}
	// What the strategy's rules look at: the recipient's address and details.
	var fields map[string][]string
	if to != nil {
		fields = models.RecipientFields(to.Address, to.Details)
	} else {
		fields = models.RecipientFields("", nil)
	}
	mod, err := s.registry.FindByInstance(ctx, instance)
	if err == nil {
		kind = mod.Name
	}
	switch {
	case repository.IsNotFound(err):
		return refuse(&FetchRefusal{Code: protocol.CodeUnknownInstance, Reason: fmt.Sprintf("no instance %q is registered", instance)},
			models.RefusedChannelNotRegistered)
	case err != nil:
		return nil, err
	case mod.Status != models.ModuleStatusRegistered:
		return refuse(&FetchRefusal{Code: protocol.CodeUnknownInstance, Reason: fmt.Sprintf("instance %q is %s", instance, mod.Status)},
			models.RefusedChannelNotRegistered)
	case mod.Type != protocol.ServiceChannel || mod.Distribution == nil:
		return refuse(&FetchRefusal{Code: protocol.CodeValidationFailed, Reason: fmt.Sprintf("%s declares no distribution", instance)},
			models.RefusedNoDistribution)
	}
	notFound := &FetchRefusal{Code: protocol.CodeNotFound, Reason: fmt.Sprintf("%s has no active strategy %s", instance, strategyID)}
	now := s.now()
	for range maxWriteTries {
		switch {
		case d == nil:
			return nil, notFound
		case d.Channel != instance:
			return refuse(notFound, models.RefusedOtherChannel)
		}
		if why := models.RefusalFor(d.StateAt(now)); why != "" {
			return refuse(notFound, why)
		}
		if ok, failed := models.RulesHold(d.Rules, d.RulesMatch, fields); !ok {
			return refuseFor(notFound, models.RefusedRules, failed)
		}
		files, live, err := s.liveFiles(ctx, d)
		if err != nil {
			return nil, err
		}
		i, ok := d.Pick(live, s.rnd)
		switch {
		case !ok && len(live) == 0:
			return refuse(notFound, models.RefusedNoFiles)
		case !ok:
			// A sequence whose files there each had their share.
			return refuse(notFound, models.RefusedUsedUp)
		}
		taken, ok, err := s.strategies.TakeDownload(ctx, strategyID, instance, now, d.Revision, i)
		if err != nil {
			return nil, err
		}
		if ok {
			return s.grant(ctx, instance, kind, taken, files[d.Files[i].FileID], to, now), nil
		}
		// Off, ended or used up, another's, gone, or only moved (another
		// grant, a change) since it was read: as it is now.
		again, err := s.strategies.FindByID(ctx, strategyID)
		switch {
		case repository.IsNotFound(err):
			d = nil
		case err != nil:
			return nil, err
		default:
			d = again
		}
	}
	return nil, fmt.Errorf("distribution strategy %s changed under %d fetches of it", strategyID, maxWriteTries)
}

// grant is the fetch granted of f by taken (the strategy after its
// download was taken): its link signed, the decision logged and recorded;
// the download that used it up told, as it stops.
func (s *Service) grant(ctx context.Context, instance, kind string, taken *models.DistributionStrategy, f *models.OperationFile,
	to *protocol.DistributionRecipient, now time.Time) *Grant {
	expires := now.Add(DistributionLinkTTL)
	g := &Grant{Strategy: taken, File: f, URL: s.links.Sign(DistributionPath(taken.StrategyID, f.FileID), expires), ExpiresAt: expires}
	s.logger.Info("operation file distributed", zap.String("strategy_id", taken.StrategyID.String()), zap.String("file_id", f.FileID.String()),
		zap.String("channel", instance), zap.Int64("downloads_left", taken.AvailableDownloads))
	left := taken.AvailableDownloads
	s.record(ctx, instance, kind, taken, f, to, models.DistributionGranted, "", "", &left)
	// A download that leaves some changes nothing the instance serves; the
	// one that uses it up (its last, or a sequence's last share) stops it.
	if taken.StateAt(now) != models.DistributionStrategyActive {
		s.tell(instance, taken.StrategyID)
		s.reconcileGroupIdleByID(context.WithoutCancel(ctx), taken.GroupID, now)
	}
	return g
}

// ListRecords returns a page of a group's distribution records, newest
// first; none without WithRecords.
func (s *Service) ListRecords(ctx context.Context, groupID uuid.UUID, f repository.DistributionRecordFilter, cursor *pagination.Cursor, limit int64, forward bool) ([]models.DistributionRecord, error) {
	if s.records == nil {
		return []models.DistributionRecord{}, nil
	}
	return s.records.List(ctx, groupID, f, cursor, limit, forward)
}

// RecordFacets returns the files and channel instances a group's
// distribution records name.
func (s *Service) RecordFacets(ctx context.Context, groupID uuid.UUID) (repository.DistributionRecordFacets, error) {
	if s.records == nil {
		return repository.DistributionRecordFacets{Files: []repository.DistributionRecordFileFacet{}, Channels: []repository.DistributionRecordChannelFacet{}}, nil
	}
	return s.records.Facets(ctx, groupID)
}

// CountRecords counts a group's distribution records.
func (s *Service) CountRecords(ctx context.Context, groupID uuid.UUID, f repository.DistributionRecordFilter) (int64, error) {
	if s.records == nil {
		return 0, nil
	}
	return s.records.Count(ctx, groupID, f)
}

// record keeps what core decided of instance's (of kind, its module's
// name; "" when unknown) fetch of strategy d for to: of file f (nil for a
// refusal: none was picked), with d's group, while it is there; a failure is
// logged, the decision stands. The group is told a fetch was decided: its
// page lists the records, and the strategy's downloads.
func (s *Service) record(ctx context.Context, instance, kind string, d *models.DistributionStrategy, f *models.OperationFile,
	to *protocol.DistributionRecipient, outcome models.DistributionOutcome, why models.DistributionRefusal, detail string, left *int64) {
	ctx = context.WithoutCancel(ctx)
	// A group gone (deleted, or with its last file): no page lists its
	// records any more.
	if _, err := s.Group(ctx, d.GroupID); err != nil {
		if !errors.Is(err, ErrGroupGone) {
			s.logger.Warn("operation files: read a strategy's group for its distribution record", zap.String("group_id", d.GroupID.String()), zap.Error(err))
		}
		return
	}
	if s.records != nil {
		rec := &models.DistributionRecord{RecordID: uuid.New(), OperationID: d.OperationID, GroupID: d.GroupID,
			StrategyID: d.StrategyID, Channel: instance, ChannelKind: kind, Outcome: outcome, Reason: why, ReasonDetail: detail, DownloadsLeft: left}
		if f != nil {
			rec.FileID, rec.FileName = f.FileID, f.Name
		}
		rec.CreateAt = s.now()
		if to != nil {
			rec.Address = to.Address
			if len(to.Details) > 0 {
				rec.Details = models.JSONMap(to.Details)
			}
		}
		if err := s.records.Insert(ctx, rec); err != nil {
			s.logger.Warn("operation files: keep a distribution record", zap.String("strategy_id", d.StrategyID.String()), zap.Error(err))
		}
	}
	s.recordsChanged(d.OperationID, d.GroupID)
}

// DistributedFile is a file as a channel gets it with a grant.
func DistributedFile(f *models.OperationFile) protocol.DistributedFile {
	contentType := f.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return protocol.DistributedFile{Name: f.Name, Size: f.Size, SHA256: f.SHA256, ContentType: contentType}
}

// HandleFetch serves distribution.fetch on logos.core.rpc: the asking
// instance is the envelope's source.
func (s *Service) HandleFetch(ctx context.Context, req messaging.Envelope) (any, error) {
	var p protocol.DistributionFetchRequest
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, &messaging.RPCError{Code: messaging.CodeValidationFailed, Message: "malformed distribution.fetch payload"}
	}
	if err := p.Validate(); err != nil {
		return nil, &messaging.RPCError{Code: messaging.CodeValidationFailed, Message: err.Error()}
	}
	id, err := uuid.Parse(p.StrategyID)
	if err != nil {
		return nil, &messaging.RPCError{Code: messaging.CodeValidationFailed, Message: "strategy_id: " + err.Error()}
	}
	g, err := s.Fetch(ctx, req.Source.Instance, id, p.Recipient)
	var refused *FetchRefusal
	if errors.As(err, &refused) {
		s.logger.Info("operation file fetch refused", zap.String("strategy_id", p.StrategyID), zap.String("channel", req.Source.Instance),
			zap.String("code", refused.Code))
		return nil, &messaging.RPCError{Code: refused.Code, Message: refused.Reason}
	}
	if err != nil {
		return nil, err
	}
	return protocol.DistributionFetchReply{File: DistributedFile(g.File), URL: g.URL, ExpiresAt: g.ExpiresAt}, nil
}

// ErrLinkRefused is a link to a distributed file that is not core's, or has
// expired.
var ErrLinkRefused = errors.New("the link is not signed for this, or has expired")

// DistributedFileFor is the file a channel's link leads to (strategy's,
// file), checked: ErrLinkRefused for a link that is not core's or has
// expired, ErrNotFound for a file deleted since.
func (s *Service) DistributedFileFor(ctx context.Context, strategyID, fileID uuid.UUID, expires, sig string) (*models.OperationFile, error) {
	if s.links == nil || s.links.Check(DistributionPath(strategyID, fileID), expires, sig, s.now()) != nil {
		return nil, ErrLinkRefused
	}
	return s.Get(ctx, fileID)
}
