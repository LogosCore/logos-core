package mcp

import (
	"context"
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"

	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Tunnels (docs: contracts/minion-messages/tunnels.md, contracts/vpn-front):
// the paths the team's minions open into their networks, read; and, for a
// key that allows tunnels, a proxy or a forward opened for the agent's own
// tools. VPN keys, routes, caps and desktops stay with operators.

// tunnelListPage is how many of each kind find_tunnels reads.
const tunnelListPage = 50

type findTunnelsArgs struct {
	OperationID string `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
	Search      string `json:"search,omitempty"       jsonschema:"Matches a tunnel's port, destination, session and who opened it."`
}

type getTunnelStreamsArgs struct {
	TaskID string `json:"task_id"          jsonschema:"The tunnel's task (find_tunnels)."`
	Search string `json:"search,omitempty" jsonschema:"Matches the client's address and the destination."`
	State  string `json:"state,omitempty"  jsonschema:"OPEN or ENDED."`
	Limit  int    `json:"limit,omitempty"  jsonschema:"Page size, max 50."`
	Cursor string `json:"cursor,omitempty" jsonschema:"nextCursor from the previous page: older streams."`
}

type openProxyArgs struct {
	IdempotencyKey
	SessionID string `json:"session_id"         jsonschema:"The session whose minion carries it."`
	Front     string `json:"front,omitempty"    jsonschema:"socks (default: a SOCKS5 proxy), http (an HTTP proxy) or forward (every connection to host:to)."`
	Host      string `json:"host,omitempty"     jsonschema:"forward: the destination, as the minion's host reaches it."`
	To        int    `json:"to,omitempty"       jsonschema:"forward: the destination's port."`
	Command   string `json:"command,omitempty"  jsonschema:"The session's tunnel command to open it with; omitted: the first that opens this front."`
}

func registerTunnelTools(s *Server) {
	register(s, &mcp.Tool{
		Name: "find_tunnels",
		Description: "An operation's open tunnels: proxies and forwards on core's ports (where to reach them), reverse " +
			"forwards minions listen with, VPNs with their routes; each its session, destination, streams and who opened it.",
	}, readTool, handleFindTunnels)

	register(s, &mcp.Tool{
		Name:        "get_tunnel_streams",
		Description: "What went through a tunnel: each connection's client, destination, bytes and times.",
	}, readTool, handleGetTunnelStreams)

	register(s, &mcp.Tool{
		Name: "open_proxy",
		Description: "Open a SOCKS or HTTP proxy, or a port forward, through a session's minion, for your own tools to " +
			"reach its network; answers where to reach it. Needs a key that allows tunnels. Stop it with cancel_minion_task.",
	}, commandTool, handleOpenProxy)
}

// tunnelView is one open tunnel as find_tunnels lists it.
type tunnelView struct {
	Kind     string   `json:"kind"`
	TaskID   string   `json:"taskId"`
	Session  string   `json:"session"`
	Front    string   `json:"front,omitempty"`
	Reach    string   `json:"reach,omitempty"`
	To       string   `json:"to,omitempty"`
	Routes   []string `json:"routes,omitempty"`
	Clients  int      `json:"clients,omitempty"`
	Open     int      `json:"openStreams"`
	Streams  int      `json:"streams"`
	OpenedBy string   `json:"openedBy"`
	OpenedAt string   `json:"openedAt"`
	StopsAt  string   `json:"stopsIfIdleAt,omitempty"`
	Waiting  bool     `json:"notListening,omitempty"`
}

func handleFindTunnels(ctx context.Context, s *Server, args findTunnelsArgs) (toolResult, error) {
	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}
	op, search, first := opID.String(), optionalString(args.Search), tunnelListPage
	var out []tunnelView
	var notes []string
	if ports, err := s.deps.MinionTasks.OperationalPorts(ctx, &op, search, &first, nil, nil, nil); err != nil {
		notes = append(notes, "core's ports could not be read")
	} else {
		// The connections' edges, as the resolver fills them: their nodes
		// are a GraphQL field resolver, which a call in process never runs.
		for _, e := range ports.Edges {
			p := e.Node
			v := tunnelView{Kind: "port", TaskID: p.TaskID, Session: fmt.Sprintf("#%d %s", p.SessionNumber, p.SessionID), Front: p.Front,
				Reach: reachOf(p.Address, p.Port), To: firstOf(p.To, p.Path, p.Program), Open: p.Open, Streams: p.Streams,
				OpenedBy: orID(p.OpenedByName, p.OpenedBy), OpenedAt: p.OpenedAt, StopsAt: deref(p.StopsAt), Waiting: !p.Listening}
			out = append(out, v)
		}
		if ports.TotalCount > len(ports.Edges) {
			notes = append(notes, fmt.Sprintf("%d of %d ports shown: narrow search", len(ports.Edges), ports.TotalCount))
		}
	}
	if listeners, err := s.deps.MinionTasks.MinionListeners(ctx, &op, search, &first, nil, nil, nil); err != nil {
		notes = append(notes, "the reverse forwards could not be read")
	} else {
		for _, e := range listeners.Edges {
			l := e.Node
			where := deref(l.Bound)
			if where == "" {
				where = net.JoinHostPort(l.Bind, strconv.Itoa(l.Listen))
			}
			if l.UDP {
				where += " (udp)"
			}
			out = append(out, tunnelView{Kind: "reverse", TaskID: l.TaskID, Session: fmt.Sprintf("#%d %s", l.SessionNumber, l.SessionID),
				Front: l.Front, Reach: "the minion's host listens on " + where, To: deref(l.To), Open: l.Open, Streams: l.Streams,
				OpenedBy: orID(l.OpenedByName, l.OpenedBy), OpenedAt: l.OpenedAt, StopsAt: deref(l.StopsAt), Waiting: !l.Listening})
		}
		if listeners.TotalCount > len(listeners.Edges) {
			notes = append(notes, fmt.Sprintf("%d of %d reverse forwards shown: narrow search", len(listeners.Edges), listeners.TotalCount))
		}
	}
	if vpns, err := s.deps.MinionTasks.VPNTunnels(ctx, &op, search, &first, nil, nil, nil); err != nil {
		notes = append(notes, "the VPNs could not be read")
	} else {
		for _, e := range vpns.Edges {
			v := e.Node
			out = append(out, tunnelView{Kind: "vpn", TaskID: v.TaskID, Session: fmt.Sprintf("#%d %s", v.SessionNumber, v.SessionID),
				Routes: v.Routes, Clients: v.Clients, Open: v.Open, Streams: v.Streams, OpenedBy: orID(v.OpenedByName, v.OpenedBy),
				OpenedAt: v.OpenedAt, StopsAt: deref(v.StopsAt), Waiting: !v.Listening})
		}
		if vpns.TotalCount > len(vpns.Edges) {
			notes = append(notes, fmt.Sprintf("%d of %d VPNs shown: narrow search", len(vpns.Edges), vpns.TotalCount))
		}
	}
	if len(out) == 0 && len(notes) == 0 {
		notes = append(notes, "no tunnel is open")
	}
	return toolResult{
		Payload: struct {
			Tunnels []tunnelView `json:"tunnels"`
			Notes   []string     `json:"notes,omitempty"`
		}{out, notes},
		OperationID: &opID,
		Summary:     fmt.Sprintf("listed %d tunnels", len(out)),
	}, nil
}

// reachOf is where a tool reaches a port: its address, or core's host.
func reachOf(address *string, port int) string {
	host := deref(address)
	if host == "" {
		host = "<core's host>"
	}
	return net.JoinHostPort(host, strconv.Itoa(port))
}

func firstOf(vals ...*string) string {
	for _, v := range vals {
		if deref(v) != "" {
			return *v
		}
	}
	return ""
}

func orID(name *string, id string) string {
	if deref(name) != "" {
		return *name
	}
	return id
}

// tunnelStreamView is one connection through a tunnel.
type tunnelStreamView struct {
	Stream   int    `json:"stream"`
	Client   string `json:"client"`
	To       string `json:"to"`
	State    string `json:"state"`
	OpenedAt string `json:"openedAt"`
	EndedAt  string `json:"endedAt,omitempty"`
	Up       int    `json:"bytesUp"`
	Down     int    `json:"bytesDown"`
	Result   string `json:"result,omitempty"`
}

func handleGetTunnelStreams(ctx context.Context, s *Server, args getTunnelStreamsArgs) (toolResult, error) {
	t, err := s.loadMinionTask(ctx, args.TaskID)
	if err != nil {
		return toolResult{}, err
	}
	state := strings.ToUpper(strings.TrimSpace(args.State))
	if state != "" && state != "OPEN" && state != "ENDED" {
		return toolResult{}, refuse("state is OPEN or ENDED, not %q", args.State)
	}
	limit := clampPageSize(args.Limit)
	page, err := s.deps.MinionTasks.MinionTunnelStreams(ctx, t.ID, &limit, optionalString(args.Cursor), optionalString(args.Search), optionalString(state))
	if err != nil {
		return toolResult{}, toolError("failed to read the tunnel's streams", err)
	}
	views := make([]tunnelStreamView, 0, len(page.Nodes))
	for _, st := range page.Nodes {
		to := firstOf(st.Path, st.Program)
		if to == "" {
			to = net.JoinHostPort(st.Host, strconv.Itoa(st.Port))
		}
		if st.UDP {
			to += " (udp)"
		}
		result := deref(st.End)
		if msg := deref(st.Msg); msg != "" {
			result = strings.TrimSpace(result + ": " + msg)
		} else if r := deref(st.Result); r != "" && result == "" {
			result = r
		}
		views = append(views, tunnelStreamView{Stream: st.Stream, Client: st.Client, To: to, State: st.State, OpenedAt: st.OpenedAt,
			EndedAt: deref(st.EndedAt), Up: st.Up, Down: st.Down, Result: result})
	}
	older := ""
	if page.PageInfo != nil && page.PageInfo.HasPreviousPage && page.PageInfo.StartCursor != nil {
		older = *page.PageInfo.StartCursor
	}
	var notes []string
	if taskEnded(t) {
		notes = append(notes, "its task ended: core keeps no streams of an ended tunnel, only their counts")
	}
	result, err := newPage(views, older, notes...)
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{Payload: result, OperationID: parseOp(t.OperationID), Summary: "read a tunnel's streams"}, nil
}

func handleOpenProxy(ctx context.Context, s *Server, args openProxyArgs) (toolResult, error) {
	agent := gqlctx.AuthFromContext(ctx).Agent
	if agent == nil || !agent.AllowTunnels {
		return toolResult{}, refuse("this agent key may not open tunnels; ask the operator to allow tunnels on it")
	}
	if agent.ApproveCommands {
		return toolResult{}, refuse("this agent key asks before each command, and a tunnel opens its port as it is queued: it cannot open one")
	}
	if strings.TrimSpace(args.SessionID) == "" {
		return toolResult{}, refuse("give session_id: a tunnel opens on the session named, never on a guess")
	}
	front := strings.ToLower(strings.TrimSpace(args.Front))
	if front == "" {
		front = protocol.FrontSOCKS
	}
	values := map[string]any{protocol.ParamFront: front, protocol.ParamPort: 0}
	switch front {
	case protocol.FrontSOCKS, protocol.FrontHTTP:
	case protocol.FrontForward:
		if strings.TrimSpace(args.Host) == "" || args.To <= 0 || args.To > 65535 {
			return toolResult{}, refuse("a forward takes host and to: where each connection goes, as the minion's host reaches it")
		}
		values[protocol.ParamHost], values[protocol.ParamTo] = strings.TrimSpace(args.Host), args.To
	default:
		return toolResult{}, refuse("front is socks, http or forward, not %q (desktops, terminals and VPNs are the operators')", args.Front)
	}
	sess, err := s.loadSession(ctx, args.SessionID)
	if err != nil {
		return toolResult{}, err
	}
	commands, err := s.deps.MinionTasks.MinionSessionCommands(ctx, sess.ID)
	if err != nil {
		return toolResult{}, toolError("failed to read the session's commands", err)
	}
	cmd := pickTunnelCommand(agent, commands, front, strings.TrimSpace(args.Command))
	if cmd == nil {
		return toolResult{}, refuse("session #%d's minion has no tunnel command that opens %s", sess.Number, front)
	}
	queued, err := handleQueueMinionTask(ctx, s, queueMinionTaskArgs{SessionID: sess.ID, Command: cmd.ID, Args: values})
	if err != nil {
		return toolResult{}, err
	}
	row, _ := queued.Payload.(queuedView)
	// The task as queued: its tunnel's front and destination are read from
	// its args (a task of its id alone read as a SOCKS proxy going nowhere).
	task, readErr := s.deps.MinionTasks.MinionTask(ctx, row.ID)
	if readErr != nil || task == nil {
		task = &model.MinionTask{ID: row.ID, Args: values, Action: cmd.Action}
	}
	// The task is queued whatever this read says: where to reach it, when
	// it cannot be read now, is find_tunnels' to say.
	tun, tunErr := s.deps.MinionTasks.Tunnel(ctx, task)
	if tunErr != nil || tun == nil || tun.Port == 0 {
		row.Notes = append(row.Notes, "it is queued, but where to reach it could not be read: find_tunnels lists it once it listens")
		return toolResult{Payload: row, OperationID: queued.OperationID, //nolint:nilerr // the tunnel opened; its note says what is missing
			Summary: fmt.Sprintf("opened a %s on #%d", front, sess.Number)}, nil
	}
	reach := reachOf(tun.Address, tun.Port)
	scheme := map[string]string{protocol.FrontSOCKS: "socks5h://", protocol.FrontHTTP: "http://"}[front]
	notes := []string{"stop it with cancel_minion_task when done; core also stops it after a while with no connection"}
	if deref(tun.Address) == "" {
		notes = append(notes, "<core's host> is the host you reach core at")
	}
	return toolResult{
		Payload: struct {
			TaskID string   `json:"taskId"`
			Front  string   `json:"front"`
			Reach  string   `json:"reach"`
			URL    string   `json:"url,omitempty"`
			To     string   `json:"to,omitempty"`
			Notes  []string `json:"notes"`
		}{row.ID, front, reach, prefixed(scheme, reach), deref(tun.To), notes},
		OperationID: queued.OperationID,
		Summary:     fmt.Sprintf("opened a %s on #%d at %s", front, sess.Number, reach),
	}, nil
}

func prefixed(scheme, reach string) string {
	if scheme == "" {
		return ""
	}
	return scheme + reach
}

// pickTunnelCommand is the session's tunnel command that opens front: the
// one named, else the first (the factory's preference) that the key may
// give; never a legacy one. With none the key may give, the first, whose
// refusal names the key's list.
func pickTunnelCommand(agent *gqlctx.AgentInfo, commands []*model.BuildCommand, front, named string) *model.BuildCommand {
	var first *model.BuildCommand
	for _, c := range commands {
		if deref(c.Action) != protocol.ActionTunnel || c.Legacy || (named != "" && c.ID != named) || !opensFront(c, front) {
			continue
		}
		if named != "" || agent.MayRun(c.ID) {
			return c
		}
		if first == nil {
			first = c
		}
	}
	return first
}

// opensFront reports whether a tunnel command's front param offers front.
func opensFront(c *model.BuildCommand, front string) bool {
	for _, p := range c.Params {
		if p.Key == protocol.ParamFront && slices.ContainsFunc(p.Options, func(o *model.ModuleEnumOption) bool { return o.Value == front }) {
			return true
		}
	}
	return false
}
