package minionsync

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

type fakeHelloRPC struct {
	calls int
	fn    func(queue, opType string, req protocol.FactoryHelloRequest) (protocol.ReplyEnvelope, error)
}

func (f *fakeHelloRPC) Call(_ context.Context, queue, opType string, payload any, _ time.Duration) (protocol.ReplyEnvelope, error) {
	f.calls++
	req := payload.(protocol.FactoryHelloRequest)
	return f.fn(queue, opType, req)
}

type fakeHelloReg struct {
	active []models.Module
	latest *models.ModuleBuildSchema
}

func (f *fakeHelloReg) ListActive(_ context.Context) ([]models.Module, error) {
	return f.active, nil
}

func (f *fakeHelloReg) LatestBuildSchema(_ context.Context, _ string) (*models.ModuleBuildSchema, error) {
	if f.latest == nil {
		return nil, repository.ErrNotFound
	}
	return f.latest, nil
}

func helloHookSchema(targetID string, hook protocol.BuildHelloHook) *models.ModuleBuildSchema {
	return &models.ModuleBuildSchema{
		BuildSchema: protocol.BuildSchema{
			SchemaVersion: protocol.BuildSchemaV3,
			Version:       1,
			Channels: []protocol.BuildChannel{{
				ModuleName: "http",
				Num:        1,
				Versions:   []int{1},
				Kinds:      []protocol.BuildKind{{Kind: protocol.KindReverseCall}},
			}},
			HelloHook: &hook,
			Targets: []protocol.BuildTarget{
				{ID: targetID, Format: protocol.FormatEXE, Platforms: []string{"linux/amd64", "windows/amd64"}},
			},
		},
	}
}

func stageForTest(t *testing.T, r *rig) (uuid.UUID, protocol.AES256CBCHMACSHA256Material) {
	t.Helper()
	reply, err := r.send(t, protocol.NewMessageID(), r.stage(t))
	if err != nil {
		t.Fatalf("stage failed: %v", err)
	}
	var sr protocol.StageResponseItem
	if err := protocol.UnmarshalCBOR(r.open(t, reply).Items[0], &sr); err != nil {
		t.Fatal(err)
	}
	tid, _ := uuid.FromBytes(sr.TID)
	rawKeys, err := protocol.DecryptStageKeys(r.priv, sr.Keys)
	if err != nil {
		t.Fatal(err)
	}
	var stagedKeys protocol.AES256CBCHMACSHA256Material
	if err := protocol.UnmarshalCBOR(rawKeys, &stagedKeys); err != nil {
		t.Fatal(err)
	}
	return tid, stagedKeys
}

func TestHelloHookOpenReplayAndRehello(t *testing.T) {
	r := newRig(t)
	r.build.CreatedBy = models.ModuleActor{Type: "user", ID: uuid.New().String(), Name: "alice"}

	sc := helloHookSchema(r.build.Target, protocol.BuildHelloHook{Rehello: true, Timeout: "5s"})
	reg := &fakeHelloReg{
		active: []models.Module{{
			Type:     "factory",
			Name:     r.build.ModuleName,
			Instance: "factory-1",
			RPCQueue: "logos.factory.rpc.factory-1",
			Build:    sc,
		}},
		latest: sc,
	}
	var gotEvents []string
	rpc := &fakeHelloRPC{fn: func(queue, opType string, req protocol.FactoryHelloRequest) (protocol.ReplyEnvelope, error) {
		if opType != protocol.TypeFactoryHello || queue != "logos.factory.rpc.factory-1" {
			t.Fatalf("unexpected RPC %s to %s", opType, queue)
		}
		gotEvents = append(gotEvents, req.Event)
		raw, _ := json.Marshal(protocol.FactoryHelloReply{Data: []byte("boot:" + req.Event)})
		return protocol.ReplyEnvelope{Status: protocol.StatusOK, Payload: raw}, nil
	}}
	r.svc.WithHelloHook(rpc, reg, nil)

	tid, keys := stageForTest(t, r)
	h := hello("hook-host")
	reply, err := r.sendUnder(t, tid, keys, protocol.NewMessageID(), h)
	if err != nil {
		t.Fatalf("staged hello failed: %v", err)
	}
	msg := r.openUnder(t, tid, keys, reply)
	var hr protocol.HelloResponseItem
	if len(msg.Items) != 1 || protocol.ItemType(msg.Items[0]) != protocol.ItemHelloResponse ||
		protocol.UnmarshalCBOR(msg.Items[0], &hr) != nil {
		t.Fatalf("unexpected hello reply: %+v", msg)
	}
	if !bytes.Equal(hr.Data, []byte("boot:open")) {
		t.Fatalf("hello_response.data = %q, want %q", hr.Data, "boot:open")
	}
	if rpc.calls != 1 {
		t.Fatalf("rpc calls = %d, want 1", rpc.calls)
	}

	// Duplicate hello under same tid (lost reply) replays cached data without calling factory.hello again.
	reply2, err := r.sendUnder(t, tid, keys, protocol.NewMessageID(), h)
	if err != nil {
		t.Fatalf("duplicate staged hello failed: %v", err)
	}
	var hr2 protocol.HelloResponseItem
	if err := protocol.UnmarshalCBOR(r.openUnder(t, tid, keys, reply2).Items[0], &hr2); err != nil {
		t.Fatalf("unmarshal replay: %v", err)
	}
	if !bytes.Equal(hr2.SID, hr.SID) || !bytes.Equal(hr2.Data, []byte("boot:open")) {
		t.Fatalf("replayed hello_response mismatch: sid=%x data=%q", hr2.SID, hr2.Data)
	}
	if rpc.calls != 1 {
		t.Fatalf("duplicate tid hello should not call factory again: calls = %d", rpc.calls)
	}

	// Rehello under session id runs factory.hello because rehello: true.
	sid, _ := uuid.FromBytes(hr.SID)
	rehelloReply, err := r.sendUnder(t, sid, keys, protocol.NewMessageID(), h)
	if err != nil {
		t.Fatalf("rehello failed: %v", err)
	}
	var hr3 protocol.HelloResponseItem
	if err := protocol.UnmarshalCBOR(r.openUnder(t, sid, keys, rehelloReply).Items[0], &hr3); err != nil {
		t.Fatalf("unmarshal rehello reply: %v", err)
	}
	if !bytes.Equal(hr3.Data, []byte("boot:rehello")) {
		t.Fatalf("rehello data = %q, want %q", hr3.Data, "boot:rehello")
	}
	if len(r.sessions.rows) != 1 || len(gotEvents) != 2 || gotEvents[0] != "open" || gotEvents[1] != "rehello" {
		t.Fatalf("events=%v sessions=%d", gotEvents, len(r.sessions.rows))
	}
}

func TestHelloHookFailOpenAndFailClosed(t *testing.T) {
	// 1. Fail-open (required: false) when factory errors -> session opens, plain hello_response, warning feedback.
	r := newRig(t)
	fb := &fakeFeedback{}
	r.svc.WithFeedback(fb)

	scOpen := helloHookSchema(r.build.Target, protocol.BuildHelloHook{Required: false})
	regOpen := &fakeHelloReg{
		active: []models.Module{{
			Type: "factory", Name: r.build.ModuleName,
			Instance: "factory-1", RPCQueue: "logos.factory.rpc.factory-1", Build: scOpen,
		}},
		latest: scOpen,
	}
	rpcErr := &fakeHelloRPC{fn: func(string, string, protocol.FactoryHelloRequest) (protocol.ReplyEnvelope, error) {
		return protocol.ReplyEnvelope{}, errors.New("boom")
	}}
	r.svc.WithHelloHook(rpcErr, regOpen, nil)

	tid, keys := stageForTest(t, r)
	reply, err := r.sendUnder(t, tid, keys, protocol.NewMessageID(), hello("fail-open"))
	if err != nil {
		t.Fatalf("fail-open hello failed: %v", err)
	}
	var hr protocol.HelloResponseItem
	if err := protocol.UnmarshalCBOR(r.openUnder(t, tid, keys, reply).Items[0], &hr); err != nil {
		t.Fatalf("unmarshal fail-open reply: %v", err)
	}
	if len(hr.Data) != 0 {
		t.Fatalf("expected empty data on fail-open, got %q", hr.Data)
	}
	if len(r.sessions.rows) != 1 {
		t.Fatalf("expected session to open on fail-open, got %d", len(r.sessions.rows))
	}
	foundWarn := false
	for _, entry := range fb.rows {
		if entry.Code == models.FeedbackCodeHelloHookFailed && entry.Level == models.FeedbackWarning {
			foundWarn = true
		}
	}
	if !foundWarn {
		t.Fatalf("expected %s warning feedback, got %+v", models.FeedbackCodeHelloHookFailed, fb.rows)
	}

	// 2. Fail-closed (required: true) when factory is offline -> hello fails, no session, tid freed for retry.
	r2 := newRig(t)
	scReq := helloHookSchema(r2.build.Target, protocol.BuildHelloHook{Required: true})
	regReq := &fakeHelloReg{active: nil, latest: scReq}
	rpcOK := &fakeHelloRPC{fn: func(string, string, protocol.FactoryHelloRequest) (protocol.ReplyEnvelope, error) {
		raw, _ := json.Marshal(protocol.FactoryHelloReply{Data: []byte("ready")})
		return protocol.ReplyEnvelope{Status: protocol.StatusOK, Payload: raw}, nil
	}}
	r2.svc.WithHelloHook(rpcOK, regReq, nil)

	tid2, keys2 := stageForTest(t, r2)
	if _, err := r2.sendUnder(t, tid2, keys2, protocol.NewMessageID(), hello("fail-closed")); err == nil {
		t.Fatal("expected fail-closed error when required hello_hook factory is offline")
	}
	if len(r2.sessions.rows) != 0 {
		t.Fatalf("expected 0 sessions on fail-closed, got %d", len(r2.sessions.rows))
	}

	// Factory comes online -> retry under same tid succeeds!
	regReq.active = []models.Module{{
		Type: "factory", Name: r2.build.ModuleName,
		Instance: "factory-1", RPCQueue: "logos.factory.rpc.factory-1", Build: scReq,
	}}
	replyOK, err := r2.sendUnder(t, tid2, keys2, protocol.NewMessageID(), hello("fail-closed"))
	if err != nil {
		t.Fatalf("retry after factory online failed: %v", err)
	}
	var hrOK protocol.HelloResponseItem
	if err := protocol.UnmarshalCBOR(r2.openUnder(t, tid2, keys2, replyOK).Items[0], &hrOK); err != nil {
		t.Fatalf("unmarshal retry reply: %v", err)
	}
	if !bytes.Equal(hrOK.Data, []byte("ready")) {
		t.Fatalf("retry data = %q, want %q", hrOK.Data, "ready")
	}
}

func TestClaimReservedPreservesReservationOnFailure(t *testing.T) {
	// 1. Fail-closed hello_hook fails during first claim of a reserved session ->
	// reservation must be restored so the minion's retry still claims the reserved UUID.
	r := newRig(t)
	rid := uuid.New()
	r.build.PersistedSessionID = &rid
	r.reserved.rows[rid] = models.MinionSessionReservation{
		SessionID: rid, OperationID: r.build.OperationID, BuildID: r.build.BuildID,
	}
	scReq := helloHookSchema(r.build.Target, protocol.BuildHelloHook{Required: true})
	reg := &fakeHelloReg{active: nil, latest: scReq}
	rpcOK := &fakeHelloRPC{fn: func(string, string, protocol.FactoryHelloRequest) (protocol.ReplyEnvelope, error) {
		raw, _ := json.Marshal(protocol.FactoryHelloReply{Data: []byte("hashmap")})
		return protocol.ReplyEnvelope{Status: protocol.StatusOK, Payload: raw}, nil
	}}
	r.svc.WithHelloHook(rpcOK, reg, nil)

	tid, keys := stageForTest(t, r)
	h := hello("reserved-host")
	h.SID = rid[:]
	if _, err := r.sendUnder(t, tid, keys, protocol.NewMessageID(), h); err == nil {
		t.Fatal("expected fail-closed error when required hello_hook factory is offline")
	}
	if len(r.sessions.rows) != 0 {
		t.Fatalf("expected 0 sessions on failed reserved claim, got %d", len(r.sessions.rows))
	}
	if _, ok := r.reserved.rows[rid]; !ok {
		t.Fatal("reservation was lost after failed hello_hook")
	}

	// Factory comes online -> retry claims the reserved session id!
	reg.active = []models.Module{{
		Type: "factory", Name: r.build.ModuleName,
		Instance: "factory-1", RPCQueue: "logos.factory.rpc.factory-1", Build: scReq,
	}}
	reply, err := r.sendUnder(t, tid, keys, protocol.NewMessageID(), h)
	if err != nil {
		t.Fatalf("retry of reserved claim failed: %v", err)
	}
	var hr protocol.HelloResponseItem
	if err := protocol.UnmarshalCBOR(r.openUnder(t, tid, keys, reply).Items[0], &hr); err != nil {
		t.Fatalf("unmarshal retry reply: %v", err)
	}
	if !bytes.Equal(hr.SID, rid[:]) || !bytes.Equal(hr.Data, []byte("hashmap")) {
		t.Fatalf("retry reply sid=%x data=%q, want sid=%x data=hashmap", hr.SID, hr.Data, rid[:])
	}
	if len(r.sessions.rows) != 1 || r.sessions.rows[0].SessionID != rid || !r.sessions.rows[0].Persisted {
		t.Fatalf("expected persisted session %s, got %+v", rid, r.sessions.rows)
	}
	if len(r.reserved.rows) != 0 {
		t.Fatalf("expected reservation consumed after successful open, got %d", len(r.reserved.rows))
	}

	// 2. AllowNewSessions turned off -> reserved claim refused without burning the reservation.
	r2 := newRig(t)
	rid2 := uuid.New()
	r2.build.PersistedSessionID = &rid2
	r2.build.NewSessionsDisabled = true
	r2.reserved.rows[rid2] = models.MinionSessionReservation{
		SessionID: rid2, OperationID: r2.build.OperationID, BuildID: r2.build.BuildID,
	}
	h2 := hello("disabled-host")
	h2.SID = rid2[:]
	if _, err := r2.sendUnder(t, r2.build.BuildID, r2.keys, protocol.NewMessageID(), h2); !errors.Is(err, ErrUnopened) {
		t.Fatalf("expected ErrUnopened when new sessions disabled, got %v", err)
	}
	if _, ok := r2.reserved.rows[rid2]; !ok {
		t.Fatal("reservation was lost when AllowNewSessions was disabled")
	}
}
