package builds

import (
	"context"
	"fmt"
	"sort"

	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// Kind is a factory kind and its current build schema (the registry's
// latest). Instances are its registered instances, by id: a build needs one
// declaring the schema's version (Current). Icon is empty when none of its
// instances sent one.
type Kind struct {
	ModuleName string
	Schema     protocol.BuildSchema
	Instances  []KindInstance
	Icon       string
	IconLight  string // the icon on light themes; empty when Icon serves both
}

// KindInstance is a registered instance of a factory kind, as a build may
// name it: its factory version, whether it is a development instance
// (only builds pinned to it go there), the build schema it declares (what
// a build pinned to it follows), whether that schema's version is the
// kind's current one, and its commands, by id.
type KindInstance struct {
	Instance      string
	Version       string
	Dev           bool
	Schema        protocol.BuildSchema
	SchemaVersion int
	Current       bool
	Commands      []string
}

// Running counts the instances an Auto build can go to: those declaring
// the current schema version that are not development instances.
func (k Kind) Running() int {
	n := 0
	for _, i := range k.Instances {
		if i.Current && !i.Dev {
			n++
		}
	}
	return n
}

// Kinds returns every factory kind that declared a build schema, by name.
func (s *Service) Kinds(ctx context.Context) ([]Kind, error) {
	schemas, err := s.registry.LatestBuildSchemas(ctx)
	if err != nil {
		return nil, fmt.Errorf("load build schemas: %w", err)
	}
	active, err := s.registry.ListActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("list registered modules: %w", err)
	}
	icons, err := s.registry.LatestIcons(ctx, protocol.ServiceFactory)
	if err != nil {
		return nil, fmt.Errorf("load factory icons: %w", err)
	}
	out := make([]Kind, 0, len(schemas))
	for name, sc := range schemas {
		out = append(out, Kind{ModuleName: name, Schema: sc.BuildSchema, Instances: kindInstances(active, name, sc.Version),
			Icon: icons[name].Icon, IconLight: icons[name].IconLight})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ModuleName < out[j].ModuleName })
	return out, nil
}

// schema returns a factory kind's current build schema; nil when no instance
// of it declared one.
func (s *Service) schema(ctx context.Context, moduleName string) (*protocol.BuildSchema, error) {
	sc, err := s.registry.LatestBuildSchema(ctx, moduleName)
	if err != nil {
		return nil, fmt.Errorf("load build schema: %w", err)
	}
	if sc == nil {
		return nil, nil
	}
	return &sc.BuildSchema, nil
}

// instances returns the registered instances of a factory kind that declare
// build schema version.
func (s *Service) instances(ctx context.Context, moduleName string, version int) ([]models.Module, error) {
	active, err := s.registry.ListActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("list registered modules: %w", err)
	}
	return declaring(active, moduleName, version), nil
}

// kindInstances are the registered instances of factory kind moduleName
// that declare a build schema core reads, by id; Current those declaring
// version.
func kindInstances(mods []models.Module, moduleName string, version int) []KindInstance {
	out := []KindInstance{}
	for _, m := range mods {
		if m.Type != protocol.ServiceFactory || m.Name != moduleName || !m.Build.Current() || m.RPCQueue == "" {
			continue
		}
		ids := make([]string, len(m.Build.Commands))
		for i, c := range m.Build.Commands {
			ids[i] = c.ID
		}
		out = append(out, KindInstance{Instance: m.Instance, Version: m.Version, Dev: m.Dev, Schema: m.Build.BuildSchema,
			SchemaVersion: m.Build.Version, Current: m.Build.Version == version, Commands: ids})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Instance < out[j].Instance })
	return out
}

func declaring(mods []models.Module, moduleName string, version int) []models.Module {
	var out []models.Module
	for _, m := range mods {
		if m.Type == protocol.ServiceFactory && m.Name == moduleName && m.Build.Current() && m.Build.Version == version && m.RPCQueue != "" {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Instance < out[j].Instance })
	return out
}
