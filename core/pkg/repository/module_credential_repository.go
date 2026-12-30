package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/qiniu/qmgo"
	opts "github.com/qiniu/qmgo/options"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const moduleCredentialCollection = "module_credentials"

// ErrModuleCredentialExists is returned when creating a credential for an
// instance (or username) that already has one.
var ErrModuleCredentialExists = errors.New("module credential already exists")

// IModuleCredentialRepository stores per-module RabbitMQ credential metadata
// and salted RabbitMQ password hashes so core can verify AMQP user_id claims
// and reconcile users/ACLs into RabbitMQ on startup.
type IModuleCredentialRepository interface {
	Create(ctx context.Context, cred *models.ModuleCredential) error
	FindByInstance(ctx context.Context, instance string) (models.ModuleCredential, error)
	FindByUsername(ctx context.Context, username string) (models.ModuleCredential, error)
	List(ctx context.Context, moduleType, search string) ([]models.ModuleCredential, error)
	UpdateRotation(ctx context.Context, instance, passwordHash string, by *models.ModuleActor, at time.Time) (models.ModuleCredential, error)
	UpdateStatus(ctx context.Context, instance, status string) (bool, error)
	RecordSync(ctx context.Context, instance string, at time.Time, syncErr string) error
	TouchLastUsed(ctx context.Context, username string, at time.Time) error
	Delete(ctx context.Context, instance string) (bool, error)
}

type moduleCredentialRepository struct {
	coll database.Collection
}

func NewModuleCredentialRepository(db database.Database) IModuleCredentialRepository {
	coll := db.Collection(moduleCredentialCollection)

	db.EnsureIndexes(context.Background(), moduleCredentialCollection, []opts.IndexModel{
		{Key: []string{"instance"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		{Key: []string{"username"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		{Key: []string{"module_type"}},
	})

	return &moduleCredentialRepository{coll: coll}
}

func (r *moduleCredentialRepository) Create(ctx context.Context, cred *models.ModuleCredential) error {
	_, err := r.coll.InsertOne(ctx, cred)
	if err != nil && mongo.IsDuplicateKeyError(err) {
		return ErrModuleCredentialExists
	}
	return err
}

func (r *moduleCredentialRepository) FindByInstance(ctx context.Context, instance string) (models.ModuleCredential, error) {
	var out models.ModuleCredential
	err := r.coll.FindOne(ctx, bson.M{"instance": instance}).One(&out)
	return out, err
}

func (r *moduleCredentialRepository) FindByUsername(ctx context.Context, username string) (models.ModuleCredential, error) {
	var out models.ModuleCredential
	err := r.coll.FindOne(ctx, bson.M{"username": username}).One(&out)
	return out, err
}

func (r *moduleCredentialRepository) List(ctx context.Context, moduleType, search string) ([]models.ModuleCredential, error) {
	filter := bson.M{}
	if moduleType = strings.TrimSpace(moduleType); moduleType != "" {
		filter["module_type"] = moduleType
	}
	if search = strings.TrimSpace(search); search != "" {
		rx := bson.M{"$regex": searchPattern(search), "$options": "i"}
		filter["$or"] = bson.A{
			bson.M{"instance": rx},
			bson.M{"username": rx},
			bson.M{"module_type": rx},
		}
	}
	out := []models.ModuleCredential{}
	err := r.coll.Find(ctx, filter).Sort("-createAt", "instance").All(&out)
	return out, err
}

func (r *moduleCredentialRepository) UpdateRotation(ctx context.Context, instance, passwordHash string, by *models.ModuleActor, at time.Time) (models.ModuleCredential, error) {
	set := bson.M{
		"password_hash": passwordHash,
		"rotated_at":    at,
	}
	if by != nil {
		set["rotated_by"] = by
	}
	if err := r.coll.UpdateOne(ctx, bson.M{"instance": instance}, bson.M{"$set": set}); err != nil {
		return models.ModuleCredential{}, err
	}
	return r.FindByInstance(ctx, instance)
}

func (r *moduleCredentialRepository) UpdateStatus(ctx context.Context, instance, status string) (bool, error) {
	err := r.coll.UpdateOne(ctx, bson.M{"instance": instance}, bson.M{"$set": bson.M{"status": status}})
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *moduleCredentialRepository) RecordSync(ctx context.Context, instance string, at time.Time, syncErr string) error {
	set := bson.M{"last_synced_at": at}
	unset := bson.M{}
	if syncErr != "" {
		set["last_sync_error"] = syncErr
	} else {
		unset["last_sync_error"] = ""
	}
	update := bson.M{"$set": set}
	if len(unset) > 0 {
		update["$unset"] = unset
	}
	err := r.coll.UpdateOne(ctx, bson.M{"instance": instance}, update)
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return nil
	}
	return err
}

func (r *moduleCredentialRepository) TouchLastUsed(ctx context.Context, username string, at time.Time) error {
	err := r.coll.UpdateOne(ctx, bson.M{"username": username}, bson.M{"$set": bson.M{"last_used_at": at}})
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return nil
	}
	return err
}

func (r *moduleCredentialRepository) Delete(ctx context.Context, instance string) (bool, error) {
	return matched(r.coll.Remove(ctx, bson.M{"instance": instance}))
}
