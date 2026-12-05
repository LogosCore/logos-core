package taskevents

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/taskdata"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// eventsDB is a scratch database for one test, dropped after it; the test
// is skipped without INTEGRATION_MONGO_URI (make test-integration).
func eventsDB(t *testing.T) database.Database {
	t.Helper()
	uri := os.Getenv("INTEGRATION_MONGO_URI")
	if uri == "" {
		t.Skip("INTEGRATION_MONGO_URI not set; skipping the events' integration test")
	}
	name := fmt.Sprintf("itest_ev_%d", time.Now().UnixNano())
	db, err := database.Connect(context.Background(), uri, name)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri)); err == nil {
			_ = client.Database(name).Drop(ctx)
			_ = client.Disconnect(ctx)
		}
		_ = db.Close(ctx)
	})
	return db
}

// seqFixture is a task's repositories and the minion's parts, as minionsync
// takes them: the part keeps its data without the events, which the
// service takes.
type seqFixture struct {
	t       *testing.T
	ctx     context.Context
	tasks   repository.IMinionTaskRepository
	events  repository.IMinionTaskEventRepository
	svc     *Service
	session uuid.UUID
	op      uuid.UUID
	at      time.Time
}

func newSeqFixture(t *testing.T, max int64) *seqFixture {
	db := eventsDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	events := repository.NewMinionTaskEventRepository(db)
	return &seqFixture{t: t, ctx: ctx, tasks: repository.NewMinionTaskRepository(db), events: events, svc: New(events, max),
		session: uuid.New(), op: uuid.New(), at: time.Now().UTC().Truncate(time.Millisecond)}
}

func (f *seqFixture) task() uuid.UUID {
	id := uuid.New()
	if err := f.tasks.Insert(f.ctx, &models.MinionTask{TaskID: id, OperationID: f.op, SessionID: f.session, Command: "battery",
		Result: protocol.ResultEventSequence, State: models.MinionTaskSent, QueuedAt: f.at}); err != nil {
		f.t.Fatal(err)
	}
	return id
}

// add takes a part as a minion sends it: numbered.
func (f *seqFixture) add(id uuid.UUID, seq uint64, s protocol.EventSequence, done bool) (*models.MinionTask, bool) {
	f.t.Helper()
	wire, err := protocol.WireResultData(s)
	if err != nil {
		f.t.Fatal(err)
	}
	ok := true
	after, fresh, err := f.tasks.AddResult(f.ctx, f.session, id, repository.MinionTaskResult{Seq: seq, Done: done, OK: &ok, At: f.at,
		Data: wire, Check: taskdata.Check,
		Named: func(result string, data []byte) ([]byte, error) { return protocol.NamedResultData(result, data) },
		Keep:  func(result string, data []byte) []byte { return Split(seq, data) },
		Taken: func(t *models.MinionTask, data []byte) error {
			return f.svc.Take(f.ctx, t, seq, data, f.at)
		}})
	if err != nil {
		f.t.Fatal(err)
	}
	return after, fresh
}

func (f *seqFixture) list(id uuid.UUID, filter repository.MinionTaskEventFilter, oldestFirst bool,
	after *repository.MinionTaskEventCursor, limit int) []string {
	f.t.Helper()
	evs, err := f.events.List(f.ctx, id, filter, oldestFirst, after, limit)
	if err != nil {
		f.t.Fatal(err)
	}
	out := make([]string, len(evs))
	for i, e := range evs {
		out[i] = fmt.Sprintf("%d.%d %s", e.Seq, e.N, e.Type)
	}
	return out
}

var (
	levelType = protocol.EventType{Key: "battery_level", Label: "Battery level", Fields: []protocol.TableColumn{
		{Key: "level", Type: protocol.FieldInt, Unit: "%"}, {Key: "charging", Type: protocol.FieldBool}}}
	powerType = protocol.EventType{Key: "power", Label: "Power source", Fields: []protocol.TableColumn{
		{Key: "source", Type: protocol.FieldString}}}
)

// A battery monitor's parts: its events kept apart from the parts' data,
// checked against their types (one that does not fit kept and marked, the
// task's problem; one whose type comes later held, then checked), read a
// page at a time, filtered and counted.
func TestIntegrationEventSequence(t *testing.T) {
	f := newSeqFixture(t, 0)
	id := f.task()

	after, _ := f.add(id, 0, protocol.EventSequence{Title: "Battery", Types: []protocol.EventType{levelType}, Events: [][]any{
		{uint64(1000), "battery_level", uint64(80), false},
		{uint64(2000), "battery_level", uint64(70), false},
		{uint64(2500), "power", "battery"},
		{uint64(3000), "battery_level", "sixty", false},
	}}, false)
	if after.DataProblem != "" {
		t.Fatalf("a part that fits: %q", after.DataProblem)
	}
	ev := after.Events
	if ev == nil || ev.Title != "Battery" || len(ev.Types) != 1 || ev.Kept != 4 ||
		!strings.Contains(ev.Problem, "part 0, event 3") || !strings.Contains(ev.Problem, `field "level": not an integer`) {
		t.Fatalf("events after part 0: %+v", ev)
	}
	// The part keeps its title and types, not its events: they are not in
	// the task's 4 MiB.
	parts, err := f.tasks.Parts(f.ctx, id)
	if err != nil || len(parts) != 1 {
		t.Fatalf("parts %v %v", parts, err)
	}
	if s, err := protocol.ReadEventSequence(0, parts[0].DataCBOR); err != nil || len(s.Events) != 0 || s.Title != "Battery" {
		t.Fatalf("the part's data: %+v %v", s, err)
	}
	if after.DataSize != int64(len(parts[0].DataCBOR)) {
		t.Fatalf("data size %d, the part's %d", after.DataSize, len(parts[0].DataCBOR))
	}
	pending, err := f.events.Pending(f.ctx, id, []string{"power"})
	if err != nil || len(pending) != 1 {
		t.Fatalf("a power event before its type: %v %v", pending, err)
	}

	// The power type comes, with an event and the minion's drops: the one
	// that waited is checked now.
	after, _ = f.add(id, 1, protocol.EventSequence{Types: []protocol.EventType{powerType}, Dropped: 5, Events: [][]any{
		{uint64(4000), "power", "ac"},
		{uint64(5000), "battery_level", uint64(75), true},
	}}, false)
	if ev := after.Events; ev.Kept != 6 || ev.DroppedByMinion != 5 || len(ev.Types) != 2 || !strings.Contains(ev.Problem, "part 0, event 3") {
		t.Fatalf("events after part 1: %+v", ev)
	}
	if pending, _ := f.events.Pending(f.ctx, id, []string{"power"}); len(pending) != 0 {
		t.Fatalf("still pending: %v", pending)
	}
	// The same part again (its ack lost): nothing new.
	if again, fresh := f.add(id, 1, protocol.EventSequence{Types: []protocol.EventType{powerType}, Events: [][]any{
		{uint64(4000), "power", "ac"}}}, false); fresh || again.Events.Kept != 6 {
		t.Fatalf("a part sent again: fresh %v, %+v", fresh, again.Events)
	}

	// The latest first; a page at a time.
	if got := f.list(id, repository.MinionTaskEventFilter{}, false, nil, 3); strings.Join(got, ",") != "1.1 battery_level,1.0 power,0.3 battery_level" {
		t.Fatalf("latest first: %v", got)
	}
	if got := f.list(id, repository.MinionTaskEventFilter{}, false, &repository.MinionTaskEventCursor{Seq: 0, N: 3}, 10); strings.Join(got, ",") !=
		"0.2 power,0.1 battery_level,0.0 battery_level" {
		t.Fatalf("the next page: %v", got)
	}
	if got := f.list(id, repository.MinionTaskEventFilter{}, true, &repository.MinionTaskEventCursor{Seq: 0, N: 3}, 10); strings.Join(got, ",") !=
		"1.0 power,1.1 battery_level" {
		t.Fatalf("oldest first, past a cursor: %v", got)
	}
	// By time, by a search of the cells and the type's label.
	from, to := int64(2000), int64(4000)
	if got := f.list(id, repository.MinionTaskEventFilter{From: &from, To: &to}, true, nil, 10); len(got) != 4 {
		t.Fatalf("2000 to 4000, both in: %v", got)
	}
	if got := f.list(id, repository.MinionTaskEventFilter{Search: "AC"}, true, nil, 10); strings.Join(got, ",") != "1.0 power" {
		t.Fatalf("a search for ac: %v", got)
	}
	if got := f.list(id, repository.MinionTaskEventFilter{Search: "power source"}, true, nil, 10); len(got) != 2 {
		t.Fatalf("a search for the label: %v", got)
	}
	if n, err := f.events.Count(f.ctx, id, repository.MinionTaskEventFilter{From: &from, To: &to}); err != nil || n != 4 {
		t.Fatalf("count %d %v", n, err)
	}

	// Gone with their operation.
	if err := f.events.DeleteByOperationID(f.ctx, f.op); err != nil {
		t.Fatal(err)
	}
	if n, _ := f.events.Count(f.ctx, id, repository.MinionTaskEventFilter{}); n != 0 {
		t.Fatalf("%d events left", n)
	}
}

// A type that comes again is the task's problem, the first standing; past
// the cap, the oldest go and are counted.
func TestIntegrationEventSequenceAgainAndCap(t *testing.T) {
	f := newSeqFixture(t, 3)
	id := f.task()
	f.add(id, 0, protocol.EventSequence{Types: []protocol.EventType{powerType}, Events: [][]any{
		{uint64(1), "power", "a"}, {uint64(2), "power", "b"},
	}}, false)
	other := protocol.EventType{Key: "power", Fields: []protocol.TableColumn{{Key: "on", Type: protocol.FieldBool}}}
	after, _ := f.add(id, 1, protocol.EventSequence{Types: []protocol.EventType{other}, Events: [][]any{
		{uint64(3), "power", "c"}, {uint64(4), "power", "d"},
	}}, true)
	ev := after.Events
	if len(ev.Types) != 1 || ev.Types[0].Fields[0].Key != "source" || !strings.Contains(ev.Problem, `part 1: type "power" came again`) {
		t.Fatalf("a type again: %+v", ev)
	}
	if ev.Kept != 3 || ev.DroppedByCore != 1 {
		t.Fatalf("past the cap: %+v", ev)
	}
	if got := f.list(id, repository.MinionTaskEventFilter{}, true, nil, 10); strings.Join(got, ",") != "0.1 power,1.0 power,1.1 power" {
		t.Fatalf("the oldest dropped: %v", got)
	}
	if after.State != models.MinionTaskDone {
		t.Fatalf("state %s", after.State)
	}
}
