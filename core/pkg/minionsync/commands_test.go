package minionsync

import (
	"bytes"
	"crypto/sha256"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

func TestHelloOpsAndCommandUpdate(t *testing.T) {
	r := newRig(t)
	sc := &models.ModuleBuildSchema{
		BuildSchema: protocol.BuildSchema{
			SchemaVersion:   protocol.BuildSchemaV3,
			Version:         1,
			DynamicCommands: &protocol.BuildDynamicCommands{Add: true, Remove: true},
			Targets:         []protocol.BuildTarget{{ID: r.build.Target, Platforms: []string{"linux/amd64"}}},
			Commands: []protocol.BuildCommand{
				{ID: "sleep", Op: 1, Required: true},
				{ID: "ls", Op: 4},
				{ID: "shell", Op: 11},
			},
		},
	}
	r.build.Commands = []string{"sleep", "ls"}
	r.build.CommandLoader = true
	r.svc.delegateSchemas = fakeDelegateSchemas{r.build.ModuleName: sc}

	// Hello reporting explicit ops [1] (ls unloaded before hello).
	h := hello("dyn01")
	ops := []uint64{1}
	h.Ops = &ops
	reply, err := r.send(t, protocol.NewMessageID(), h)
	if err != nil {
		t.Fatal(err)
	}
	sid := sessionID(t, r.open(t, reply))
	s := r.sessionRow(t, sid)
	if !slices.Equal(s.MinionOps, []int{1}) || !slices.Equal(s.MinionCommands, []string{"sleep"}) || s.CommandsAt == nil {
		t.Fatalf("after hello with ops=[1]: ops=%v cmds=%v at=%v", s.MinionOps, s.MinionCommands, s.CommandsAt)
	}
	if eff := s.EffectiveCommands(r.build); !slices.Equal(eff, []string{"sleep"}) {
		t.Fatalf("effective commands = %v, want [sleep]", eff)
	}

	// Rehello without Ops preserves the minion's reported command set.
	re := hello("dyn01")
	if _, err := r.sendUnder(t, sid, r.keys, protocol.NewMessageID(), re); err != nil {
		t.Fatal(err)
	}
	s = r.sessionRow(t, sid)
	if !slices.Equal(s.MinionCommands, []string{"sleep"}) {
		t.Fatalf("after rehello without ops: cmds=%v, want [sleep]", s.MinionCommands)
	}

	// command_update (item 33) replaces the session's active commands with [sleep, shell].
	if _, err := r.sendUnder(t, sid, r.keys, protocol.NewMessageID(), protocol.CommandUpdateItem{
		T:   protocol.ItemCommandUpdate,
		Ops: []uint64{1, 11},
	}); err != nil {
		t.Fatal(err)
	}
	s = r.sessionRow(t, sid)
	if !slices.Equal(s.MinionOps, []int{1, 11}) || !slices.Equal(s.MinionCommands, []string{"sleep", "shell"}) {
		t.Fatalf("after command_update [1, 11]: ops=%v cmds=%v", s.MinionOps, s.MinionCommands)
	}

	// Empty command_update (ops=[]) is distinct from nil (0 active commands, not build fallback).
	if _, err := r.sendUnder(t, sid, r.keys, protocol.NewMessageID(), protocol.CommandUpdateItem{
		T:   protocol.ItemCommandUpdate,
		Ops: []uint64{},
	}); err != nil {
		t.Fatal(err)
	}
	s = r.sessionRow(t, sid)
	if s.MinionCommands == nil || len(s.MinionCommands) != 0 || len(s.EffectiveCommands(r.build)) != 0 {
		t.Fatalf("after empty command_update: cmds=%v effective=%v", s.MinionCommands, s.EffectiveCommands(r.build))
	}
}

func TestCommandCtlDeliveryWithoutGetTasksAndChunkTransfer(t *testing.T) {
	r := newRig(t)
	sid, tasks := openSession(t, r)
	files := &fakeFiles{bodies: map[uuid.UUID][]byte{}}
	r.svc.WithFiles(files)

	send := func(items ...any) protocol.CoreMessage {
		t.Helper()
		reply, err := r.sendUnder(t, sid, r.keys, protocol.NewMessageID(), items...)
		if err != nil {
			t.Fatal(err)
		}
		if reply == nil {
			return protocol.CoreMessage{}
		}
		return r.openUnder(t, sid, r.keys, reply)
	}

	// 1. Inline command_ctl delivered even on an empty check-in (no get_tasks).
	inlineID := uuid.New()
	inlinePayload := []byte("inline-module-bytes")
	tasks.rows = append(tasks.rows, models.MinionTask{
		TaskID:      inlineID,
		SessionID:   sid,
		OperationID: r.build.OperationID,
		Command:     protocol.CommandLoad,
		State:       models.MinionTaskQueued,
		CommandCtl: &models.MinionCommandCtl{
			Action:   protocol.CommandActionAdd,
			Commands: []string{"shell"},
			Ops:      []int{11},
			Payload:  inlinePayload,
		},
	})

	msg := send()
	ctls := itemsOf(msg, protocol.ItemCommandCtl)
	if len(ctls) != 1 {
		t.Fatalf("expected 1 command_ctl item without get_tasks, got %d", len(ctls))
	}
	var ctl protocol.CommandCtlItem
	if err := protocol.UnmarshalCBOR(ctls[0], &ctl); err != nil {
		t.Fatal(err)
	}
	if gotID, _ := uuid.FromBytes(ctl.Task); gotID != inlineID || ctl.Action != protocol.CommandActionAdd ||
		!slices.Equal(ctl.Ops, []uint64{11}) || !bytes.Equal(ctl.Payload, inlinePayload) || ctl.File != nil {
		t.Fatalf("unexpected inline command_ctl: %+v", ctl)
	}
	if tasks.find(inlineID).State != models.MinionTaskSent {
		t.Fatalf("command_ctl task state = %s, want SENT", tasks.find(inlineID).State)
	}

	// Minion acks, emits command_update, and finishes with result.
	ok := true
	msg = send(
		protocol.AckItem{T: protocol.ItemAck, Tasks: [][]byte{inlineID[:]}},
		protocol.CommandUpdateItem{T: protocol.ItemCommandUpdate, Ops: []uint64{1, 11}},
		protocol.ResultItem{T: protocol.ItemResult, Task: inlineID[:], Seq: 0, Done: true, OK: &ok},
	)
	if len(itemsOf(msg, protocol.ItemCommandCtl)) != 0 || tasks.find(inlineID).State != models.MinionTaskDone {
		t.Fatalf("after ack + result: state=%s items=%d", tasks.find(inlineID).State, len(msg.Items))
	}

	// 2. Large command_ctl with FileOffer pulls chunks over the existing ack { xfer, next } -> chunk flow.
	offerID, fileID := uuid.New(), uuid.New()
	xfer := bytes.Repeat([]byte{0x99}, 16)
	large := bytes.Repeat([]byte{0x5a}, 4096)
	sum := sha256.Sum256(large)
	files.bodies[fileID] = large

	tasks.rows = append(tasks.rows, models.MinionTask{
		TaskID:      offerID,
		SessionID:   sid,
		OperationID: r.build.OperationID,
		Command:     protocol.CommandLoad,
		State:       models.MinionTaskQueued,
		Upload: &models.MinionTaskUpload{
			FileID: fileID,
			Name:   "command-payload.bin",
			Size:   int64(len(large)),
			SHA256: sum[:],
			Xfer:   xfer,
		},
		CommandCtl: &models.MinionCommandCtl{
			Action:   protocol.CommandActionAdd,
			Commands: []string{"upload_file"},
			Ops:      []int{12},
		},
	})

	msg = send()
	ctls = itemsOf(msg, protocol.ItemCommandCtl)
	if len(ctls) != 1 || protocol.UnmarshalCBOR(ctls[0], &ctl) != nil || ctl.File == nil ||
		!bytes.Equal(ctl.File.Xfer, xfer) || ctl.File.Size != uint64(len(large)) {
		t.Fatalf("expected file-offer command_ctl, got %+v", ctl)
	}

	zero := uint64(0)
	msg = send(
		protocol.AckItem{T: protocol.ItemAck, Tasks: [][]byte{offerID[:]}},
		protocol.AckItem{T: protocol.ItemAck, Xfer: xfer, Next: &zero},
	)
	chunks := itemsOf(msg, protocol.ItemChunk)
	var chunk protocol.ChunkItem
	if len(chunks) != 1 || protocol.UnmarshalCBOR(chunks[0], &chunk) != nil || !bytes.Equal(chunk.Data, large) || !bytes.Equal(chunk.SHA256, sum[:]) {
		t.Fatalf("expected full chunk for command_ctl offer, got %d chunks", len(chunks))
	}
	_ = repository.MinionTaskResult{}
}
