package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/qiniu/qmgo"
	opts "github.com/qiniu/qmgo/options"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const buildRecipeCollection = "build_recipes"

// IBuildRecipeRepository stores global build recipes.
type IBuildRecipeRepository interface {
	Insert(ctx context.Context, rec *models.BuildRecipe) error
	FindByRecipeID(ctx context.Context, recipeID uuid.UUID) (*models.BuildRecipe, error)
	List(ctx context.Context, search string) ([]models.BuildRecipe, error)
	Update(ctx context.Context, rec *models.BuildRecipe) (bool, error)
	Delete(ctx context.Context, recipeID uuid.UUID) (bool, error)
}

type buildRecipeRepository struct{ coll database.Collection }

func NewBuildRecipeRepository(db database.Database) IBuildRecipeRepository {
	db.EnsureIndexes(context.Background(), buildRecipeCollection, []opts.IndexModel{
		{Key: []string{"recipe_id"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		{Key: []string{"-updated_at"}},
	})
	return &buildRecipeRepository{coll: db.Collection(buildRecipeCollection)}
}

func (r *buildRecipeRepository) Insert(ctx context.Context, rec *models.BuildRecipe) error {
	_, err := r.coll.InsertOne(ctx, rec)
	return err
}

func (r *buildRecipeRepository) FindByRecipeID(ctx context.Context, recipeID uuid.UUID) (*models.BuildRecipe, error) {
	var rec models.BuildRecipe
	if err := r.coll.Find(ctx, bson.M{"recipe_id": recipeID}).One(&rec); err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *buildRecipeRepository) List(ctx context.Context, search string) ([]models.BuildRecipe, error) {
	q := bson.M{}
	if s := strings.TrimSpace(search); s != "" {
		rx := bson.M{"$regex": searchPattern(s), "$options": "i"}
		q["$or"] = bson.A{
			bson.M{"name": rx},
			bson.M{"description": rx},
			bson.M{"owner_username": rx},
			bson.M{"nodes.module_name": rx},
			bson.M{"nodes.target": rx},
		}
	}
	out := []models.BuildRecipe{}
	err := r.coll.Find(ctx, q).Sort("-updated_at").Limit(500).All(&out)
	return out, err
}

func (r *buildRecipeRepository) Update(ctx context.Context, rec *models.BuildRecipe) (bool, error) {
	now := rec.UpdatedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}
	return matched(r.coll.UpdateOne(ctx, bson.M{"recipe_id": rec.RecipeID}, bson.M{
		"$set": bson.M{
			"name":        rec.Name,
			"description": rec.Description,
			"nodes":       rec.Nodes,
			"edges":       rec.Edges,
			"updated_at":  now,
			"updateAt":    now,
		},
	}))
}

func (r *buildRecipeRepository) Delete(ctx context.Context, recipeID uuid.UUID) (bool, error) {
	err := r.coll.Remove(ctx, bson.M{"recipe_id": recipeID})
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return false, nil
	}
	return err == nil, err
}
