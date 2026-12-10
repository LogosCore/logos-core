package mcp

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
)

// tunnelWorld adds the tunnels' lists to taskWorld's tasks. Its lists answer
// with edges alone, as the resolver does (nodes is a GraphQL field resolver).
type tunnelWorld struct {
	*taskWorld
	port int
}

func (tw *tunnelWorld) OperationalPorts(context.Context, *string, *string, *int, *string, *int, *string) (*model.OperationalPortConnection, error) {
	return &model.OperationalPortConnection{Edges: []*model.OperationalPortEdge{{Node: &model.OperationalPort{TaskID: "t1", SessionNumber: 12,
		SessionID: "s1", Front: "socks", Port: 40123, OpenedBy: "u1", OpenedByName: strPtr("alice"), Listening: true, Open: 1, Streams: 9}}},
		TotalCount: 1}, nil
}

func (tw *tunnelWorld) MinionListeners(context.Context, *string, *string, *int, *string, *int, *string) (*model.MinionListenerConnection, error) {
	return &model.MinionListenerConnection{Edges: []*model.MinionListenerEdge{{Node: &model.MinionListener{TaskID: "t2", SessionNumber: 9,
		Bind: "0.0.0.0", Listen: 8443, Front: "forward", To: strPtr("10.0.0.5:443"), OpenedBy: "u1", Listening: true}}}, TotalCount: 1}, nil
}

func (tw *tunnelWorld) VPNTunnels(context.Context, *string, *string, *int, *string, *int, *string) (*model.VPNTunnelConnection, error) {
	return &model.VPNTunnelConnection{Edges: []*model.VPNTunnelEdge{{Node: &model.VPNTunnel{TaskID: "t3", SessionNumber: 12,
		Routes: []string{"10.0.0.0/24"}, Clients: 2, OpenedBy: "u1", Listening: true}}}, TotalCount: 1}, nil
}

func (tw *tunnelWorld) MinionTunnelStreams(context.Context, string, *int, *string, *string, *string) (*model.MinionTunnelStreamPage, error) {
	return &model.MinionTunnelStreamPage{Nodes: []*model.MinionTunnelStream{{Stream: 1, Client: "10.8.0.2:51000", Host: "10.0.0.5", Port: 445,
		State: "ENDED", Up: 120, Down: 4096, End: strPtr("closed")}}, PageInfo: &pagination.PageInfo{}}, nil
}

// Tunnel reads the tunnel's front and destination from the task's args, as
// the resolver does.
func (tw *tunnelWorld) Tunnel(_ context.Context, t *model.MinionTask) (*model.MinionTunnel, error) {
	args, _ := t.Args.(map[string]any)
	front, _ := args["front"].(string)
	if front == "" {
		front = "socks"
	}
	m := &model.MinionTunnel{Port: tw.port, Front: front}
	if host, _ := args["host"].(string); host != "" {
		to := fmt.Sprintf("%s:%v", host, args["to"])
		m.To = &to
	}
	return m, nil
}

func newTunnelWorld(t *testing.T, tunnels bool) (*Server, *tunnelWorld, *sessWorld, context.Context) {
	t.Helper()
	s, tw, sw, ctx, _ := newTaskWorld(t, models.OperationRoleOperator, func(a *gqlctx.AgentInfo) {
		a.AllowCommands, a.AllowTunnels = true, tunnels
	})
	front := func(values ...string) []*model.ModuleField {
		var opts []*model.ModuleEnumOption
		for _, v := range values {
			opts = append(opts, &model.ModuleEnumOption{Value: v})
		}
		return []*model.ModuleField{{Key: "front", Options: opts}}
	}
	tw.commands = append(tw.commands,
		&model.BuildCommand{ID: "desk", Action: strPtr("tunnel"), Params: front("rdp")},
		&model.BuildCommand{ID: "socks", Action: strPtr("tunnel"), Params: front("socks", "http", "forward")})
	w := &tunnelWorld{taskWorld: tw, port: 40123}
	s.deps.MinionTasks = w
	return s, w, sw, ctx
}

func TestFindTunnels(t *testing.T) {
	s, _, sw, ctx := newTunnelWorld(t, false)
	res, err := handleFindTunnels(ctx, s, findTunnelsArgs{OperationID: sw.opID})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	for _, want := range []string{`"kind":"port","taskId":"t1","session":"#12 s1","front":"socks","reach":"\u003ccore's host\u003e:40123"`,
		`"openedBy":"alice"`, `"reach":"the minion's host listens on 0.0.0.0:8443","to":"10.0.0.5:443"`,
		`"kind":"vpn"`, `"routes":["10.0.0.0/24"],"clients":2`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
}

func TestGetTunnelStreams(t *testing.T) {
	s, tw, _, ctx := newTunnelWorld(t, false)
	task := firstTask(tw.taskWorld)
	task.State = "RUNNING"
	res, err := handleGetTunnelStreams(ctx, s, getTunnelStreamsArgs{TaskID: task.ID})
	if err != nil || !strings.Contains(mustJSON(t, res.Payload), `"client":"10.8.0.2:51000","to":"10.0.0.5:445","state":"ENDED"`) {
		t.Fatalf("%v %v", err, res.Payload)
	}
	if _, err := handleGetTunnelStreams(ctx, s, getTunnelStreamsArgs{TaskID: task.ID, State: "closed"}); err == nil || !isRefusal(err) {
		t.Fatal("an unknown state")
	}
	task.State = "DONE"
	res, err = handleGetTunnelStreams(ctx, s, getTunnelStreamsArgs{TaskID: task.ID, State: "open"})
	if err != nil || !strings.Contains(mustJSON(t, res.Payload), "core keeps no streams of an ended tunnel") {
		t.Fatalf("an ended tunnel: %v", err)
	}
}

// A key that asks first opens no tunnel (its port opens as it is queued, so
// it cannot wait), nor does one whose session has no command for the front.
func TestOpenProxyRefusals(t *testing.T) {
	s, w, sw, ctx := newTunnelWorld(t, true)
	gqlctx.AuthFromContext(ctx).Agent.ApproveCommands = true
	if _, err := handleOpenProxy(ctx, s, openProxyArgs{SessionID: sw.session.ID}); err == nil || !strings.Contains(err.Error(), "asks before each command") {
		t.Fatalf("asks first: %v", err)
	}
	gqlctx.AuthFromContext(ctx).Agent.ApproveCommands = false
	if _, err := handleOpenProxy(ctx, s, openProxyArgs{SessionID: sw.session.ID, Command: "desk"}); err == nil || !isRefusal(err) {
		t.Fatalf("a command without the front: %v", err)
	}
	if len(w.queued) != 0 {
		t.Fatalf("queued %v", w.queued)
	}
}

// A proxy opens with the session's tunnel command that has its front, and
// says where to reach it; a key without tunnels opens none.
func TestOpenProxy(t *testing.T) {
	s, w, sw, ctx := newTunnelWorld(t, true)
	res, err := handleOpenProxy(ctx, s, openProxyArgs{SessionID: sw.session.ID})
	if err != nil {
		t.Fatal(err)
	}
	if last := w.queued[len(w.queued)-1]; last != "socks" || w.gotArgs.(map[string]any)["front"] != "socks" {
		t.Fatalf("%s %v", last, w.gotArgs)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"url":"socks5h://\u003ccore's host\u003e:40123"`) {
		t.Fatalf("%s", got)
	}
	res, err = handleOpenProxy(ctx, s, openProxyArgs{SessionID: sw.session.ID, Front: "forward", Host: "10.0.0.5", To: 3389})
	if err != nil || w.gotArgs.(map[string]any)["to"] != 3389 {
		t.Fatalf("a forward: %v %v", err, w.gotArgs)
	}
	// Where it goes is read from the task as queued, its args with it.
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"front":"forward"`) || !strings.Contains(got, `"to":"10.0.0.5:3389"`) {
		t.Fatalf("%s", got)
	}
	for _, bad := range []openProxyArgs{{SessionID: sw.session.ID, Front: "forward"}, {SessionID: sw.session.ID, Front: "rdp"}, {Front: "socks"}} {
		if _, err := handleOpenProxy(ctx, s, bad); err == nil || !isRefusal(err) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
	none, _, sw2, ctx2 := newTunnelWorld(t, false)
	if _, err := handleOpenProxy(ctx2, none, openProxyArgs{SessionID: sw2.session.ID}); err == nil || !strings.Contains(err.Error(), "may not open tunnels") {
		t.Fatalf("no tunnels: %v", err)
	}
	// The first tunnel command with the front that the key may give.
	w.commands = append(w.commands, &model.BuildCommand{ID: "socks2", Action: strPtr("tunnel"), Params: []*model.ModuleField{{Key: "front",
		Options: []*model.ModuleEnumOption{{Value: "socks"}}}}})
	gqlctx.AuthFromContext(ctx).Agent.Commands = []string{"socks2"}
	if _, err := handleOpenProxy(ctx, s, openProxyArgs{SessionID: sw.session.ID}); err != nil || w.queued[len(w.queued)-1] != "socks2" {
		t.Fatalf("an allowed command: %v %v", err, w.queued)
	}
	res, _ = handleListSessionCommands(ctx2, none, listSessionCommandsArgs{SessionID: sw2.session.ID})
	if !strings.Contains(mustJSON(t, res.Payload), `"id":"socks","params":[{"key":"front","type":"","options":["socks","http","forward"]}],"action":"tunnel","allowed":false`) {
		t.Fatalf("%s", mustJSON(t, res.Payload))
	}
}
