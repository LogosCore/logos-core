package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/qiniu/qmgo"
	"go.mongodb.org/mongo-driver/bson"
)

// Delegate tasks (docs: contracts/minion-messages/delegation/): core numbers
// the calls and opens of a delegate task, and never reuses a number within
// the task. What core holds of a running task is in memory, so a core that
// starts again loads the task anew: each load takes the task's next epoch,
// kept on its document, and numbers its steps from there. Core also loads
// the delegate tasks that run and carry nothing yet, so that their stop_idle
// stops them (RunningDelegateTasks).

// NextDelegateEpoch counts one more load of the delegate task taskID and
// returns the count, from 1. IsNotFound for no such task.
func (r *minionTaskRepository) NextDelegateEpoch(ctx context.Context, taskID uuid.UUID) (uint64, error) {
	var after struct {
		Epoch int64 `bson:"delegate_epoch"`
	}
	err := r.tasks.Find(ctx, bson.M{"task_id": taskID}).Select(bson.M{"delegate_epoch": 1}).
		Apply(qmgo.Change{Update: bson.M{"$inc": bson.M{"delegate_epoch": int64(1)}}, ReturnNew: true}, &after)
	if err != nil {
		return 0, err
	}
	return uint64(max(after.Epoch, 0)), nil
}

// RunningDelegateTasks are the delegate tasks their minions have and that
// have not ended nor been asked to stop, of every session, at most limit.
func (r *minionTaskRepository) RunningDelegateTasks(ctx context.Context, limit int) ([]models.MinionTask, error) {
	actions := bson.A{}
	for _, a := range protocol.DelegateActions() {
		actions = append(actions, a)
	}
	var out []models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"action": bson.M{"$in": actions}, "state": bson.M{"$in": openStatesA()},
		"acked_at": bson.M{"$exists": true}, "cancel_requested_at": bson.M{"$exists": false}}).Limit(int64(limit)).All(&out)
	return out, err
}
