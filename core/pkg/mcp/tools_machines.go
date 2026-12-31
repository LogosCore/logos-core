package mcp

import (
	"context"
	"fmt"

	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type findMachinesArgs struct {
	OperationID string `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
	Search      string `json:"search,omitempty"       jsonschema:"Free-text match against hostname, machine key, OS, description, addresses and login users."`
	Limit       int    `json:"limit,omitempty"        jsonschema:"Page size, max 50."`
	Cursor      string `json:"cursor,omitempty"       jsonschema:"nextCursor from the previous page."`
}

type getMachineArgs struct {
	MachineID string `json:"machine_id" jsonschema:"Machine id."`
}

type createMachineArgs struct {
	IdempotencyKey
	OperationID string         `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
	Hostname    string         `json:"hostname"               jsonschema:"Host name."`
	Description string         `json:"description,omitempty"  jsonschema:"Role and significance. A sentence or two."`
	OS          string         `json:"os,omitempty"           jsonschema:"OS family in Go GOOS form ('windows', 'linux', 'darwin', 'freebsd', ...), or empty."`
	Interfaces  []interfaceArg `json:"interfaces,omitempty"   jsonschema:"Interfaces; they place the machine on a subnet."`
	Routes      []routeArg     `json:"routes,omitempty"       jsonschema:"Routing table."`
	Logins      []loginArg     `json:"logins,omitempty"       jsonschema:"Recorded logins; they draw the users lens."`
	visualIdentity
}

type updateMachineArgs struct {
	IdempotencyKey
	MachineID   string         `json:"machine_id"            jsonschema:"Machine id."`
	Hostname    string         `json:"hostname,omitempty"    jsonschema:"New name."`
	Description string         `json:"description,omitempty" jsonschema:"New description: what this machine is to the operation."`
	OS          string         `json:"os,omitempty"          jsonschema:"OS family in Go GOOS form ('windows', 'linux', 'darwin', 'freebsd', ...); edition/version belongs in description."`
	Interfaces  []interfaceArg `json:"interfaces,omitempty"  jsonschema:"REPLACES the interface list; send the full set."`
	Routes      []routeArg     `json:"routes,omitempty"      jsonschema:"REPLACES the route list; send the full set."`
	Logins      []loginArg     `json:"logins,omitempty"      jsonschema:"REPLACES the login list; send the full set."`
	visualIdentity
}

func registerMachineTools(s *Server) {
	register(s, &mcp.Tool{
		Name:        "find_machines",
		Description: "Search machines. Compact rows; get_machine has interfaces, routes and logins.",
	}, readTool, handleFindMachines)

	register(s, &mcp.Tool{
		Name:        "get_machine",
		Description: "One machine in full: interfaces, routes and recorded logins.",
	}, readTool, handleGetMachine)

	register(s, &mcp.Tool{
		Name:        "create_machine",
		Description: "Record a machine with its interfaces, routes and logins.",
	}, writeTool, handleCreateMachine)

	register(s, &mcp.Tool{
		Name:        "update_machine",
		Description: "Change a machine. Interface/route/login lists REPLACE; read first, send the full set.",
	}, writeTool, handleUpdateMachine)
}

func handleFindMachines(ctx context.Context, s *Server, args findMachinesArgs) (toolResult, error) {
	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}

	limit := clampPageSize(args.Limit)
	conn, err := s.deps.Machines.Machines(ctx, opID.String(), optionalString(args.Search), nil, nil,
		&limit, optionalString(args.Cursor), nil, nil)
	if err != nil {
		return toolResult{}, fmt.Errorf("failed to search machines: %w", err)
	}

	views := make([]findingMachineView, 0, len(conn.Edges))
	cursors := make([]string, 0, len(conn.Edges))
	for _, edge := range conn.Edges {
		views = append(views, toFindingMachineView(edge.Node))
		cursors = append(cursors, edge.Cursor)
	}

	result, err := connectionPage(views, cursors, endCursor(conn.PageInfo), totalNote(conn.TotalCount, len(views))...)
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{
		Payload:     result,
		OperationID: &opID,
		Summary:     fmt.Sprintf("searched machines (%d shown of %d)", result.Returned, conn.TotalCount),
	}, nil
}

func handleGetMachine(ctx context.Context, s *Server, args getMachineArgs) (toolResult, error) {
	machine, err := s.loadMachine(ctx, args.MachineID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}
	view, err := fittedMachineDetail(machine)
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{
		Payload:     view,
		OperationID: &machine.OperationID,
		Summary:     fmt.Sprintf("read machine %s", machine.Hostname),
	}, nil
}

func handleCreateMachine(ctx context.Context, s *Server, args createMachineArgs) (toolResult, error) {
	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}

	if err := args.validate(); err != nil {
		return toolResult{}, err
	}
	emoji, icon, color := args.apply()

	machine, err := s.deps.Machines.CreateMachine(ctx, opID.String(), model.CreateMachineInput{
		Hostname:    args.Hostname,
		Description: optionalString(args.Description),
		Os:          optionalString(args.OS),
		Emoji:       emoji,
		Icon:        icon,
		Color:       color,
		Interfaces:  toInterfaceInputs(args.Interfaces),
		Routes:      toRouteInputs(args.Routes),
		Logins:      toLoginInputs(args.Logins),
	})
	if err != nil {
		return toolResult{}, fmt.Errorf("failed to create machine: %w", err)
	}
	return toolResult{
		Payload:     toFindingMachineView(machine),
		OperationID: &opID,
		Summary:     fmt.Sprintf("created machine %s", machine.Hostname),
	}, nil
}

func handleUpdateMachine(ctx context.Context, s *Server, args updateMachineArgs) (toolResult, error) {
	machine, err := s.loadMachine(ctx, args.MachineID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}

	if err := args.validate(); err != nil {
		return toolResult{}, err
	}
	emoji, icon, color := args.apply()

	input := model.UpdateMachineInput{
		Hostname:    optionalString(args.Hostname),
		Description: optionalString(args.Description),
		Os:          optionalString(args.OS),
		Emoji:       emoji,
		Icon:        icon,
		Color:       color,
	}
	if args.Interfaces != nil {
		input.Interfaces = toInterfaceInputs(args.Interfaces)
	}
	if args.Routes != nil {
		input.Routes = toRouteInputs(args.Routes)
	}
	if args.Logins != nil {
		input.Logins = toLoginInputs(args.Logins)
	}

	updated, err := s.deps.Machines.UpdateMachine(ctx, args.MachineID, input)
	if err != nil {
		return toolResult{}, fmt.Errorf("failed to update machine: %w", err)
	}

	view, err := fittedMachineDetail(updated)
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{
		Payload:     view,
		OperationID: &machine.OperationID,
		Summary:     fmt.Sprintf("updated machine %s", updated.Hostname),
	}, nil
}
