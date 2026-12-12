package resolver

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/composites"
	"github.com/logoscore/logos-core/core/pkg/minionfiles"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/taskprocessing"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// TaskProcessing is what the task resolver asks of taskprocessing.Service:
// starting a task that entered PREPROCESSING and stopping one in
// PREPROCESSING or POSTPROCESSING.
type TaskProcessing interface {
	Started(t *models.MinionTask)
	StopTask(ctx context.Context, t *models.MinionTask) (*models.MinionTask, error)
}

// WithTaskProcessing attaches the task processing hooks service to the resolver.
func WithTaskProcessing(r IMinionTaskResolver, p TaskProcessing) IMinionTaskResolver {
	if tr, ok := r.(*minionTaskResolver); ok {
		tr.processing = p
	}
	return r
}

// DispatchPreprocessed validates wireArgs returned by factory.preprocess
// against the command's EffectiveWireParams, prepares any file offer and
// credentials, encodes CBOR wire args, and transitions the task from
// PREPROCESSING to QUEUED.
func (r *minionTaskResolver) DispatchPreprocessed(ctx context.Context, t *models.MinionTask, wireArgs map[string]any,
	ctxBytes []byte) (*models.MinionTask, error) {
	if !t.Preprocessing() {
		return t, nil
	}
	s, _, commands, err := r.compositeSession(ctx, t)
	if err != nil {
		var cref *composites.Refusal
		if errors.As(err, &cref) {
			return nil, &taskprocessing.Refusal{Reason: cref.Reason}
		}
		return nil, err
	}
	i := slices.IndexFunc(commands, func(c protocol.BuildCommand) bool { return c.ID == t.Command })
	if i < 0 || !commands[i].HasOp() {
		return nil, &taskprocessing.Refusal{Reason: fmt.Sprintf("the session's minion has no %q op", t.Command)}
	}
	cmd := commands[i]
	wireParams := cmd.EffectiveWireParams()
	var values map[string]any
	switch {
	case wireArgs != nil:
		values = maps.Clone(wireArgs)
	case len(cmd.WireParams) == 0:
		values = map[string]any(maps.Clone(t.Args))
	default:
		values = map[string]any{}
	}
	if values == nil {
		values = map[string]any{}
	}
	wire, problems := protocol.TaskArgs(wireParams, values)
	if problems != nil {
		return nil, &taskprocessing.Refusal{Reason: problemsText(problems)}
	}
	if s.Closed(time.Now().UTC()) {
		return nil, &taskprocessing.Refusal{Reason: "the session is closed: its minion takes no tasks"}
	}
	if err := overKind(ctx, s, cmd); err != nil {
		return nil, procRefusal(err)
	}
	if err := r.reachable(ctx, s); err != nil {
		return nil, procRefusal(err)
	}
	upload, err := r.offerFile(ctx, s, wireParams, wire, r.processingFile(t), false)
	if err != nil {
		return nil, procRefusal(err)
	}
	credentialIDs, err := r.putCredentials(ctx, s.OperationID, wireParams, wire)
	if err != nil {
		return nil, &taskprocessing.Refusal{Reason: err.Error()}
	}
	if err := r.putConnections(ctx, s, cmd.Action, wireParams, wire); err != nil {
		return nil, &taskprocessing.Refusal{Reason: err.Error()}
	}
	if err := r.checkRemoval(ctx, s, cmd.Action, wireParams, wire); err != nil {
		return nil, &taskprocessing.Refusal{Reason: err.Error()}
	}
	var wireBytes []byte
	if numbered := protocol.WireArgs(wireParams, wire); len(numbered) > 0 {
		if wireBytes, err = protocol.MarshalCBOR(numbered); err != nil {
			return nil, fmt.Errorf("encode wire args: %w", err)
		}
	}
	var savedWireArgs models.JSONMap
	if wireArgs != nil || len(cmd.WireParams) > 0 {
		savedWireArgs = models.JSONMap(protocol.ResolveFieldValues(wireParams, values))
	}
	after, err := r.tasks.FinishPreprocess(ctx, t.TaskID, cmd.Op, wireBytes, upload, credentialIDs, savedWireArgs, ctxBytes, time.Now().UTC())
	if repository.IsNotFound(err) {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return after, nil
}

func procRefusal(err error) error {
	var cref *composites.Refusal
	if errors.As(refusal(err), &cref) {
		return &taskprocessing.Refusal{Reason: cref.Reason}
	}
	return err
}

// processingFile resolves file params emitted by factory.preprocess: any
// operation task file (including files staged via POST .../files) or any
// input file the task originally referenced.
func (r *minionTaskResolver) processingFile(t *models.MinionTask) fileLookup {
	return func(ctx context.Context, operationID uuid.UUID, id string) (*models.MinionFile, error) {
		f, err := r.compositeFile(t)(ctx, operationID, id)
		if !errors.Is(err, minionfiles.ErrNoTaskFile) {
			return f, err
		}
		if t.Processing == nil || r.files == nil {
			return nil, minionfiles.ErrNoTaskFile
		}
		fid, perr := uuid.Parse(id)
		if perr != nil || !slices.Contains(t.Processing.Files, fid) {
			return nil, minionfiles.ErrNoTaskFile
		}
		f, ferr := r.files.FileByID(ctx, fid)
		if ferr != nil || f == nil || f.OperationID != operationID || f.State != models.MinionFileComplete {
			return nil, minionfiles.ErrNoTaskFile
		}
		return f, nil
	}
}

// collectInputFiles validates any operator file param on a preprocessed task
// and returns the referenced file UUIDs so core keeps them available until
// factory.preprocess reads them.
func (r *minionTaskResolver) collectInputFiles(ctx context.Context, s *models.MinionSession, params []protocol.FieldSpec,
	values map[string]any, lookup fileLookup) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	for _, p := range params {
		if p.Type != protocol.FieldFile {
			continue
		}
		raw, ok := values[p.Key].(string)
		if !ok || raw == "" {
			continue
		}
		if r.files == nil || lookup == nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, p.Key+": core keeps no task files")
		}
		f, err := lookup(ctx, s.OperationID, raw)
		if errors.Is(err, minionfiles.ErrNoTaskFile) {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, p.Key+": "+err.Error())
		}
		if err != nil {
			return nil, fmt.Errorf("load the task file: %w", err)
		}
		mediaType, _, _ := strings.Cut(f.ContentType, ";")
		if err := protocol.ValidateFile(p, protocol.BuildFile{ID: raw, Name: f.Name, Size: f.Total, MediaType: mediaType}); err != nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("%s: %s: %v", p.Key, f.Name, err))
		}
		ids = append(ids, f.FileID)
	}
	return ids, nil
}
