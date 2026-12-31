package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	opts "github.com/qiniu/qmgo/options"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	machineCollection    = "machines"
	legacyHostCollection = "hosts"
)

// MachineFilter bundles optional list filters for machines: a single free-text
// Search matched case-insensitively against hostname, OS, description, and any
// interface address.
type MachineFilter struct {
	Search string
	// UpdatedSince keeps the rows made or changed at or after it (nil: all).
	UpdatedSince *time.Time
}

// MachineSortField identifies a Mongo column the machines list can be ordered by.
type MachineSortField string

const (
	MachineSortFieldCreatedAt MachineSortField = "createAt"
	MachineSortFieldHostname  MachineSortField = "hostname"
	MachineSortFieldOS        MachineSortField = "os"
)

// MachineSort bundles the sort column and direction for the machines list query.
type MachineSort struct {
	Field     MachineSortField
	Ascending bool
}

// DefaultMachineSort returns the default list order: newest first.
func DefaultMachineSort() MachineSort {
	return MachineSort{Field: MachineSortFieldCreatedAt, Ascending: false}
}

// SortKey maps the machine sort to the pagination layer's representation.
func (s MachineSort) SortKey() pagination.SortKey {
	return pagination.SortKey{
		Field:     string(s.Field),
		Ascending: s.Ascending,
		String:    s.Field != MachineSortFieldCreatedAt,
	}
}

// Cursor encodes the edge cursor for a machine row under this sort.
func (s MachineSort) Cursor(m *models.Machine) string {
	switch s.Field {
	case MachineSortFieldHostname:
		return pagination.EncodeStringCursor(m.Hostname, m.Id)
	case MachineSortFieldOS:
		return pagination.EncodeStringCursor(m.OS, m.Id)
	default:
		return pagination.EncodeCursor(m.CreateAt, m.Id)
	}
}

// IMachineRepository defines the interface for Machine database operations.
type IMachineRepository interface {
	Create(ctx context.Context, m *models.Machine) error
	// EnsureFromSession atomically finds or inserts the operation's Machine for
	// models.FsMachineKey(s), leaving existing rows untouched ($setOnInsert).
	// Returns (machine, true, nil) when newly inserted, (machine, false, nil)
	// when a row already existed.
	EnsureFromSession(ctx context.Context, s models.MinionSession) (*models.Machine, bool, error)
	FindByID(ctx context.Context, id uuid.UUID) (models.Machine, error)
	FindByOperationAndKey(ctx context.Context, opID uuid.UUID, machineKey string) (*models.Machine, error)
	FindByOperationIDWithCursor(ctx context.Context, opID uuid.UUID, filter MachineFilter, sort MachineSort, cursor *pagination.Cursor, limit int64, forward bool) ([]models.Machine, error)
	CountByOperationID(ctx context.Context, opID uuid.UUID, filter MachineFilter) (int64, error)
	Update(ctx context.Context, m *models.Machine, updates map[string]interface{}) error
	Delete(ctx context.Context, m *models.Machine) error
	DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error
	// DropLegacyHosts drops the retired "hosts" collection if present.
	DropLegacyHosts(ctx context.Context) error
	// BackfillFromSessions ensures every existing non-deleted-operation minion
	// session has a corresponding Machine row, ordered oldest-first.
	BackfillFromSessions(ctx context.Context) (int64, error)
}

type machineRepository struct {
	db   database.Database
	coll database.Collection
}

func NewMachineRepository(db database.Database) IMachineRepository {
	coll := db.Collection(machineCollection)

	db.EnsureIndexes(context.Background(), machineCollection, []opts.IndexModel{
		{Key: []string{"operation_id", "-updateAt"}},
		{Key: []string{"machine_id"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		// Session-backed machines carry a non-empty machine_key (FsMachineKey);
		// manual recon entries omit machine_key so they never collide here.
		{
			Key: []string{"operation_id", "machine_key"},
			IndexOptions: new(options.IndexOptions).
				SetUnique(true).
				SetPartialFilterExpression(bson.M{
					"machine_key": bson.M{"$type": "string", "$gt": ""},
				}),
		},
		{Key: []string{"operation_id"}},
		{Key: []string{"operation_id", "-createAt", "-_id"}},
		{Key: []string{"operation_id", "hostname", "_id"}, IndexOptions: new(options.IndexOptions).SetCollation(caseInsensitiveSortCollation)},
		{Key: []string{"operation_id", "os", "_id"}, IndexOptions: new(options.IndexOptions).SetCollation(caseInsensitiveSortCollation)},
	})

	return &machineRepository{db: db, coll: coll}
}

func (r *machineRepository) Create(ctx context.Context, m *models.Machine) error {
	m.Rev = 1
	_, err := r.coll.InsertOne(ctx, m)
	return err
}

func (r *machineRepository) EnsureFromSession(ctx context.Context, s models.MinionSession) (*models.Machine, bool, error) {
	if s.OperationID == uuid.Nil {
		return nil, false, fmt.Errorf("session operation_id is empty")
	}
	key := models.FsMachineKey(s)
	at := s.CreatedAt.UTC()
	if s.CreatedAt.IsZero() {
		at = time.Now().UTC()
	}

	candidateID := uuid.New()
	filter := bson.M{
		"operation_id": s.OperationID,
		"machine_key":  key,
	}
	update := bson.M{
		"$setOnInsert": bson.M{
			"rev":           int64(1),
			"machine_id":    candidateID,
			"operation_id":  s.OperationID,
			"machine_key":   key,
			"hostname":      models.MachineHostnameFromSession(s),
			"description":   "",
			"interfaces":    []models.Interface{},
			"routes":        []models.Route{},
			"logins":        []models.Login{},
			"os":            strings.ToLower(strings.TrimSpace(s.Hello.OS)),
			"emoji":         "",
			"icon":          "",
			"color":         "",
			"created_by_id": uuid.Nil,
			"createAt":      at,
			"updateAt":      at,
		},
	}

	raw, err := r.coll.RawCollection()
	if err != nil {
		return nil, false, err
	}
	findOpts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)
	var out models.Machine
	err = raw.FindOneAndUpdate(ctx, filter, update, findOpts).Decode(&out)
	if mongo.IsDuplicateKeyError(err) {
		// Another concurrent session check-in won the insert race; read the winner.
		if findErr := r.coll.FindOne(ctx, filter).One(&out); findErr != nil {
			return nil, false, findErr
		}
		return &out, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &out, out.MachineID == candidateID, nil
}

func (r *machineRepository) FindByID(ctx context.Context, id uuid.UUID) (models.Machine, error) {
	var m models.Machine
	err := r.coll.FindOne(ctx, bson.M{"machine_id": id}).One(&m)
	return m, err
}

func (r *machineRepository) FindByOperationAndKey(ctx context.Context, opID uuid.UUID, machineKey string) (*models.Machine, error) {
	if machineKey == "" {
		return nil, nil
	}
	var m models.Machine
	err := r.coll.FindOne(ctx, bson.M{"operation_id": opID, "machine_key": machineKey}).One(&m)
	if IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *machineRepository) FindByOperationIDWithCursor(ctx context.Context, opID uuid.UUID, filter MachineFilter, sort MachineSort, cursor *pagination.Cursor, limit int64, forward bool) ([]models.Machine, error) {
	key := sort.SortKey()
	if err := key.ValidateCursor(cursor); err != nil {
		return nil, err
	}

	q := r.coll.Find(ctx, pagination.ApplyCursorFilterKey(buildMachineFilter(opID, filter), cursor, forward, key))
	if key.String {
		q = q.Collation(caseInsensitiveSortCollation)
	}

	var machines []models.Machine
	err := q.
		Sort(pagination.SortFieldsKey(forward, key)...).
		Limit(limit).
		All(&machines)

	if !forward && len(machines) > 0 {
		for i, j := 0, len(machines)-1; i < j; i, j = i+1, j-1 {
			machines[i], machines[j] = machines[j], machines[i]
		}
	}

	return machines, err
}

func (r *machineRepository) CountByOperationID(ctx context.Context, opID uuid.UUID, filter MachineFilter) (int64, error) {
	return r.coll.Count(ctx, buildMachineFilter(opID, filter))
}

func (r *machineRepository) Update(ctx context.Context, m *models.Machine, updates map[string]interface{}) error {
	return revMiss(ctx, r.coll.UpdateOne(ctx,
		revFilter(ctx, bson.M{"machine_id": m.MachineID, "operation_id": m.OperationID}),
		revised(bson.M{"$set": bson.M(updates)}),
	))
}

func (r *machineRepository) Delete(ctx context.Context, m *models.Machine) error {
	return r.coll.Remove(ctx,
		bson.M{"machine_id": m.MachineID, "operation_id": m.OperationID},
	)
}

func (r *machineRepository) DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error {
	_, err := r.coll.RemoveAll(ctx, bson.M{"operation_id": operationID})
	return err
}

func (r *machineRepository) DropLegacyHosts(ctx context.Context) error {
	err := r.db.Collection(legacyHostCollection).DropCollection(ctx)
	var cmdErr mongo.CommandError
	if errors.As(err, &cmdErr) && cmdErr.Code == 26 { // NamespaceNotFound
		return nil
	}
	return err
}

func (r *machineRepository) BackfillFromSessions(ctx context.Context) (int64, error) {
	type opMachine struct {
		op  uuid.UUID
		key string
	}

	// Preload existing session-backed machine keys so restarts after the initial
	// backfill perform zero upserts instead of rewriting every machine row.
	var existing []struct {
		OperationID uuid.UUID `bson:"operation_id"`
		MachineKey  string    `bson:"machine_key"`
	}
	if err := r.coll.
		Find(ctx, bson.M{"machine_key": bson.M{"$type": "string", "$gt": ""}}).
		Select(bson.M{"operation_id": 1, "machine_key": 1}).
		All(&existing); err != nil {
		return 0, fmt.Errorf("list existing machines for backfill: %w", err)
	}
	seen := make(map[opMachine]struct{}, len(existing))
	for _, m := range existing {
		seen[opMachine{op: m.OperationID, key: m.MachineKey}] = struct{}{}
	}

	var sessions []models.MinionSession
	err := r.db.Collection(minionSessionCollection).
		Find(ctx, bson.M{"close_reason": bson.M{"$ne": models.MinionSessionClosedOperationDeleted}}).
		Select(bson.M{
			"operation_id": 1,
			"session_id":   1,
			"number":       1,
			"created_at":   1,
			"hello":        1,
		}).
		Sort("created_at").
		All(&sessions)
	if err != nil {
		return 0, fmt.Errorf("list minion sessions for machine backfill: %w", err)
	}

	var createdCount int64
	for _, s := range sessions {
		if s.OperationID == uuid.Nil || s.SessionID == uuid.Nil {
			continue
		}
		k := opMachine{op: s.OperationID, key: models.FsMachineKey(s)}
		if _, dup := seen[k]; dup {
			continue
		}
		seen[k] = struct{}{}
		_, created, err := r.EnsureFromSession(ctx, s)
		if err != nil {
			return createdCount, fmt.Errorf("ensure machine for session %s: %w", s.SessionID, err)
		}
		if created {
			createdCount++
		}
	}
	return createdCount, nil
}

func buildMachineFilter(opID uuid.UUID, f MachineFilter) bson.M {
	q := bson.M{"operation_id": opID}
	if f.Search != "" {
		rx := bson.M{"$regex": searchPattern(f.Search), "$options": "i"}
		q["$or"] = bson.A{
			bson.M{"hostname": rx},
			bson.M{"machine_key": rx},
			bson.M{"os": rx},
			bson.M{"description": rx},
			// Regex against an array field matches if any element matches —
			// finds a machine by any of its interface addresses or user footprints.
			bson.M{"interfaces.addresses": rx},
			bson.M{"logins.user": rx},
		}
	}
	if f.UpdatedSince != nil {
		q["updateAt"] = bson.M{"$gte": *f.UpdatedSince}
	}
	return q
}
