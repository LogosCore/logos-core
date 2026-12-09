package repository

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
)

// The rows naming each of many credentials are counted in one aggregation:
// a row naming two counts for both; credentials no row names count 0.
func TestIntegrationCountByCredentialIDs(t *testing.T) {
	db := integrationDB(t)
	coll := db.Collection("usage_counts")
	a, b, c, none := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	ctx := context.Background()
	if _, err := coll.InsertMany(ctx, []interface{}{
		bson.M{"credential_ids": []uuid.UUID{a}},
		bson.M{"credential_ids": []uuid.UUID{a, b}},
		bson.M{"credential_ids": []uuid.UUID{c}},
		bson.M{"other": 1},
	}); err != nil {
		t.Fatal(err)
	}
	got, err := countByCredentialIDs(ctx, coll, []uuid.UUID{a, b, none})
	if err != nil {
		t.Fatal(err)
	}
	if got[a] != 2 || got[b] != 1 || got[none] != 0 || len(got) != 2 {
		t.Fatalf("%v", got)
	}
}
