package mcp

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/operationfiles"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The changes to the operation's kept files and to the distribution
// strategies that hand them out (tools_operation_files.go reads them), each
// as the app's Distributions page makes it: a file uploaded, renamed, moved
// to another group or deleted; a group renamed or deleted; a strategy made,
// changed, given or taken files, deleted. They need a key that allows writes
// and an operator's role, and are recorded as the key's owner's.

type renameOperationFileArgs struct {
	IdempotencyKey
	FileID string `json:"file_id" jsonschema:"File id (find_operation_files)."`
	Name   string `json:"name" jsonschema:"Its new name; not a path."`
}

type moveOperationFileArgs struct {
	IdempotencyKey
	FileID  string `json:"file_id" jsonschema:"File id (find_operation_files)."`
	GroupID string `json:"group_id" jsonschema:"A group of the same operation to put it in (find_file_groups)."`
}

type deleteOperationFileArgs struct {
	IdempotencyKey
	FileID string `json:"file_id" jsonschema:"File id (find_operation_files). Deleting is for good; its group goes with it when it was the group's last file."`
}

type renameFileGroupArgs struct {
	IdempotencyKey
	GroupID string `json:"group_id" jsonschema:"Group id (find_file_groups)."`
	Name    string `json:"name" jsonschema:"Its new name."`
}

type deleteFileGroupArgs struct {
	IdempotencyKey
	GroupID string `json:"group_id" jsonschema:"Group id (find_file_groups). Its files go with it, for good."`
}

type distributionRuleArgs struct {
	Path  string `json:"path" jsonschema:"address, or a path into the recipient's details, nested keys joined by dots: headers.user-agent."`
	Op    string `json:"op" jsonschema:"EQUALS, NOT_EQUALS, CONTAINS, NOT_CONTAINS, STARTS_WITH, NOT_STARTS_WITH, ENDS_WITH, NOT_ENDS_WITH, MATCHES, NOT_MATCHES, PRESENT, MISSING, IN_NETWORK or NOT_IN_NETWORK."`
	Value string `json:"value,omitempty" jsonschema:"What the op compares with; none for PRESENT and MISSING."`
}

type createDistributionStrategyArgs struct {
	IdempotencyKey
	GroupID            string                 `json:"group_id" jsonschema:"Group id (find_file_groups)."`
	FileIDs            []string               `json:"file_ids" jsonschema:"The group's files it hands out, in their order: one at least (find_operation_files)."`
	Rolling            string                 `json:"rolling,omitempty" jsonschema:"How the file of each download is picked: IN_TURN (default), RANDOM, LEAST_DOWNLOADED or SEQUENTIAL."`
	PerFile            *int                   `json:"per_file,omitempty" jsonschema:"SEQUENTIAL: the downloads each file gets before the next, 1 or more."`
	Rules              []distributionRuleArgs `json:"rules,omitempty" jsonschema:"What a fetch's recipient must be for core to grant it; none: anyone."`
	RulesMatch         string                 `json:"rules_match,omitempty" jsonschema:"ALL (default) or ANY."`
	Channel            string                 `json:"channel" jsonschema:"The channel instance that distributes the files by it (find_distribution_channels), e.g. http-1."`
	Params             map[string]any         `json:"params,omitempty" jsonschema:"The channel's params by key; one left out takes the default it declared."`
	AvailableDownloads int                    `json:"available_downloads" jsonschema:"How many downloads it has left, of all its files: 0 or more."`
	Active             bool                   `json:"active" jsonschema:"On or off."`
	ActiveUntil        string                 `json:"active_until,omitempty" jsonschema:"When it ends, RFC 3339; omitted: it does not."`
}

type updateDistributionStrategyArgs struct {
	IdempotencyKey
	StrategyID         string                 `json:"strategy_id" jsonschema:"Strategy id (find_distribution_strategies)."`
	FileIDs            []string               `json:"file_ids,omitempty" jsonschema:"REPLACES its files, in order; a file kept keeps the downloads granted of it. add_ and remove_distribution_strategy_files change some."`
	Rolling            string                 `json:"rolling,omitempty" jsonschema:"IN_TURN, RANDOM, LEAST_DOWNLOADED or SEQUENTIAL."`
	PerFile            *int                   `json:"per_file,omitempty" jsonschema:"SEQUENTIAL: the downloads each file gets before the next."`
	Rules              []distributionRuleArgs `json:"rules,omitempty" jsonschema:"REPLACES its rules; [] for none."`
	RulesMatch         string                 `json:"rules_match,omitempty" jsonschema:"ALL or ANY."`
	Channel            string                 `json:"channel,omitempty" jsonschema:"The channel instance that distributes the files by it (find_distribution_channels)."`
	Params             map[string]any         `json:"params,omitempty" jsonschema:"REPLACES its params; {} for none set, every default applying."`
	AvailableDownloads *int                   `json:"available_downloads,omitempty" jsonschema:"0 or more."`
	Active             *bool                  `json:"active,omitempty" jsonschema:"On or off."`
	ActiveUntil        *string                `json:"active_until,omitempty" jsonschema:"RFC 3339; \"\" for no end."`
}

type distributionStrategyFilesArgs struct {
	IdempotencyKey
	StrategyID string   `json:"strategy_id" jsonschema:"Strategy id (find_distribution_strategies)."`
	FileIDs    []string `json:"file_ids" jsonschema:"The group's files (find_operation_files)."`
}

type deleteDistributionStrategyArgs struct {
	IdempotencyKey
	StrategyID string `json:"strategy_id" jsonschema:"Strategy id (find_distribution_strategies). Its files stay in the group."`
}

func registerOperationFileWriteTools(s *Server) {
	register(s, &mcp.Tool{
		Name: "upload_operation_file",
		Description: "Keep a text file in the operation, in one of its file groups or a new one: notes, a report, a script. " +
			"Binary or large files: POST /api/v1/mcp/operation-files.",
	}, writeTool, handleUploadOperationFile)

	register(s, &mcp.Tool{
		Name:        "rename_operation_file",
		Description: "Give a file kept in the operation another name. Its bytes and its group's name stay.",
	}, writeTool, handleRenameOperationFile)

	register(s, &mcp.Tool{
		Name:        "move_operation_file",
		Description: "Put a file kept in the operation into another of its file groups.",
	}, writeTool, handleMoveOperationFile)

	register(s, &mcp.Tool{
		Name:        "delete_operation_file",
		Description: "Delete a file kept in the operation, for good. Its group goes with it when it was the group's last file.",
	}, writeTool, handleDeleteOperationFile)

	register(s, &mcp.Tool{
		Name:        "rename_file_group",
		Description: "Give a file group another name. Its files keep theirs.",
	}, writeTool, handleRenameFileGroup)

	register(s, &mcp.Tool{
		Name:        "delete_file_group",
		Description: "Delete a file group and every file in it, for good.",
	}, writeTool, handleDeleteFileGroup)

	register(s, &mcp.Tool{
		Name: "create_distribution_strategy",
		Description: "Give a file group a way to hand out some of its files: which channel serves them and where, " +
			"how the file of each download is picked, for whom, and how many downloads it has.",
	}, writeTool, handleCreateDistributionStrategy)

	register(s, &mcp.Tool{
		Name: "update_distribution_strategy",
		Description: "Change a distribution strategy: turn it on or off, give it downloads or an end, its files, rules, channel or params. " +
			"Send only what changes; files, rules and params REPLACE, so send every one to keep.",
	}, writeTool, handleUpdateDistributionStrategy)

	register(s, &mcp.Tool{
		Name:        "add_distribution_strategy_files",
		Description: "Add files of the group to a distribution strategy, after those it holds.",
	}, writeTool, handleAddDistributionStrategyFiles)

	register(s, &mcp.Tool{
		Name:        "remove_distribution_strategy_files",
		Description: "Take files out of a distribution strategy. One at least stays: delete_distribution_strategy takes all out.",
	}, writeTool, handleRemoveDistributionStrategyFiles)

	register(s, &mcp.Tool{
		Name:        "delete_distribution_strategy",
		Description: "Delete a distribution strategy. Its files stay in the group.",
	}, writeTool, handleDeleteDistributionStrategy)
}

// handleRenameOperationFile gives a file another name; a name the service
// does not take (a path, a control character, none) comes back as a refusal.
func handleRenameOperationFile(ctx context.Context, s *Server, args renameOperationFileArgs) (toolResult, error) {
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return toolResult{}, refuse("name is required: the file's new name")
	}
	f, opID, err := s.loadOperationFile(ctx, args.FileID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	renamed, err := s.deps.OperationFiles.RenameOperationFile(ctx, f.FileID.String(), name)
	if err != nil {
		return toolResult{}, toolError("failed to rename the file", err)
	}
	return toolResult{
		Payload:     operationFileViewOf(renamed),
		OperationID: opID,
		Summary:     fmt.Sprintf("renamed the file %s to %s", f.Name, renamed.Name),
	}, nil
}

// holdersOf says how many of a group's strategies hold a file, and how many
// of those it is the last file of.
func holdersOf(ctx context.Context, s *Server, groupID, fileID string) (heldBy, leftEmpty int, err error) {
	list, err := s.deps.OperationFiles.DistributionStrategies(ctx, groupID)
	if err != nil {
		return 0, 0, err
	}
	for _, d := range list {
		if d == nil {
			continue
		}
		held := false
		for _, f := range d.Files {
			if f != nil && f.FileID == fileID {
				held = true
			}
		}
		if held {
			heldBy++
			if len(d.Files) <= 1 {
				leftEmpty++
			}
		}
	}
	return heldBy, leftEmpty, nil
}

// leavingNotes says what a file takes with it out of a group: the group,
// when it was its last file, and the strategies that held it.
func leavingNotes(group string, files int, heldBy, leftEmpty int) []string {
	var notes []string
	if files <= 1 {
		notes = append(notes, fmt.Sprintf("it was the only file in %s: the group went with it", group))
	}
	if heldBy > 0 {
		n := fmt.Sprintf("%s of %s held it, and hold%s it no more", strategiesWord(heldBy), group, plural(heldBy))
		if leftEmpty == 1 {
			n += "; one is left with no file, serving nothing until it is given one"
		} else if leftEmpty > 1 {
			n += fmt.Sprintf("; %d are left with no file, serving nothing until they are given one", leftEmpty)
		}
		notes = append(notes, n)
	}
	return notes
}

func handleMoveOperationFile(ctx context.Context, s *Server, args moveOperationFileArgs) (toolResult, error) {
	f, opID, err := s.loadOperationFile(ctx, args.FileID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	// Both groups with an operator's role: the one it leaves, and the one it goes to.
	from, _, err := s.loadFileGroup(ctx, f.GroupID.String(), models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	to, _, err := s.loadFileGroup(ctx, args.GroupID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	if from.ID == to.ID {
		return toolResult{}, refuse("the file is already in %s", to.Name)
	}
	heldBy, leftEmpty, err := holdersOf(ctx, s, from.ID, f.FileID.String())
	if err != nil {
		return toolResult{}, toolError("failed to read the group's distribution strategies", err)
	}
	moved, err := s.deps.OperationFiles.MoveOperationFile(ctx, f.FileID.String(), to.ID)
	if err != nil {
		return toolResult{}, toolError("failed to move the file", err)
	}
	return toolResult{
		Payload: struct {
			operationFileView
			GroupName string   `json:"groupName"`
			Notes     []string `json:"notes,omitempty"`
		}{operationFileViewOf(moved), to.Name, leavingNotes(from.Name, from.Files, heldBy, leftEmpty)},
		OperationID: opID,
		Summary:     fmt.Sprintf("moved the file %s to %s", moved.Name, to.Name),
	}, nil
}

// handleDeleteOperationFile deletes a file for good. What goes with it is
// said first: the strategies that held it, and its group when it was the
// group's last file.
func handleDeleteOperationFile(ctx context.Context, s *Server, args deleteOperationFileArgs) (toolResult, error) {
	f, opID, err := s.loadOperationFile(ctx, args.FileID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	notes := []string(nil)
	if g, _, err := s.loadFileGroup(ctx, f.GroupID.String(), models.OperationRoleOperator); err == nil {
		if heldBy, leftEmpty, err := holdersOf(ctx, s, g.ID, f.FileID.String()); err == nil {
			notes = leavingNotes(g.Name, g.Files, heldBy, leftEmpty)
		}
	}
	if _, err := s.deps.OperationFiles.DeleteOperationFile(ctx, f.FileID.String()); err != nil {
		return toolResult{}, toolError("failed to delete the file", err)
	}
	return toolResult{
		Payload: struct {
			Deleted bool     `json:"deleted"`
			FileID  string   `json:"fileId"`
			Notes   []string `json:"notes,omitempty"`
		}{true, f.FileID.String(), notes},
		OperationID: opID,
		Summary:     fmt.Sprintf("deleted the file %s", f.Name),
	}, nil
}

func handleRenameFileGroup(ctx context.Context, s *Server, args renameFileGroupArgs) (toolResult, error) {
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return toolResult{}, refuse("name is required: the group's new name")
	}
	g, opID, err := s.loadFileGroup(ctx, args.GroupID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	renamed, err := s.deps.OperationFiles.RenameOperationFileGroup(ctx, g.ID, name)
	if err != nil {
		return toolResult{}, toolError("failed to rename the file group", err)
	}
	return toolResult{
		Payload:     toFileGroupView(renamed),
		OperationID: opID,
		Summary:     fmt.Sprintf("renamed the file group %s to %s", g.Name, renamed.Name),
	}, nil
}

func handleDeleteFileGroup(ctx context.Context, s *Server, args deleteFileGroupArgs) (toolResult, error) {
	g, opID, err := s.loadFileGroup(ctx, args.GroupID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	deleted, err := s.deps.OperationFiles.DeleteOperationFileGroup(ctx, g.ID)
	if err != nil {
		return toolResult{}, toolError("failed to delete the file group", err)
	}
	if !deleted {
		return toolResult{}, fmt.Errorf("failed to delete the file group: it was not deleted")
	}
	return toolResult{
		Payload: struct {
			Deleted bool          `json:"deleted"`
			Group   fileGroupView `json:"group"`
			Notes   []string      `json:"notes"`
		}{true, toFileGroupView(g), []string{"its files went with it, for good, and its distribution strategies and records"}},
		OperationID: opID,
		Summary:     fmt.Sprintf("deleted the file group %s", g.Name),
	}, nil
}

// loadStrategy is a distribution strategy for minRole and up, in the key's
// scope. The resolver has no read of one, so its record comes from the
// service; the change itself is the resolver's.
func (s *Server) loadStrategy(ctx context.Context, id string, minRole models.OperationRole) (*models.DistributionStrategy, *uuid.UUID, error) {
	sid, err := uuid.Parse(strings.TrimSpace(id))
	if err != nil {
		return nil, nil, refuse("strategy_id %q is not a strategy id: find_distribution_strategies lists a group's", id)
	}
	d, err := s.deps.OperationFileBytes.Strategy(ctx, sid)
	if err != nil {
		if errors.Is(err, operationfiles.ErrStrategyGone) {
			return nil, nil, refuseNotFound("distribution strategy not found: %s", id)
		}
		return nil, nil, fmt.Errorf("failed to read the distribution strategy: %w", err)
	}
	if d == nil {
		return nil, nil, refuseNotFound("distribution strategy not found: %s", id)
	}
	opID, err := s.authorizeRecordOperation(ctx, d.OperationID.String(), minRole)
	if err != nil {
		return nil, nil, err
	}
	return d, opID, nil
}

// rulesOfArgs are rule arguments as the resolver takes them: ops upper-cased
// and paths trimmed, values as sent (a space may be meant).
func rulesOfArgs(rules []distributionRuleArgs) []*model.DistributionRuleInput {
	out := make([]*model.DistributionRuleInput, 0, len(rules))
	for _, r := range rules {
		value := r.Value
		out = append(out, &model.DistributionRuleInput{Path: strings.TrimSpace(r.Path), Op: model.DistributionRuleOp(strings.ToUpper(strings.TrimSpace(r.Op))), Value: &value})
	}
	return out
}

func handleCreateDistributionStrategy(ctx context.Context, s *Server, args createDistributionStrategyArgs) (toolResult, error) {
	g, opID, err := s.loadFileGroup(ctx, args.GroupID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	if len(args.FileIDs) == 0 {
		return toolResult{}, refuse("file_ids: one of the group's files at least (find_operation_files)")
	}
	if err := checkUUIDs(args.FileIDs, "file_ids"); err != nil {
		return toolResult{}, err
	}
	channel := strings.TrimSpace(args.Channel)
	if channel == "" {
		return toolResult{}, refuse("channel is required: the channel instance that distributes the files (find_distribution_channels)")
	}
	if args.AvailableDownloads < 0 {
		return toolResult{}, refuse("available_downloads is 0 or more")
	}
	input := model.DistributionStrategyInput{FileIds: args.FileIDs, Channel: channel, Rules: rulesOfArgs(args.Rules), PerFile: args.PerFile,
		AvailableDownloads: args.AvailableDownloads, Active: args.Active}
	if r := strings.ToUpper(strings.TrimSpace(args.Rolling)); r != "" {
		input.Rolling = model.DistributionRolling(r)
	}
	if m := strings.ToUpper(strings.TrimSpace(args.RulesMatch)); m != "" {
		input.RulesMatch = ptr(model.DistributionRulesMatch(m))
	}
	if until := strings.TrimSpace(args.ActiveUntil); until != "" {
		input.ActiveUntil = &until
	}
	if args.Params != nil {
		input.Params = args.Params
	}
	d, err := s.deps.OperationFiles.CreateDistributionStrategy(ctx, g.ID, input)
	if err != nil {
		return toolResult{}, toolError("failed to create the distribution strategy", err)
	}
	return strategyResult(d, opID, fmt.Sprintf("created a distribution strategy of %s by %s for %s", filesWord(len(d.Files)), d.Channel, g.Name))
}

func handleUpdateDistributionStrategy(ctx context.Context, s *Server, args updateDistributionStrategyArgs) (toolResult, error) {
	d, opID, err := s.loadStrategy(ctx, args.StrategyID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	input := model.DistributionStrategyPatch{}
	changed := false
	if args.FileIDs != nil {
		if err := checkUUIDs(args.FileIDs, "file_ids"); err != nil {
			return toolResult{}, err
		}
		input.FileIds, changed = args.FileIDs, true
	}
	if r := strings.ToUpper(strings.TrimSpace(args.Rolling)); r != "" {
		input.Rolling, changed = ptr(model.DistributionRolling(r)), true
	}
	if args.PerFile != nil {
		input.PerFile, changed = args.PerFile, true
	}
	if args.Rules != nil {
		input.Rules, changed = rulesOfArgs(args.Rules), true
	}
	if m := strings.ToUpper(strings.TrimSpace(args.RulesMatch)); m != "" {
		input.RulesMatch, changed = ptr(model.DistributionRulesMatch(m)), true
	}
	if c := strings.TrimSpace(args.Channel); c != "" {
		input.Channel, changed = &c, true
	}
	if args.Params != nil {
		input.Params, changed = args.Params, true
	}
	if args.AvailableDownloads != nil {
		if *args.AvailableDownloads < 0 {
			return toolResult{}, refuse("available_downloads is 0 or more")
		}
		input.AvailableDownloads, changed = args.AvailableDownloads, true
	}
	if args.Active != nil {
		input.Active, changed = args.Active, true
	}
	if args.ActiveUntil != nil {
		input.ActiveUntil, changed = args.ActiveUntil, true
	}
	if !changed {
		return toolResult{}, refuse("nothing to change: send file_ids, rolling, per_file, rules, rules_match, channel, params, available_downloads, active or active_until")
	}
	updated, err := s.deps.OperationFiles.UpdateDistributionStrategy(ctx, d.StrategyID.String(), input)
	if err != nil {
		return toolResult{}, toolError("failed to update the distribution strategy", err)
	}
	return strategyResult(updated, opID, fmt.Sprintf("updated distribution strategy %s", shortID(updated.ID)))
}

// strategyResult is a strategy as a change left it, with what its state asks.
func strategyResult(d *model.DistributionStrategy, opID *uuid.UUID, summary string) (toolResult, error) {
	return toolResult{Payload: toDistributionStrategyView(d), OperationID: opID, Summary: summary}, nil
}

func handleAddDistributionStrategyFiles(ctx context.Context, s *Server, args distributionStrategyFilesArgs) (toolResult, error) {
	d, opID, err := s.loadStrategy(ctx, args.StrategyID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	if len(args.FileIDs) == 0 {
		return toolResult{}, refuse("file_ids: the files to add (find_operation_files)")
	}
	if err := checkUUIDs(args.FileIDs, "file_ids"); err != nil {
		return toolResult{}, err
	}
	changed, err := s.deps.OperationFiles.AddDistributionStrategyFiles(ctx, d.StrategyID.String(), args.FileIDs)
	if err != nil {
		return toolResult{}, toolError("failed to add the files to the distribution strategy", err)
	}
	return strategyResult(changed, opID, fmt.Sprintf("added %s to the distribution strategy %s", filesWord(len(args.FileIDs)), shortID(changed.ID)))
}

func handleRemoveDistributionStrategyFiles(ctx context.Context, s *Server, args distributionStrategyFilesArgs) (toolResult, error) {
	d, opID, err := s.loadStrategy(ctx, args.StrategyID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	if len(args.FileIDs) == 0 {
		return toolResult{}, refuse("file_ids: the files to take out")
	}
	if err := checkUUIDs(args.FileIDs, "file_ids"); err != nil {
		return toolResult{}, err
	}
	changed, err := s.deps.OperationFiles.RemoveDistributionStrategyFiles(ctx, d.StrategyID.String(), args.FileIDs)
	if err != nil {
		return toolResult{}, toolError("failed to take the files out of the distribution strategy", err)
	}
	return strategyResult(changed, opID, fmt.Sprintf("took %s out of the distribution strategy %s", filesWord(len(args.FileIDs)), shortID(changed.ID)))
}

func handleDeleteDistributionStrategy(ctx context.Context, s *Server, args deleteDistributionStrategyArgs) (toolResult, error) {
	d, opID, err := s.loadStrategy(ctx, args.StrategyID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	deleted, err := s.deps.OperationFiles.DeleteDistributionStrategy(ctx, d.StrategyID.String())
	if err != nil {
		return toolResult{}, toolError("failed to delete the distribution strategy", err)
	}
	if !deleted {
		return toolResult{}, fmt.Errorf("failed to delete the distribution strategy: it was not deleted")
	}
	return toolResult{
		Payload: struct {
			Deleted    bool     `json:"deleted"`
			StrategyID string   `json:"strategyId"`
			Notes      []string `json:"notes"`
		}{true, d.StrategyID.String(), []string{"its files stay in the group"}},
		OperationID: opID,
		Summary:     "deleted a distribution strategy",
	}, nil
}

// strategiesWord is "one distribution strategy" or "N distribution
// strategies".
func strategiesWord(n int) string {
	if n == 1 {
		return "one distribution strategy"
	}
	return fmt.Sprintf("%d distribution strategies", n)
}

// plural is "s" for one, "" for more: "it holds", "they hold".
func plural(n int) string {
	if n == 1 {
		return "s"
	}
	return ""
}

// filesWord is "one file" or "N files".
func filesWord(n int) string {
	if n == 1 {
		return "one file"
	}
	return fmt.Sprintf("%d files", n)
}

// fileServiceError is how the operation files service's failures are
// reported: its verdicts on what it was given as refusals, anything else as
// a fault.
func fileServiceError(what string, err error) error {
	var bad *operationfiles.NameError
	switch {
	case errors.As(err, &bad):
		return refuse("%s", bad.Reason)
	case errors.Is(err, operationfiles.ErrTooLarge):
		return refuse("the file is over the largest an upload takes")
	case errors.Is(err, operationfiles.ErrGroupGone):
		return refuseNotFound("the group is gone, or is not this operation's")
	case errors.Is(err, operationfiles.ErrNotFound):
		return refuseNotFound("the file is gone")
	}
	return fmt.Errorf("%s: %w", what, err)
}
