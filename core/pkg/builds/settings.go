package builds

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/credentialrefs"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// ConnectionInput is one connection of a build: a channel kind,
// its connection settings (by the channel's connection schema; a field without
// a value takes its default) and the factory's connection parameter values
// for it. Name is given to the minion with the settings and is unique among
// the connections; empty, the connection is called <channel>-<position>.
// Description is the operators' note on it: core keeps it, and never puts it
// in a build request, so it cannot end up in an artifact.
type ConnectionInput struct {
	ModuleName string
	// Kind is the connection kind; empty: the first the target and the
	// channel both support, in the factory's order.
	Kind        string
	Name        string
	Description string
	Settings    map[string]any
	Values      map[string]any
	// Failover is the connection's own failover settings; nil: the
	// build's.
	Failover *protocol.ConnectionFailover
}

// MaxDescriptionLength bounds a build's and a connection's description, in
// characters.
const MaxDescriptionLength = 500

// connectionNamePattern: a connection is named like an endpoint.
var connectionNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,62}$`)

// compactConnections trims names and leaves empty values out, as compact does
// for a build's values.
func compactConnections(in []ConnectionInput) []ConnectionInput {
	out := make([]ConnectionInput, len(in))
	for i, c := range in {
		out[i] = ConnectionInput{
			ModuleName: strings.TrimSpace(c.ModuleName), Kind: strings.TrimSpace(c.Kind), Name: strings.TrimSpace(c.Name),
			Description: strings.TrimSpace(c.Description), Settings: compact(c.Settings), Values: compact(c.Values),
		}
		// Overrides that override nothing are none.
		if f := c.Failover; f != nil && (f.Auto != nil || f.FailAfter != 0) {
			out[i].Failover = f
		}
	}
	return out
}

// connectionName is a connection's name, or its default.
func connectionName(c ConnectionInput, i int) string {
	if c.Name != "" {
		return c.Name
	}
	return fmt.Sprintf("%s-%d", c.ModuleName, i+1)
}

// settings are what a build is made of.
type settings struct {
	Target   string
	Platform string
	Values   map[string]any
	Inputs   map[string][]InputItem
	// Commands are the ones picked, by id; nil for the target's defaults.
	Commands    []string
	Connections []ConnectionInput
}

// checked is what check learned about valid settings.
type checked struct {
	target   protocol.BuildTarget
	platform string
	fields   []protocol.FieldSpec // the target's on its platform, shared ones first
	// commands are the build's: the ones picked and the target's required
	// ones, in the schema's order.
	commands []string
	// channels are the connections' channel schemas, by connection index.
	channels []*protocol.ConnectionSchema
	// kinds are the connections' kinds, by connection index.
	kinds []string
	// fileIDs are the build files the values and connection values name.
	fileIDs []uuid.UUID
	// credentialIDs are the credentials the values, the connection values
	// and the connections' settings name.
	credentialIDs []uuid.UUID
	// inputs are immutable snapshots of the source builds bound to input slots.
	inputs        []models.BuildInputSnapshot
	inputBuildIDs []uuid.UUID
}

// problems collects validation problems by where they are.
type problems map[string]string

func (p problems) add(key, format string, args ...any) { p[key] = fmt.Sprintf(format, args...) }

func (p problems) err(message string) error {
	if len(p) == 0 {
		return nil
	}
	return &ValidationError{Message: message, Problems: p}
}

// check validates settings for operation op against schema. Problems come
// back in out; err is for failures to check.
func (s *Service) check(ctx context.Context, op uuid.UUID, schema protocol.BuildSchema, st settings) (c checked, out problems, err error) {
	out = problems{}
	t, ok := schema.Target(st.Target)
	if !ok {
		out.add("target", "not a target of this factory")
		return c, out, nil
	}
	files := map[uuid.UUID]bool{}
	creds := map[uuid.UUID]bool{}
	derivedPlatform, err := s.checkInputs(ctx, op, t, strings.TrimSpace(st.Platform), st.Inputs, &c, out, files)
	if err != nil {
		return c, out, err
	}
	platform := strings.TrimSpace(st.Platform)
	if t.PlatformFrom != "" && derivedPlatform != "" {
		if platform == "" {
			platform = derivedPlatform
		} else if platform != derivedPlatform {
			out.add("platform", "must match input %q platform %q (got %q)", t.PlatformFrom, derivedPlatform, platform)
		}
	}
	// The fields of its platform: one that does not apply there takes no
	// value, and its default is not filled in.
	c.target, c.platform, c.fields = t, platform, schema.PlatformFields(t, platform)
	switch {
	case platform == "":
		out.add("platform", "a platform is required")
	case !t.HasPlatform(platform):
		if _, already := out["platform"]; !already {
			out.add("platform", "not a platform of target %q", t.ID)
		}
	}

	if err := s.checkValues(ctx, op, "values.", c.fields, st.Values, out, files, creds); err != nil {
		return c, out, err
	}
	for k, reason := range schema.OffPlatformValues(t, platform, st.Values) {
		out.add("values."+k, "%s", reason)
	}
	if t.IsBundle() {
		if len(st.Commands) > 0 {
			out.add("commands", "a bundle target takes no commands")
		}
		if len(st.Connections) > 0 {
			out.add("connections", "a bundle target takes no connections")
		}
		c.fileIDs = slices.SortedFunc(maps.Keys(files), func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
		c.credentialIDs = slices.SortedFunc(maps.Keys(creds), func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
		return c, out, nil
	}
	c.commands = commandsFor(schema, t, platform, st.Commands, out)

	if len(st.Connections) == 0 {
		out.add("connections", "at least one connection is required")
	}
	c.channels = make([]*protocol.ConnectionSchema, len(st.Connections))
	c.kinds = make([]string, len(st.Connections))
	named := map[string]int{} // connection index by name
	for i, conn := range st.Connections {
		key := fmt.Sprintf("connections[%d]", i)
		name := connectionName(conn, i)
		j, taken := named[name]
		switch {
		case conn.Name != "" && !connectionNamePattern.MatchString(conn.Name):
			out.add(key+".name", "must match %s", connectionNamePattern)
		case taken:
			out.add(key+".name", "connection %d is called %q too", j+1, name)
		default:
			named[name] = i
		}
		if utf8.RuneCountInString(conn.Description) > MaxDescriptionLength {
			out.add(key+".description", "longer than %d characters", MaxDescriptionLength)
		}
		if conn.ModuleName == "" {
			out.add(key, "a channel is required")
			continue
		}
		cs, err := s.channels.Schema(ctx, conn.ModuleName)
		if err != nil {
			return c, out, err
		}
		if cs == nil {
			out.add(key, "no %q channel has declared minion connection settings", conn.ModuleName)
			continue
		}
		c.channels[i] = cs
		if !schema.Supports(t, conn.ModuleName, cs.Version) {
			out.add(key, "target %q cannot connect through channel %q version %d", t.ID, conn.ModuleName, cs.Version)
			continue
		}
		// The kind: one the target and the channel both support.
		usable := protocol.UsableKinds(schema.TargetKinds(t, conn.ModuleName), cs.SupportedKinds())
		kind := conn.Kind
		switch {
		case kind == "" && len(usable) > 0:
			kind = usable[0]
		case kind == "":
			out.add(key+".kind", "target %q and channel %q share no connection kind", t.ID, conn.ModuleName)
			continue
		case !slices.Contains(usable, kind):
			out.add(key+".kind", "%q is not a kind target %q and channel %q both support (%s)", kind, t.ID,
				conn.ModuleName, strings.Join(usable, ", "))
			continue
		}
		c.kinds[i] = kind
		if codec := schema.TargetCodec(t); cs.IsAgentless(kind) && !codec.Agentless() {
			// Its channel acts as the minion with core's keys and speaks
			// core's codec alone (docs: Codecs, A build's codec).
			out.add(key+".kind", "%s is agentless: its channel speaks core's CBOR envelope and suite, not target %q's (%s, %s)",
				kind, t.ID, codec.Envelope, cmp.Or(codec.Suite, "no suite"))
			continue
		}
		if err := s.checkValues(ctx, op, key+".settings.", cs.KindFields(kind), conn.Settings, out, files, creds); err != nil {
			return c, out, err
		}
		ch, _ := schema.Channel(conn.ModuleName)
		if err := s.checkValues(ctx, op, key+".values.", ch.KindFields(kind), conn.Values, out, files, creds); err != nil {
			return c, out, err
		}
	}
	c.fileIDs = slices.SortedFunc(maps.Keys(files), func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	c.credentialIDs = slices.SortedFunc(maps.Keys(creds), func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	return c, out, nil
}

// commandsFor resolves a build's commands for target t and platform: the
// ones picked, or the defaults of the target and platform when none are
// named (nil), with the required ones always, and what each composite among
// them uses, in the schema's order (protocol.BuildSchema.PickCommands). A
// composite with no op of its own builds nothing: a session of the build has
// it once it has what it uses. Each one picked must be a command of t, on
// the platform (protocol.BuildCommand.Platforms), picked once.
func commandsFor(schema protocol.BuildSchema, t protocol.BuildTarget, platform string, picked []string, out problems) []string {
	if picked == nil {
		return schema.PickCommands(t, platform, schema.DefaultCommands(t, platform))
	}
	seen := make(map[string]bool, len(picked))
	for i, id := range picked {
		key := fmt.Sprintf("commands[%d]", i)
		c, ok := schema.Command(id)
		switch {
		case !ok:
			out.add(key, "%q is not a command of this factory", id)
		case !c.For(t.ID):
			out.add(key, "%q is not a command of target %q", id, t.ID)
		case !c.OnPlatform(platform):
			out.add(key, "%q is only for %s", id, strings.Join(c.Platforms, ", "))
		case seen[id]:
			out.add(key, "%q is picked twice", id)
		}
		seen[id] = true
	}
	return schema.PickCommands(t, platform, picked)
}

// checkValues checks values against fields: no undeclared keys, every value
// valid, required ones set, and file values naming a fitting build file of
// op, whose ids go into files. A field whose condition (When: a channel's
// connection field) does not hold takes no value and is not required, as
// protocol.ValidateFieldValues has it.
func (s *Service) checkValues(ctx context.Context, op uuid.UUID, prefix string, fields []protocol.FieldSpec, values map[string]any, out problems,
	files, creds map[uuid.UUID]bool) error {
	declared := make(map[string]protocol.FieldSpec, len(fields))
	for _, f := range fields {
		declared[f.Key] = f
	}
	for key := range values {
		if _, ok := declared[key]; !ok {
			out.add(prefix+key, "not a declared field")
		}
	}
	for _, f := range fields {
		v, ok := values[f.Key]
		if !protocol.FieldApplies(f, fields, values) {
			if ok && v != nil {
				out.add(prefix+f.Key, "only when %s", f.When.String())
			}
			continue
		}
		if !ok || v == nil {
			if f.Required && f.Default == nil {
				out.add(prefix+f.Key, "value is required")
			}
			continue
		}
		if err := protocol.ValidateValue(f, v); err != nil {
			out.add(prefix+f.Key, "%v", err)
			continue
		}
		if f.Type == protocol.FieldCredential || f.Type == protocol.FieldCredentialList {
			if s.creds == nil {
				out.add(prefix+f.Key, "core resolves no credentials here")
				continue
			}
			one := []protocol.FieldSpec{f}
			problems, err := s.creds.Check(ctx, op, one, map[string]any{f.Key: v})
			if err != nil {
				return err
			}
			if reason, bad := problems[f.Key]; bad {
				out.add(prefix+f.Key, "%s", reason)
				continue
			}
			for _, id := range credentialrefs.IDs(one, map[string]any{f.Key: v}) {
				creds[id] = true
			}
			continue
		}
		if f.Type != protocol.FieldFile {
			continue
		}
		id := v.(string)
		file, err := s.fileOf(ctx, op, id)
		if errors.Is(err, ErrFileNotFound) {
			out.add(prefix+f.Key, "no such build file in this operation")
			continue
		}
		if err != nil {
			return err
		}
		if err := protocol.ValidateFile(f, file.Protocol()); err != nil {
			out.add(prefix+f.Key, "%s: %v", file.Name, err)
			continue
		}
		files[file.FileID] = true
	}
	return nil
}

// fileOf returns a build file of operation op, by the id a value names it
// by.
func (s *Service) fileOf(ctx context.Context, op uuid.UUID, id string) (*models.BuildFile, error) {
	fid, err := uuid.Parse(id)
	if err != nil {
		return nil, ErrFileNotFound
	}
	return s.file(ctx, op, fid)
}

// file returns a build file of operation op.
func (s *Service) file(ctx context.Context, op, fid uuid.UUID) (*models.BuildFile, error) {
	f, err := s.repos.Files.FindByFileID(ctx, fid)
	if repository.IsNotFound(err) || (err == nil && f.OperationID != op) {
		return nil, ErrFileNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load build file: %w", err)
	}
	return f, nil
}

// compact drops values that leave a field unset: null, "" and [].
func compact(values map[string]any) map[string]any {
	out := make(map[string]any, len(values))
	for k, v := range values {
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

// checkInputs validates st.Inputs against t.Inputs, records snapshots and
// distinct build/file IDs on c and files, and returns the platform of
// t.PlatformFrom's bound input when resolved.
func (s *Service) checkInputs(
	ctx context.Context,
	op uuid.UUID,
	t protocol.BuildTarget,
	buildPlatform string,
	given map[string][]InputItem,
	c *checked,
	out problems,
	files map[uuid.UUID]bool,
) (string, error) {
	declared := make(map[string]protocol.BuildInput, len(t.Inputs))
	for _, in := range t.Inputs {
		declared[in.Key] = in
	}
	for k := range given {
		if _, ok := declared[k]; !ok {
			out.add("inputs."+k, "not a declared input of target %q", t.ID)
		}
	}

	distinctBuilds := map[uuid.UUID]bool{}
	distinctItems := map[string]bool{}
	totalSupplied := 0
	derivedPlatform := ""
	for _, in := range t.Inputs {
		var items []InputItem
		for _, raw := range given[in.Key] {
			raw.BuildID = strings.TrimSpace(raw.BuildID)
			raw.FileID = strings.TrimSpace(raw.FileID)
			raw.Platform = strings.TrimSpace(raw.Platform)
			if raw.BuildID == "" && raw.FileID == "" {
				continue
			}
			items = append(items, raw)
		}
		if len(items) == 0 {
			if in.Required {
				if in.AllowFiles {
					out.add("inputs."+in.Key, "an input build or file is required")
				} else {
					out.add("inputs."+in.Key, "an input build is required")
				}
			}
			continue
		}
		totalSupplied += len(items)
		if !in.Multiple && len(items) > 1 {
			out.add("inputs."+in.Key, "takes a single item, got %d", len(items))
			continue
		}
		if in.Multiple && len(items) > in.EffectiveMaxItems() {
			out.add("inputs."+in.Key, "at most %d items", in.EffectiveMaxItems())
			continue
		}
		seenInSlot := map[string]bool{}
		for i, item := range items {
			itemKey := fmt.Sprintf("inputs.%s[%d]", in.Key, i)
			if !in.Multiple {
				itemKey = "inputs." + in.Key
			}
			if item.BuildID != "" && item.FileID != "" {
				out.add(itemKey, "specify either build_id or file_id, not both")
				continue
			}
			overrideName := strings.TrimSpace(item.Filename)
			if overrideName != "" && !isValidPlainFilename(overrideName) {
				out.add(itemKey+".filename", "must be a plain filename without path separators")
				continue
			}
			if item.FileID != "" {
				if !in.AllowFiles {
					out.add(itemKey, "slot %q does not accept raw files", in.Key)
					continue
				}
				fid, err := uuid.Parse(item.FileID)
				if err != nil {
					out.add(itemKey, "invalid file ID")
					continue
				}
				seenKey := "file:" + fid.String()
				if seenInSlot[seenKey] {
					out.add(itemKey, "%q is listed twice", fid.String())
					continue
				}
				seenInSlot[seenKey] = true
				f, err := s.file(ctx, op, fid)
				if errors.Is(err, ErrFileNotFound) {
					out.add(itemKey, "no such build file in this operation")
					continue
				}
				if err != nil {
					return "", err
				}
				if err := protocol.ValidateFile(protocol.FieldSpec{
					Key:     in.Key,
					Type:    protocol.FieldFile,
					Accept:  in.AcceptFiles,
					MaxSize: in.MaxFileSize,
				}, f.Protocol()); err != nil {
					out.add(itemKey, "%s: %v", f.Name, err)
					continue
				}
				metaInput := compact(item.Metadata)
				metaProbs := protocol.ValidateFieldValues(in.FileMetadata, metaInput)
				for mk, msg := range metaProbs {
					out.add(itemKey+".metadata."+mk, "%s", msg)
				}
				resolvedMeta := protocol.ResolveFieldValues(in.FileMetadata, metaInput)
				itemPlatform := item.Platform
				if in.Key == t.PlatformFrom && len(items) == 1 {
					if itemPlatform != "" && buildPlatform != "" && itemPlatform != buildPlatform {
						out.add("platform", "must match input %q platform %q (got %q)", t.PlatformFrom, itemPlatform, buildPlatform)
					}
					itemPlatform = cmp.Or(buildPlatform, itemPlatform)
					if itemPlatform != "" {
						derivedPlatform = itemPlatform
						if in.Accepts != nil && len(in.Accepts.Platforms) > 0 {
							if err := (&protocol.ArtifactAccepts{Platforms: in.Accepts.Platforms}).Matches(protocol.BuildArtifact{Platform: itemPlatform}); err != nil {
								out.add("platform", "%v", err)
							}
						}
					}
				} else if in.Accepts != nil && len(in.Accepts.Platforms) > 0 {
					if itemPlatform == "" {
						out.add(itemKey+".platform", "a platform is required")
					} else if err := (&protocol.ArtifactAccepts{Platforms: in.Accepts.Platforms}).Matches(protocol.BuildArtifact{Platform: itemPlatform}); err != nil {
						out.add(itemKey+".platform", "%v", err)
					}
				} else {
					itemPlatform = cmp.Or(itemPlatform, "any/any")
				}
				if len(metaProbs) > 0 {
					continue
				}
				distinctItems[seenKey] = true
				files[f.FileID] = true
				fidCopy := f.FileID
				c.inputs = append(c.inputs, models.BuildInputSnapshot{
					Key:       in.Key,
					Source:    protocol.BuildInputSourceFile,
					FileID:    &fidCopy,
					Filename:  cmp.Or(overrideName, f.Name),
					Size:      f.Size,
					SHA256:    f.SHA256,
					MediaType: f.MediaType,
					Platform:  itemPlatform,
					Metadata:  models.JSONMap(resolvedMeta),
				})
				continue
			}

			bid, err := uuid.Parse(item.BuildID)
			if err != nil {
				out.add(itemKey, "invalid build ID")
				continue
			}
			if in.RequireBuildFilename && overrideName == "" {
				out.add(itemKey+".filename", "a filename is required for build inputs")
				continue
			}
			seenKey := "build:" + bid.String()
			if seenInSlot[seenKey] {
				out.add(itemKey, "%q is listed twice", bid.String())
				continue
			}
			seenInSlot[seenKey] = true
			src, err := s.repos.Builds.FindByBuildID(ctx, bid)
			if repository.IsNotFound(err) || (err == nil && src.OperationID != op) {
				out.add(itemKey, "no such build in this operation")
				continue
			}
			if err != nil {
				return "", fmt.Errorf("load input build: %w", err)
			}
			if src.State != models.BuildStateSucceeded || src.Artifact == nil {
				out.add(itemKey, "build %s has not succeeded (%s)", bid, src.State)
				continue
			}
			if src.Artifact.Deleted {
				out.add(itemKey, "build %s's artifact bytes were deleted", bid)
				continue
			}
			desc := s.artifactDescriptorOf(ctx, src)
			if in.Key == t.PlatformFrom && len(items) == 1 {
				derivedPlatform = desc.Platform
			}
			if err := in.Accepts.Matches(desc); err != nil {
				out.add(itemKey, "%v", err)
				continue
			}
			distinctBuilds[src.BuildID] = true
			distinctItems[seenKey] = true
			c.inputs = append(c.inputs, models.BuildInputSnapshot{
				Key:         in.Key,
				Source:      protocol.BuildInputSourceBuild,
				BuildID:     src.BuildID,
				Description: src.Description,
				ModuleName:  src.ModuleName,
				Target:      src.Target,
				Filename:    cmp.Or(overrideName, desc.Filename),
				Size:        desc.Size,
				SHA256:      desc.SHA256,
				MediaType:   desc.MediaType,
				Format:      desc.Format,
				Platform:    desc.Platform,
				Traits:      slices.Clone(desc.Traits),
			})
		}
	}
	if len(distinctItems) > protocol.MaxBuildTotalInputs {
		out.add("inputs", "at most %d distinct inputs (%d given)", protocol.MaxBuildTotalInputs, len(distinctItems))
	}
	if t.IsBundle() && totalSupplied == 0 && len(t.Inputs) > 0 {
		anyRequired := slices.ContainsFunc(t.Inputs, func(x protocol.BuildInput) bool { return x.Required })
		if !anyRequired {
			out.add("inputs", "a bundle build requires at least one input")
		}
	}
	c.inputBuildIDs = slices.SortedFunc(maps.Keys(distinctBuilds), func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	return derivedPlatform, nil
}

// artifactDescriptorOf returns src's BuildArtifact descriptor, synthesizing
// Format and Platform from src's stored schema for builds recorded before
// self-describing artifacts.
func (s *Service) artifactDescriptorOf(ctx context.Context, src *models.Build) protocol.BuildArtifact {
	a := src.Artifact
	desc := protocol.BuildArtifact{
		Filename:  a.Filename,
		Size:      a.Size,
		SHA256:    a.SHA256,
		MediaType: a.MediaType,
		Format:    a.Format,
		Platform:  cmp.Or(a.Platform, src.Platform, "any/any"),
		Traits:    slices.Clone(a.Traits),
		Metadata:  maps.Clone(map[string]any(a.Metadata)),
	}
	if desc.Format == "" {
		if sc, err := s.BuildSchema(ctx, src); err == nil && sc != nil {
			if tgt, ok := sc.Target(src.Target); ok {
				desc.Format = tgt.Format
				if len(desc.Traits) == 0 && len(tgt.Traits) > 0 {
					desc.Traits = slices.Clone(tgt.Traits)
				}
			}
		}
	}
	if desc.Format == "" {
		if cur, err := s.schema(ctx, src.ModuleName); err == nil && cur != nil {
			if tgt, ok := cur.Target(src.Target); ok {
				desc.Format = tgt.Format
				if len(desc.Traits) == 0 && len(tgt.Traits) > 0 {
					desc.Traits = slices.Clone(tgt.Traits)
				}
			}
		}
	}
	if desc.Format == "" {
		desc.Format = "bin"
	}
	return desc
}
