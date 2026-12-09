package events

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"go.uber.org/zap"
)

// slowEvents is an event store as slow as Mongo (2 ms a write), that
// refuses whole batches when failBatches is set (each row then alone).
type slowEvents struct {
	repository.IOperationEventRepository
	mu          sync.Mutex
	rows        map[uuid.UUID]bool
	batches     int
	failBatches bool
}

func (s *slowEvents) InsertMany(_ context.Context, rows []*models.OperationEvent) error {
	time.Sleep(2 * time.Millisecond)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failBatches {
		return errors.New("duplicate key")
	}
	s.batches++
	for _, r := range rows {
		s.rows[r.EventID] = true
	}
	return nil
}

func (s *slowEvents) Insert(_ context.Context, r *models.OperationEvent) error {
	time.Sleep(2 * time.Millisecond)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rows[r.EventID] = true
	return nil
}

func doneEvent() eventbus.Event {
	return taskEvent(eventbus.TopicTaskStageChanged, eventbus.TaskEventPayload{
		TaskID: uuid.NewString(), OperationID: uuid.NewString(), Name: "t",
		Stage: string(models.TaskStageDone), Status: "SUCCESS", OldStage: "IN_PROCESS",
	})
}

// A burst of 300 events through the real bus all land on the timeline, in
// batches, however slow the store: the bus used to drop what its 64-event
// buffer could not hold (65 of 300 written). Stop drains the queue.
func TestLoggerLosesNothingInABurst(t *testing.T) {
	for _, failBatches := range []bool{false, true} {
		store := &slowEvents{rows: map[uuid.UUID]bool{}, failBatches: failBatches}
		bus := eventbus.NewEventBus(zap.NewNop())
		bus.Start()
		l := NewLogger(store, nil, nil, nil, bus, zap.NewNop())
		bus.Subscribe(append(l.Topics(), eventbus.TopicMissed), l.Handle)
		l.Start()
		for range 300 {
			bus.Publish(doneEvent())
			time.Sleep(20 * time.Microsecond) // the dispatcher's pace, not the store's
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		bus.Stop(ctx)
		l.Stop(ctx)
		cancel()
		if len(store.rows) != 300 {
			t.Fatalf("failBatches %v: %d of 300 rows", failBatches, len(store.rows))
		}
		if !failBatches && store.batches >= 300 {
			t.Errorf("%d writes for 300 rows: not batched", store.batches)
		}
	}
}
