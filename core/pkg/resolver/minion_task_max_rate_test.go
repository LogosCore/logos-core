package resolver

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// A download_file or upload_file task keeps its max_rate as queued (docs:
// contracts/task-results-and-actions, Max speed): the operator's value, else
// the command's default; 0 for one given none, and for any other task. Core
// sizes its chunks and keeps the cap by what it kept.
func TestQueueKeepsMaxRate(t *testing.T) {
	g := newCompositeRig(t)
	download := protocol.BuildCommand{ID: "get", Op: 3, Result: protocol.ResultFileDownload, Action: protocol.ActionDownloadFile, Params: []protocol.FieldSpec{
		{Key: "path", Num: 1, Type: protocol.FieldString, Required: true},
		{Key: protocol.ParamMaxRate, Num: 2, Type: protocol.FieldBytes, Default: 1 << 16},
	}}
	queue := func(cmd protocol.BuildCommand, values map[string]any) *models.MinionTask {
		t.Helper()
		wire, problems := protocol.TaskArgs(cmd.Params, values)
		if problems != nil {
			t.Fatal(problems)
		}
		task, err := g.r.queue(context.Background(), g.session, cmd, values, wire, queueing{by: uuid.New(), files: g.r.taskFile})
		if err != nil {
			t.Fatal(err)
		}
		return task
	}
	for name, tc := range map[string]struct {
		values map[string]any
		want   int64
	}{
		"left out: the command's default": {map[string]any{"path": "/etc/hosts"}, 1 << 16},
		"given":                           {map[string]any{"path": "/etc/hosts", protocol.ParamMaxRate: int64(2048)}, 2048},
		"none, said":                      {map[string]any{"path": "/etc/hosts", protocol.ParamMaxRate: int64(0)}, 0},
	} {
		if got := queue(download, tc.values).MaxRate; got != tc.want {
			t.Errorf("%s: %d, want %d", name, got, tc.want)
		}
	}
	// A command that declares none.
	plain := protocol.BuildCommand{ID: "ls", Op: 4, Params: []protocol.FieldSpec{{Key: "path", Num: 1, Type: protocol.FieldString}}}
	if got := queue(plain, map[string]any{"path": "/"}).MaxRate; got != 0 {
		t.Errorf("a task without the param: %d", got)
	}
}
