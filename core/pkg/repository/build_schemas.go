package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/qiniu/qmgo"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// buildSchemasCollection keeps the build schemas builds were built with:
// each one once, by a hash of it, however many builds name it
// (models.Build.SchemaID). Instances of one factory kind can declare
// different schemas under one version (another release of the factory):
// a build's sessions follow the one its minion was built from.
const buildSchemasCollection = "build_schemas"

// keptBuildSchema is a build schema as kept: never changed once written.
type keptBuildSchema struct {
	ID         string                   `bson:"_id"`
	ModuleName string                   `bson:"module_name"`
	Schema     models.ModuleBuildSchema `bson:"schema"`
	KeptAt     time.Time                `bson:"kept_at"`
}

// buildSchemaStore reads and writes them. Kept schemas never change, so
// each one read or written is remembered for the process's life: few
// (one per factory release), and read on every session's command list.
type buildSchemaStore struct {
	coll database.Collection
	mu   sync.Mutex
	byID map[string]*models.ModuleBuildSchema
}

func newBuildSchemaStore(db database.Database) *buildSchemaStore {
	return &buildSchemaStore{coll: db.Collection(buildSchemasCollection), byID: map[string]*models.ModuleBuildSchema{}}
}

// buildSchemaID is a schema's id: the SHA-256 of its JSON.
func buildSchemaID(schema protocol.BuildSchema) (string, error) {
	raw, err := json.Marshal(schema)
	if err != nil {
		return "", fmt.Errorf("encode a build schema: %w", err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func (s *buildSchemaStore) remembered(id string) (*models.ModuleBuildSchema, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sc, ok := s.byID[id]
	return sc, ok
}

func (s *buildSchemaStore) remember(id string, sc *models.ModuleBuildSchema) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byID[id] = sc
}

func (s *buildSchemaStore) keep(ctx context.Context, moduleName string, schema protocol.BuildSchema) (string, error) {
	id, err := buildSchemaID(schema)
	if err != nil {
		return "", err
	}
	if _, ok := s.remembered(id); ok {
		return id, nil
	}
	doc := keptBuildSchema{ID: id, ModuleName: moduleName, Schema: models.ModuleBuildSchema{BuildSchema: schema}, KeptAt: time.Now().UTC()}
	if _, err := s.coll.InsertOne(ctx, doc); err != nil && !mongo.IsDuplicateKeyError(err) {
		return "", fmt.Errorf("keep a build schema: %w", err)
	}
	s.remember(id, &doc.Schema)
	return id, nil
}

// find is the schema kept under id; nil when there is none.
func (s *buildSchemaStore) find(ctx context.Context, id string) (*models.ModuleBuildSchema, error) {
	if sc, ok := s.remembered(id); ok {
		return sc, nil
	}
	var doc keptBuildSchema
	err := s.coll.Find(ctx, bson.M{"_id": id}).One(&doc)
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load a build schema: %w", err)
	}
	if !doc.Schema.Current() {
		// Kept in a format core no longer reads.
		return nil, nil
	}
	s.remember(id, &doc.Schema)
	return &doc.Schema, nil
}
