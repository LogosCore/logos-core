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

// A file's distribution strategies (docs: contracts/file-distribution): each
// names the channel instance that distributes the file by it, with that
// channel's params, checked against what the instance declared. A change
// that may bring one to serve, or stop it, is told to the Notifier, which
// tells the instance what it serves; and the instance's fetches are granted
// here (Fetch), one download taken off for each.

// ErrStrategyGone is a distribution strategy that is not there (any more),
// or whose file is gone.
var ErrStrategyGone = errors.New("the distribution strategy is gone")

// MaxStrategiesPerFile is the most distribution strategies a file takes: a
// file's are read whole, not a page at a time.
const MaxStrategiesPerFile = 100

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
	// Channel is the channel instance that distributes the file by it: one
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

// Problems says what keeps a strategy from being distributed as it is: no
// channel, a channel gone or that no longer distributes, params that no
// longer fit its declaration (mod: the instance it names; nil when it is
// not in the registry). None: it is distributed as it is.
func StrategyProblems(d *models.DistributionStrategy, mod *models.Module) []StrategyProblem {
	switch {
	case d.Channel == "":
		return []StrategyProblem{{Message: "it names no channel instance: pick the one that distributes the file"}}
	case mod == nil:
		return []StrategyProblem{{Message: fmt.Sprintf("the channel instance %s is gone", d.Channel)}}
	case mod.Type != protocol.ServiceChannel || mod.Distribution == nil:
		return []StrategyProblem{{Message: fmt.Sprintf("%s does not distribute files (any more)", d.Channel)}}
	}
	problems := protocol.ValidateDistributionParams(mod.Distribution.DistributionSchema, d.Params)
	out := make([]StrategyProblem, 0, len(problems))
	for _, k := range protocol.SortedProblemKeys(problems) {
		out = append(out, StrategyProblem{Key: k, Message: problems[k]})
	}
	return out
}

// Strategies is a file's distribution strategies, oldest first; ErrNotFound
// when the file is gone.
func (s *Service) Strategies(ctx context.Context, fileID uuid.UUID) ([]models.DistributionStrategy, error) {
	if _, err := s.Get(ctx, fileID); err != nil {
		return nil, err
	}
	return s.strategies.ListByFile(ctx, fileID)
}

// Strategy is one distribution strategy; ErrStrategyGone when there is
// none, or its file is gone.
func (s *Service) Strategy(ctx context.Context, strategyID uuid.UUID) (*models.DistributionStrategy, error) {
	d, err := s.strategies.FindByID(ctx, strategyID)
	if repository.IsNotFound(err) {
		return nil, ErrStrategyGone
	}
	if err != nil {
		return nil, err
	}
	if _, err := s.Get(ctx, d.FileID); errors.Is(err, ErrNotFound) {
		return nil, ErrStrategyGone
	} else if err != nil {
		return nil, err
	}
	return d, nil
}

// CreateStrategy gives a file a distribution strategy; ErrNotFound when the
// file is gone, a *StrategyError for input refused (or one too many).
func (s *Service) CreateStrategy(ctx context.Context, fileID uuid.UUID, by models.ModuleActor, in StrategyInput) (*models.DistributionStrategy, error) {
	params, err := s.checkInput(ctx, in)
	if err != nil {
		return nil, err
	}
	f, err := s.Get(ctx, fileID)
	if err != nil {
		return nil, err
	}
	n, err := s.strategies.CountByFile(ctx, fileID)
	if err != nil {
		return nil, err
	}
	if n >= MaxStrategiesPerFile {
		return nil, &StrategyError{Reason: fmt.Sprintf("a file has at most %d distribution strategies", MaxStrategiesPerFile)}
	}
	d := &models.DistributionStrategy{StrategyID: uuid.New(), FileID: f.FileID, OperationID: f.OperationID, Channel: in.Channel,
		Params: params, AvailableDownloads: in.AvailableDownloads, Active: in.Active, ActiveUntil: in.until(), CreatedBy: by}
	if err := s.strategies.Insert(ctx, d); err != nil {
		return nil, fmt.Errorf("keep the distribution strategy: %w", err)
	}
	s.logger.Info("distribution strategy created", zap.String("strategy_id", d.StrategyID.String()), zap.String("file_id", fileID.String()),
		zap.String("channel", d.Channel), zap.String("by", by.Name))
	s.tell(d.Channel, d.StrategyID)
	s.changed(f.OperationID, f.GroupID, f.FileID, false)
	return d, nil
}

// UpdateStrategy sets what an operator sets on a distribution strategy, its
// channel too; ErrStrategyGone when it, or its file, is gone.
func (s *Service) UpdateStrategy(ctx context.Context, strategyID uuid.UUID, in StrategyInput) (*models.DistributionStrategy, error) {
	params, err := s.checkInput(ctx, in)
	if err != nil {
		return nil, err
	}
	d, err := s.Strategy(ctx, strategyID)
	if err != nil {
		return nil, err
	}
	updated, err := s.strategies.Update(ctx, strategyID, repository.StrategySet{Channel: in.Channel, Params: params,
		AvailableDownloads: in.AvailableDownloads, Active: in.Active, ActiveUntil: in.until()})
	if repository.IsNotFound(err) {
		return nil, ErrStrategyGone
	}
	if err != nil {
		return nil, err
	}
	// One that moved to another instance leaves the one it named.
	if d.Channel != updated.Channel {
		s.tell(d.Channel, strategyID)
	}
	s.tell(updated.Channel, strategyID)
	s.strategyChanged(ctx, d.FileID)
	return updated, nil
}

// DeleteStrategy removes a distribution strategy; ErrStrategyGone when it,
// or its file, is gone.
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
	s.logger.Info("distribution strategy deleted", zap.String("strategy_id", strategyID.String()), zap.String("file_id", d.FileID.String()))
	s.tell(d.Channel, strategyID)
	s.strategyChanged(ctx, d.FileID)
	return nil
}

// strategyChanged tells the file's lists that one of its strategies changed.
func (s *Service) strategyChanged(ctx context.Context, fileID uuid.UUID) {
	if f, err := s.files.FindByFileID(ctx, fileID); err == nil {
		s.changed(f.OperationID, f.GroupID, f.FileID, false)
	}
}

// tell has the instance a strategy names told it changed (or went).
func (s *Service) tell(instance string, ids ...uuid.UUID) {
	if s.notifier != nil && instance != "" && len(ids) > 0 {
		s.notifier.Changed(instance, ids...)
	}
}

// tellFile has the instances a file's strategies name told about them: the
// file went, and they stop.
func (s *Service) tellFile(ctx context.Context, fileID uuid.UUID) {
	if s.notifier == nil {
		return
	}
	list, err := s.strategies.ListByFile(ctx, fileID)
	if err != nil {
		s.logger.Warn("operation files: the strategies of a changed file", zap.String("file_id", fileID.String()), zap.Error(err))
		// Their channels' next sync puts them right.
		s.notifier.ResyncAll()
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
// the instance, a registered channel that declares distribution, its file is
// there, and it is active, taking one download off in one write that holds
// only while it still is; else a *FetchRefusal. A strategy that is not the
// instance's, or not active (off, ended, used up), or whose file is gone is
// protocol.CodeNotFound alike: the channel is never told which, as it is
// never told a strategy's state. Each decision about a strategy core has is
// recorded (WithRecords), with the reason a refusal had.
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
	refuse := func(refusal *FetchRefusal, why models.DistributionRefusal) (*Grant, error) {
		if d != nil {
			s.record(ctx, instance, kind, d, to, models.DistributionRefused, why, nil)
		}
		return nil, refusal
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
	switch {
	case d == nil:
		return nil, notFound
	case d.Channel != instance:
		return refuse(notFound, models.RefusedOtherChannel)
	}
	f, err := s.Get(ctx, d.FileID)
	if errors.Is(err, ErrNotFound) {
		return refuse(notFound, models.RefusedFileGone)
	}
	if err != nil {
		return nil, err
	}
	now := s.now()
	taken, ok, err := s.strategies.TakeDownload(ctx, strategyID, instance, now)
	if err != nil {
		return nil, err
	}
	if !ok {
		// Off, ended or used up, or another's or gone since it was read: as
		// it is now, when it is still there.
		why := models.RefusalFor(d.StateAt(now))
		if again, err := s.strategies.FindByID(ctx, strategyID); err == nil {
			d = again
			why = models.RefusalFor(again.StateAt(now))
			if again.Channel != instance {
				why = models.RefusedOtherChannel
			}
		}
		if why == "" {
			why = models.RefusedUsedUp
		}
		return refuse(notFound, why)
	}
	expires := now.Add(DistributionLinkTTL)
	g := &Grant{Strategy: taken, File: f, URL: s.links.Sign(DistributionPath(taken.StrategyID, f.FileID), expires), ExpiresAt: expires}
	s.logger.Info("operation file distributed", zap.String("strategy_id", strategyID.String()), zap.String("file_id", f.FileID.String()),
		zap.String("channel", instance), zap.Int64("downloads_left", taken.AvailableDownloads))
	left := taken.AvailableDownloads
	s.record(ctx, instance, kind, taken, to, models.DistributionGranted, "", &left)
	// A download that leaves some changes nothing the instance serves; its
	// last one stops the strategy.
	if taken.AvailableDownloads <= 0 {
		s.tell(instance, strategyID)
	}
	return g, nil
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

// record keeps what core decided of instance's (of kind, its module's name;
// "" when unknown) fetch of strategy d's file for to, with the file's group (when the file's record is still there, a
// file marked deleted too); a failure is logged, the decision stands. The
// file's group is told it changed: its page lists the records.
func (s *Service) record(ctx context.Context, instance, kind string, d *models.DistributionStrategy, to *protocol.DistributionRecipient,
	outcome models.DistributionOutcome, why models.DistributionRefusal, left *int64) {
	ctx = context.WithoutCancel(ctx)
	f, err := s.files.FindByFileID(ctx, d.FileID)
	if err != nil {
		if !repository.IsNotFound(err) {
			s.logger.Warn("operation files: read a fetched file for its distribution record", zap.String("file_id", d.FileID.String()), zap.Error(err))
		}
		return
	}
	// A file being deleted whose group is gone (with it, or deleted): no
	// page lists its records any more.
	if f.DeletedAt != nil {
		if _, err := s.Group(ctx, f.GroupID); err != nil {
			return
		}
	}
	if s.records != nil {
		rec := &models.DistributionRecord{RecordID: uuid.New(), OperationID: f.OperationID, GroupID: f.GroupID, FileID: f.FileID, FileName: f.Name,
			StrategyID: d.StrategyID, Channel: instance, ChannelKind: kind, Outcome: outcome, Reason: why, DownloadsLeft: left}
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
	s.changed(f.OperationID, f.GroupID, f.FileID, false)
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
