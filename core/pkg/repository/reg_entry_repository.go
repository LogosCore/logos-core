package repository

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	opts "github.com/qiniu/qmgo/options"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	regKeyCollection     = "reg_keys"
	regValueCollection   = "reg_values"
	regScopeCollection   = "reg_hkcu_scopes"
	regMachineCollection = "reg_machines"
)

// RegKeyQuery is how subkeys of a registry key are asked for.
type RegKeyQuery struct {
	Search      string
	ShowDeleted bool
	After       string
	First       int64
}

// RegValueQuery is how values of a registry key are asked for.
type RegValueQuery struct {
	Sort        string // "name" (default), "type", "size"
	Desc        bool
	Search      string
	ShowDeleted bool
	After       string
	First       int64
}

// RegSearchHit is one match from registry snapshot search.
type RegSearchHit struct {
	Kind     string // "key" or "value"
	ScopeKey string
	Key      *models.RegKeyEntry
	Value    *models.RegValueEntry
}

// IRegEntryRepository keeps the registry browser's snapshots (models.RegKeyEntry,
// models.RegValueEntry, models.RegHKCUScope).
type IRegEntryRepository interface {
	ResolveHKCUScope(ctx context.Context, op uuid.UUID, machine, user, sid string, at time.Time) (string, error)
	ListHKCUScopes(ctx context.Context, op uuid.UUID, machine string) ([]models.RegHKCUScope, error)
	UpsertRegUsers(ctx context.Context, op uuid.UUID, machine string, users []protocol.RegUser, at time.Time, ref models.FsTaskRef) error
	GetMachineMeta(ctx context.Context, op uuid.UUID, machine string) (*models.RegMachineMeta, error)

	EnsureKeys(ctx context.Context, op uuid.UUID, machine, scopeKey string, keys []models.RegKeyEntry) error
	ListingPiece(ctx context.Context, op uuid.UUID, machine, scopeKey string, key models.RegKeyEntry,
		subkeys []models.RegKeyEntry, values []models.RegValueEntry, at time.Time, ref models.FsTaskRef) error
	ListingWhole(ctx context.Context, op uuid.UUID, machine, scopeKey string, key models.RegKeyEntry, at time.Time, ref models.FsTaskRef) error
	ListingFailed(ctx context.Context, op uuid.UUID, machine, scopeKey string, key models.RegKeyEntry, why string, at time.Time, ref models.FsTaskRef) error

	CreateKey(ctx context.Context, op uuid.UUID, machine, scopeKey string, key models.RegKeyEntry, ancestors []models.RegKeyEntry, at time.Time, ref models.FsTaskRef) error
	DeleteKey(ctx context.Context, op uuid.UUID, machine, scopeKey string, key models.RegKeyEntry, at time.Time, ref models.FsTaskRef) error
	SetValue(ctx context.Context, op uuid.UUID, machine, scopeKey string, key models.RegKeyEntry, ancestors []models.RegKeyEntry, val models.RegValueEntry, at time.Time, ref models.FsTaskRef) error
	DeleteValue(ctx context.Context, op uuid.UUID, machine, scopeKey, keyPathKey, nameKey string, at time.Time, ref models.FsTaskRef) error

	GetKey(ctx context.Context, op uuid.UUID, machine, scopeKey, pathKey string) (*models.RegKeyEntry, error)
	Keys(ctx context.Context, op uuid.UUID, machine, scopeKey, parentKey string, q RegKeyQuery) ([]models.RegKeyEntry, string, error)
	Values(ctx context.Context, op uuid.UUID, machine, scopeKey, keyPathKey string, q RegValueQuery) ([]models.RegValueEntry, string, error)
	Search(ctx context.Context, op uuid.UUID, machine, scopeKey, rootPathKey, pattern string, showDeleted bool, after string, first int64) ([]RegSearchHit, string, error)
	// DeleteTree hard-deletes rootPathKey and all subkeys and values under it
	// from machine's registry snapshot (and the HKCU scope row when deleting an
	// entire HKCU user hive).
	DeleteTree(ctx context.Context, op uuid.UUID, machine, scopeKey, rootPathKey string) (deletedKeys, deletedValues int64, err error)
	DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error
}

type regEntryRepository struct {
	keys     database.Collection
	values   database.Collection
	scopes   database.Collection
	machines database.Collection
}

func NewRegEntryRepository(db database.Database) IRegEntryRepository {
	db.EnsureIndexes(context.Background(), regKeyCollection, []opts.IndexModel{
		{Key: []string{"operation_id", "machine", "scope_key", "path_key"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		{Key: []string{"operation_id", "machine", "scope_key", "parent_key", "name_key", "path_key"}},
		{Key: []string{"operation_id", "machine", "scope_key", "parent_key", "changed_at"}},
	})
	db.EnsureIndexes(context.Background(), regValueCollection, []opts.IndexModel{
		{Key: []string{"operation_id", "machine", "scope_key", "key_path_key", "name_key"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		{Key: []string{"operation_id", "machine", "scope_key", "key_path_key", "default_rank", "name_key"}},
		{Key: []string{"operation_id", "machine", "scope_key", "key_path_key", "default_rank", "type", "name_key"}},
		{Key: []string{"operation_id", "machine", "scope_key", "key_path_key", "default_rank", "size_key", "name_key"}},
	})
	db.EnsureIndexes(context.Background(), regScopeCollection, []opts.IndexModel{
		{Key: []string{"operation_id", "machine", "scope_key"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		{Key: []string{"operation_id", "machine", "user_key"}},
	})
	db.EnsureIndexes(context.Background(), regMachineCollection, []opts.IndexModel{
		{Key: []string{"operation_id", "machine"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
	})
	return &regEntryRepository{
		keys:     db.Collection(regKeyCollection),
		values:   db.Collection(regValueCollection),
		scopes:   db.Collection(regScopeCollection),
		machines: db.Collection(regMachineCollection),
	}
}

func (r *regEntryRepository) ResolveHKCUScope(ctx context.Context, op uuid.UUID, machine, user, sid string, at time.Time) (string, error) {
	return r.upsertHKCUScope(ctx, op, machine, user, sid, "", nil, at)
}

func (r *regEntryRepository) upsertHKCUScope(ctx context.Context, op uuid.UUID, machine, user, sid, profilePath string, loaded *bool, at time.Time) (string, error) {
	c, err := r.scopes.RawCollection()
	if err != nil {
		return "", err
	}
	userTrim := strings.TrimSpace(user)
	userKey := strings.ToLower(userTrim)
	sidNorm := strings.ToUpper(strings.TrimSpace(sid))
	if sidNorm == "" && strings.HasPrefix(strings.ToUpper(userTrim), "S-1-") {
		sidNorm = strings.ToUpper(userTrim)
		userTrim = ""
		userKey = ""
	}
	scopeKey := ""
	if sidNorm != "" {
		scopeKey = "sid:" + sidNorm
	} else {
		if userKey != "" {
			var existing models.RegHKCUScope
			err := c.FindOne(ctx, bson.M{"operation_id": op, "machine": machine, "user_key": userKey},
				options.FindOne().SetSort(bson.D{{Key: "last_seen_at", Value: -1}})).Decode(&existing)
			if err == nil && existing.ScopeKey != "" {
				scopeKey = existing.ScopeKey
			} else if !strings.Contains(userKey, `\`) {
				// Unambiguous bare username match (e.g. "alice" -> "corp\alice").
				cur, err := c.Find(ctx, bson.M{
					"operation_id": op,
					"machine":      machine,
					"user_key":     bson.M{"$regex": `\\` + regexp.QuoteMeta(userKey) + `$`},
				})
				if err == nil {
					var matches []models.RegHKCUScope
					if cur.All(ctx, &matches) == nil && len(matches) == 1 {
						scopeKey = matches[0].ScopeKey
					}
					_ = cur.Close(ctx)
				}
			}
		}
		if scopeKey == "" {
			if userKey != "" {
				scopeKey = "user:" + userKey
			} else {
				scopeKey = "user:unknown"
			}
		}
	}
	set := bson.M{"last_seen_at": at}
	if userTrim != "" {
		set["user"] = userTrim
		set["user_key"] = userKey
	}
	if sidNorm != "" {
		set["sid"] = sidNorm
	}
	if profilePath != "" {
		set["profile_path"] = profilePath
	}
	if loaded != nil {
		set["loaded"] = *loaded
	}
	_, err = c.UpdateOne(ctx, bson.M{"operation_id": op, "machine": machine, "scope_key": scopeKey},
		bson.M{"$set": set, "$setOnInsert": bson.M{"operation_id": op, "machine": machine, "scope_key": scopeKey}},
		options.Update().SetUpsert(true))
	if mongo.IsDuplicateKeyError(err) {
		_, err = c.UpdateOne(ctx, bson.M{"operation_id": op, "machine": machine, "scope_key": scopeKey},
			bson.M{"$set": set})
	}
	if err != nil {
		return "", err
	}
	// If we now know both SID and user, merge any earlier user:<name> scope into sid:<SID>.
	if sidNorm != "" && userKey != "" {
		oldScope := "user:" + userKey
		if err := r.mergeHKCUScope(ctx, op, machine, oldScope, scopeKey); err != nil {
			return "", err
		}
	}
	return scopeKey, nil
}

func (r *regEntryRepository) mergeHKCUScope(ctx context.Context, op uuid.UUID, machine, fromScope, toScope string) error {
	if fromScope == "" || fromScope == toScope {
		return nil
	}
	sc, err := r.scopes.RawCollection()
	if err != nil {
		return err
	}
	res, err := sc.DeleteOne(ctx, bson.M{"operation_id": op, "machine": machine, "scope_key": fromScope})
	if err != nil || res.DeletedCount == 0 {
		return err
	}
	kc, err := r.keys.RawCollection()
	if err != nil {
		return err
	}
	cur, err := kc.Find(ctx, bson.M{"operation_id": op, "machine": machine, "scope_key": fromScope})
	if err != nil {
		return err
	}
	var oldKeys []models.RegKeyEntry
	err = cur.All(ctx, &oldKeys)
	_ = cur.Close(ctx)
	if err != nil {
		return err
	}
	for _, k := range oldKeys {
		k.ScopeKey = toScope
		_, err := kc.UpdateOne(ctx,
			bson.M{"operation_id": op, "machine": machine, "scope_key": toScope, "path_key": k.PathKey},
			bson.M{"$setOnInsert": k},
			options.Update().SetUpsert(true))
		if err != nil && !mongo.IsDuplicateKeyError(err) {
			return err
		}
	}
	if _, err := kc.DeleteMany(ctx, bson.M{"operation_id": op, "machine": machine, "scope_key": fromScope}); err != nil {
		return err
	}

	vc, err := r.values.RawCollection()
	if err != nil {
		return err
	}
	vcur, err := vc.Find(ctx, bson.M{"operation_id": op, "machine": machine, "scope_key": fromScope})
	if err != nil {
		return err
	}
	var oldVals []models.RegValueEntry
	err = vcur.All(ctx, &oldVals)
	_ = vcur.Close(ctx)
	if err != nil {
		return err
	}
	for _, v := range oldVals {
		v.ScopeKey = toScope
		_, err := vc.UpdateOne(ctx,
			bson.M{"operation_id": op, "machine": machine, "scope_key": toScope, "key_path_key": v.KeyPathKey, "name_key": v.NameKey},
			bson.M{"$setOnInsert": v},
			options.Update().SetUpsert(true))
		if err != nil && !mongo.IsDuplicateKeyError(err) {
			return err
		}
	}
	_, err = vc.DeleteMany(ctx, bson.M{"operation_id": op, "machine": machine, "scope_key": fromScope})
	return err
}

func (r *regEntryRepository) UpsertRegUsers(ctx context.Context, op uuid.UUID, machine string, users []protocol.RegUser, at time.Time, ref models.FsTaskRef) error {
	for _, u := range users {
		loaded := u.Loaded
		if _, err := r.upsertHKCUScope(ctx, op, machine, u.User, u.SID, u.ProfilePath, &loaded, at); err != nil {
			return err
		}
	}
	mc, err := r.machines.RawCollection()
	if err != nil {
		return err
	}
	_, err = mc.UpdateOne(ctx,
		bson.M{
			"operation_id": op,
			"machine":      machine,
			"$or": []bson.M{
				{"users_listed_at": bson.M{"$exists": false}},
				{"users_listed_at": bson.M{"$lte": at}},
			},
		},
		bson.M{
			"$set":         bson.M{"users_listed_at": at, "users_listed_by": ref},
			"$setOnInsert": bson.M{"operation_id": op, "machine": machine},
		},
		options.Update().SetUpsert(true))
	if mongo.IsDuplicateKeyError(err) {
		_, err = mc.UpdateOne(ctx,
			bson.M{"operation_id": op, "machine": machine, "users_listed_at": bson.M{"$lte": at}},
			bson.M{"$set": bson.M{"users_listed_at": at, "users_listed_by": ref}})
	}
	return err
}

func (r *regEntryRepository) GetMachineMeta(ctx context.Context, op uuid.UUID, machine string) (*models.RegMachineMeta, error) {
	mc, err := r.machines.RawCollection()
	if err != nil {
		return nil, err
	}
	var out models.RegMachineMeta
	err = mc.FindOne(ctx, bson.M{"operation_id": op, "machine": machine}).Decode(&out)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *regEntryRepository) ListHKCUScopes(ctx context.Context, op uuid.UUID, machine string) ([]models.RegHKCUScope, error) {
	c, err := r.scopes.RawCollection()
	if err != nil {
		return nil, err
	}
	cur, err := c.Find(ctx, bson.M{"operation_id": op, "machine": machine},
		options.Find().SetSort(bson.D{{Key: "last_seen_at", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []models.RegHKCUScope
	return out, cur.All(ctx, &out)
}

func (r *regEntryRepository) EnsureKeys(ctx context.Context, op uuid.UUID, machine, scopeKey string, keys []models.RegKeyEntry) error {
	if len(keys) == 0 {
		return nil
	}
	c, err := r.keys.RawCollection()
	if err != nil {
		return err
	}
	modelsWrite := make([]mongo.WriteModel, 0, len(keys))
	for _, k := range keys {
		filter := bson.M{"operation_id": op, "machine": machine, "scope_key": scopeKey, "path_key": k.PathKey}
		doc := bson.M{
			"operation_id": op,
			"machine":      machine,
			"scope_key":    scopeKey,
			"hive":         k.Hive,
			"path":         k.Path,
			"path_key":     k.PathKey,
			"parent":       k.Parent,
			"parent_key":   k.ParentKey,
			"name":         k.Name,
			"name_key":     k.NameKey,
			"changed_at":   time.Time{},
			"known":        false,
		}
		modelsWrite = append(modelsWrite, mongo.NewUpdateOneModel().SetFilter(filter).SetUpdate(bson.M{"$setOnInsert": doc}).SetUpsert(true))
	}
	_, err = c.BulkWrite(ctx, modelsWrite, options.BulkWrite().SetOrdered(false))
	return ignoreBulkDuplicate(err)
}

func (r *regEntryRepository) ListingPiece(ctx context.Context, op uuid.UUID, machine, scopeKey string, key models.RegKeyEntry,
	subkeys []models.RegKeyEntry, values []models.RegValueEntry, at time.Time, ref models.FsTaskRef) error {
	cKeys, err := r.keys.RawCollection()
	if err != nil {
		return err
	}
	if err := r.upsertKeySeen(ctx, cKeys, op, machine, scopeKey, key, true, true, at, ref); err != nil {
		return err
	}
	if len(subkeys) > 0 {
		writes := make([]mongo.WriteModel, 0, len(subkeys))
		for _, sk := range subkeys {
			filter := bson.M{
				"operation_id": op, "machine": machine, "scope_key": scopeKey, "path_key": sk.PathKey,
				"$or": []bson.M{{"changed_at": bson.M{"$lte": at}}, {"changed_at": bson.M{"$exists": false}}},
			}
			set := bson.M{
				"hive": sk.Hive, "path": sk.Path, "parent": sk.Parent, "name": sk.Name,
				"changed_at": at, "known": true, "seen_at": at, "seen_by": ref,
			}
			if sk.Modified != nil {
				set["modified"] = *sk.Modified
			}
			onInsert := bson.M{
				"operation_id": op, "machine": machine, "scope_key": scopeKey,
				"path_key": sk.PathKey, "parent_key": sk.ParentKey, "name_key": sk.NameKey,
			}
			writes = append(writes, mongo.NewUpdateOneModel().SetFilter(filter).SetUpdate(bson.M{
				"$set":         set,
				"$unset":       bson.M{"gone_at": "", "gone_by": "", "gone_how": ""},
				"$setOnInsert": onInsert,
			}).SetUpsert(true))
		}
		if _, err := cKeys.BulkWrite(ctx, writes, options.BulkWrite().SetOrdered(false)); ignoreBulkDuplicate(err) != nil {
			return err
		}
	}
	if len(values) > 0 {
		cVals, err := r.values.RawCollection()
		if err != nil {
			return err
		}
		writes := make([]mongo.WriteModel, 0, len(values))
		for _, v := range values {
			filter := bson.M{
				"operation_id": op, "machine": machine, "scope_key": scopeKey, "key_path_key": v.KeyPathKey, "name_key": v.NameKey,
				"$or": []bson.M{{"changed_at": bson.M{"$lte": at}}, {"changed_at": bson.M{"$exists": false}}},
			}
			set := bson.M{
				"key_path": v.KeyPath, "name": v.Name, "default_rank": v.DefaultRank,
				"type": v.Type, "size_key": v.SizeKey, "truncated": v.Truncated,
				"changed_at": at, "seen_at": at, "seen_by": ref,
			}
			unset := bson.M{"gone_at": "", "gone_by": "", "gone_how": ""}
			if v.RawType != nil {
				set["raw_type"] = *v.RawType
			} else {
				unset["raw_type"] = ""
			}
			if v.Size != nil {
				set["size"] = *v.Size
			} else {
				unset["size"] = ""
			}
			if v.Data != nil {
				set["data"] = v.Data
			} else {
				unset["data"] = ""
			}
			if v.DataText != "" {
				set["data_text"] = v.DataText
			} else {
				unset["data_text"] = ""
			}
			onInsert := bson.M{
				"operation_id": op, "machine": machine, "scope_key": scopeKey,
				"key_path_key": v.KeyPathKey, "name_key": v.NameKey,
			}
			writes = append(writes, mongo.NewUpdateOneModel().SetFilter(filter).SetUpdate(bson.M{
				"$set": set, "$unset": unset, "$setOnInsert": onInsert,
			}).SetUpsert(true))
		}
		if _, err := cVals.BulkWrite(ctx, writes, options.BulkWrite().SetOrdered(false)); ignoreBulkDuplicate(err) != nil {
			return err
		}
	}
	return nil
}

func (r *regEntryRepository) ListingWhole(ctx context.Context, op uuid.UUID, machine, scopeKey string, key models.RegKeyEntry, at time.Time, ref models.FsTaskRef) error {
	cKeys, err := r.keys.RawCollection()
	if err != nil {
		return err
	}
	cVals, err := r.values.RawCollection()
	if err != nil {
		return err
	}
	goneSet := bson.M{"changed_at": at, "gone_at": at, "gone_by": ref, "gone_how": models.FsGoneNotListed}
	// Subkeys of this key not seen in this listing (changed_at < at).
	var missingSubkeys []models.RegKeyEntry
	cur, err := cKeys.Find(ctx, bson.M{
		"operation_id": op, "machine": machine, "scope_key": scopeKey, "parent_key": key.PathKey,
		"changed_at": bson.M{"$lt": at}, "gone_at": bson.M{"$exists": false},
	})
	if err != nil {
		return err
	}
	if err := cur.All(ctx, &missingSubkeys); err != nil {
		_ = cur.Close(ctx)
		return err
	}
	_ = cur.Close(ctx)
	for _, sk := range missingSubkeys {
		if err := r.markSubtreeGone(ctx, op, machine, scopeKey, sk.PathKey, goneSet, at); err != nil {
			return err
		}
	}
	if _, err := cKeys.UpdateMany(ctx, bson.M{
		"operation_id": op, "machine": machine, "scope_key": scopeKey, "parent_key": key.PathKey,
		"changed_at": bson.M{"$lt": at}, "gone_at": bson.M{"$exists": false},
	}, bson.M{"$set": goneSet}); err != nil {
		return err
	}
	_, err = cVals.UpdateMany(ctx, bson.M{
		"operation_id": op, "machine": machine, "scope_key": scopeKey, "key_path_key": key.PathKey,
		"changed_at": bson.M{"$lt": at}, "gone_at": bson.M{"$exists": false},
	}, bson.M{"$set": goneSet})
	return err
}

func (r *regEntryRepository) ListingFailed(ctx context.Context, op uuid.UUID, machine, scopeKey string, key models.RegKeyEntry, why string, at time.Time, ref models.FsTaskRef) error {
	cKeys, err := r.keys.RawCollection()
	if err != nil {
		return err
	}
	filter := bson.M{
		"operation_id": op, "machine": machine, "scope_key": scopeKey, "path_key": key.PathKey,
		"$or": []bson.M{
			{"listed_at": bson.M{"$lte": at}},
			{"listed_at": bson.M{"$exists": false}},
		},
	}
	set := bson.M{
		"hive": key.Hive, "path": key.Path, "parent": key.Parent, "name": key.Name,
		"list_err": why, "list_err_at": at, "list_err_by": ref,
	}
	onInsert := bson.M{
		"operation_id": op, "machine": machine, "scope_key": scopeKey,
		"path_key": key.PathKey, "parent_key": key.ParentKey, "name_key": key.NameKey,
		"changed_at": at, "known": true, "seen_at": at, "seen_by": ref,
	}
	_, err = cKeys.UpdateOne(ctx, filter, bson.M{"$set": set, "$setOnInsert": onInsert}, options.Update().SetUpsert(true))
	if mongo.IsDuplicateKeyError(err) {
		return nil
	}
	return err
}

func (r *regEntryRepository) CreateKey(ctx context.Context, op uuid.UUID, machine, scopeKey string, key models.RegKeyEntry, ancestors []models.RegKeyEntry, at time.Time, ref models.FsTaskRef) error {
	if err := r.EnsureKeys(ctx, op, machine, scopeKey, ancestors); err != nil {
		return err
	}
	cKeys, err := r.keys.RawCollection()
	if err != nil {
		return err
	}
	return r.upsertKeySeen(ctx, cKeys, op, machine, scopeKey, key, true, false, at, ref)
}

func (r *regEntryRepository) DeleteKey(ctx context.Context, op uuid.UUID, machine, scopeKey string, key models.RegKeyEntry, at time.Time, ref models.FsTaskRef) error {
	cKeys, err := r.keys.RawCollection()
	if err != nil {
		return err
	}
	goneSet := bson.M{"changed_at": at, "gone_at": at, "gone_by": ref, "gone_how": models.FsGoneDeleted}
	if err := r.markSubtreeGone(ctx, op, machine, scopeKey, key.PathKey, goneSet, at); err != nil {
		return err
	}
	filter := bson.M{
		"operation_id": op, "machine": machine, "scope_key": scopeKey, "path_key": key.PathKey,
		"$or": []bson.M{{"changed_at": bson.M{"$lte": at}}, {"changed_at": bson.M{"$exists": false}}},
	}
	onInsert := bson.M{
		"operation_id": op, "machine": machine, "scope_key": scopeKey,
		"path_key": key.PathKey, "parent_key": key.ParentKey, "name_key": key.NameKey,
		"hive": key.Hive, "path": key.Path, "parent": key.Parent, "name": key.Name, "known": true,
	}
	_, err = cKeys.UpdateOne(ctx, filter, bson.M{"$set": goneSet, "$setOnInsert": onInsert}, options.Update().SetUpsert(true))
	if mongo.IsDuplicateKeyError(err) {
		return nil
	}
	return err
}

func (r *regEntryRepository) SetValue(ctx context.Context, op uuid.UUID, machine, scopeKey string, key models.RegKeyEntry, ancestors []models.RegKeyEntry, val models.RegValueEntry, at time.Time, ref models.FsTaskRef) error {
	if err := r.EnsureKeys(ctx, op, machine, scopeKey, ancestors); err != nil {
		return err
	}
	cKeys, err := r.keys.RawCollection()
	if err != nil {
		return err
	}
	if err := r.upsertKeySeen(ctx, cKeys, op, machine, scopeKey, key, true, false, at, ref); err != nil {
		return err
	}
	cVals, err := r.values.RawCollection()
	if err != nil {
		return err
	}
	filter := bson.M{
		"operation_id": op, "machine": machine, "scope_key": scopeKey, "key_path_key": val.KeyPathKey, "name_key": val.NameKey,
		"$or": []bson.M{{"changed_at": bson.M{"$lte": at}}, {"changed_at": bson.M{"$exists": false}}},
	}
	set := bson.M{
		"key_path": val.KeyPath, "name": val.Name, "default_rank": val.DefaultRank,
		"type": val.Type, "size_key": val.SizeKey, "truncated": val.Truncated,
		"changed_at": at, "seen_at": at, "seen_by": ref, "written_at": at, "written_by": ref,
	}
	unset := bson.M{"gone_at": "", "gone_by": "", "gone_how": "", "raw_type": ""}
	if val.Size != nil {
		set["size"] = *val.Size
	} else {
		unset["size"] = ""
	}
	if val.Data != nil {
		set["data"] = val.Data
	} else {
		unset["data"] = ""
	}
	if val.DataText != "" {
		set["data_text"] = val.DataText
	} else {
		unset["data_text"] = ""
	}
	onInsert := bson.M{
		"operation_id": op, "machine": machine, "scope_key": scopeKey,
		"key_path_key": val.KeyPathKey, "name_key": val.NameKey,
	}
	_, err = cVals.UpdateOne(ctx, filter, bson.M{"$set": set, "$unset": unset, "$setOnInsert": onInsert}, options.Update().SetUpsert(true))
	if mongo.IsDuplicateKeyError(err) {
		return nil
	}
	return err
}

func (r *regEntryRepository) DeleteValue(ctx context.Context, op uuid.UUID, machine, scopeKey, keyPathKey, nameKey string, at time.Time, ref models.FsTaskRef) error {
	cVals, err := r.values.RawCollection()
	if err != nil {
		return err
	}
	_, err = cVals.UpdateOne(ctx, bson.M{
		"operation_id": op, "machine": machine, "scope_key": scopeKey, "key_path_key": keyPathKey, "name_key": nameKey,
		"$or": []bson.M{{"changed_at": bson.M{"$lte": at}}, {"changed_at": bson.M{"$exists": false}}},
	}, bson.M{"$set": bson.M{"changed_at": at, "gone_at": at, "gone_by": ref, "gone_how": models.FsGoneDeleted}})
	return err
}

func (r *regEntryRepository) upsertKeySeen(ctx context.Context, cKeys *mongo.Collection, op uuid.UUID, machine, scopeKey string,
	key models.RegKeyEntry, known, listed bool, at time.Time, ref models.FsTaskRef) error {
	filter := bson.M{
		"operation_id": op, "machine": machine, "scope_key": scopeKey, "path_key": key.PathKey,
		"$or": []bson.M{{"changed_at": bson.M{"$lte": at}}, {"changed_at": bson.M{"$exists": false}}},
	}
	set := bson.M{
		"hive": key.Hive, "path": key.Path, "parent": key.Parent, "name": key.Name,
		"changed_at": at, "known": known, "seen_at": at, "seen_by": ref,
	}
	unset := bson.M{"gone_at": "", "gone_by": "", "gone_how": ""}
	if key.Modified != nil {
		set["modified"] = *key.Modified
	}
	if listed {
		set["listed_at"] = at
		set["listed_by"] = ref
		unset["list_err"] = ""
		unset["list_err_at"] = ""
		unset["list_err_by"] = ""
	}
	onInsert := bson.M{
		"operation_id": op, "machine": machine, "scope_key": scopeKey,
		"path_key": key.PathKey, "parent_key": key.ParentKey, "name_key": key.NameKey,
	}
	_, err := cKeys.UpdateOne(ctx, filter, bson.M{"$set": set, "$unset": unset, "$setOnInsert": onInsert}, options.Update().SetUpsert(true))
	if mongo.IsDuplicateKeyError(err) {
		return nil
	}
	return err
}

func (r *regEntryRepository) markSubtreeGone(ctx context.Context, op uuid.UUID, machine, scopeKey, rootPathKey string, goneSet bson.M, at time.Time) error {
	cKeys, err := r.keys.RawCollection()
	if err != nil {
		return err
	}
	cVals, err := r.values.RawCollection()
	if err != nil {
		return err
	}
	prefix := "^" + regexp.QuoteMeta(rootPathKey+`\`)
	if _, err := cKeys.UpdateMany(ctx, bson.M{
		"operation_id": op, "machine": machine, "scope_key": scopeKey,
		"path_key":   bson.M{"$regex": prefix},
		"changed_at": bson.M{"$lt": at}, "gone_at": bson.M{"$exists": false},
	}, bson.M{"$set": goneSet}); err != nil {
		return err
	}
	_, err = cVals.UpdateMany(ctx, bson.M{
		"operation_id": op, "machine": machine, "scope_key": scopeKey,
		"$or": []bson.M{
			{"key_path_key": rootPathKey},
			{"key_path_key": bson.M{"$regex": prefix}},
		},
		"changed_at": bson.M{"$lt": at}, "gone_at": bson.M{"$exists": false},
	}, bson.M{"$set": goneSet})
	return err
}

func (r *regEntryRepository) GetKey(ctx context.Context, op uuid.UUID, machine, scopeKey, pathKey string) (*models.RegKeyEntry, error) {
	c, err := r.keys.RawCollection()
	if err != nil {
		return nil, err
	}
	var out models.RegKeyEntry
	err = c.FindOne(ctx, bson.M{"operation_id": op, "machine": machine, "scope_key": scopeKey, "path_key": pathKey}).Decode(&out)
	if IsNotFound(err) {
		return nil, nil
	}
	return &out, err
}

func (r *regEntryRepository) Keys(ctx context.Context, op uuid.UUID, machine, scopeKey, parentKey string, q RegKeyQuery) ([]models.RegKeyEntry, string, error) {
	c, err := r.keys.RawCollection()
	if err != nil {
		return nil, "", err
	}
	limit := clampPageLimit(q.First, 200, 500)
	filter := bson.M{"operation_id": op, "machine": machine, "scope_key": scopeKey, "parent_key": parentKey}
	if !q.ShowDeleted {
		filter["gone_at"] = bson.M{"$exists": false}
	}
	if q.Search != "" {
		filter["name_key"] = bson.M{"$regex": regexp.QuoteMeta(strings.ToLower(q.Search))}
	}
	if q.After != "" {
		if cur, ok := decodeRegCursor(q.After); ok {
			filter["$or"] = []bson.M{
				{"name_key": bson.M{"$gt": cur.Name}},
				{"name_key": cur.Name, "path_key": bson.M{"$gt": cur.Path}},
			}
		}
	}
	optsFind := options.Find().
		SetSort(bson.D{{Key: "name_key", Value: 1}, {Key: "path_key", Value: 1}}).
		SetLimit(limit + 1)
	cur, err := c.Find(ctx, filter, optsFind)
	if err != nil {
		return nil, "", err
	}
	defer cur.Close(ctx)
	var rows []models.RegKeyEntry
	if err := cur.All(ctx, &rows); err != nil {
		return nil, "", err
	}
	var next string
	if int64(len(rows)) > limit {
		rows = rows[:limit]
		last := rows[len(rows)-1]
		next = encodeRegCursor(regCursor{Name: last.NameKey, Path: last.PathKey})
	}
	return rows, next, nil
}

func (r *regEntryRepository) Values(ctx context.Context, op uuid.UUID, machine, scopeKey, keyPathKey string, q RegValueQuery) ([]models.RegValueEntry, string, error) {
	c, err := r.values.RawCollection()
	if err != nil {
		return nil, "", err
	}
	limit := clampPageLimit(q.First, 200, 500)
	filter := bson.M{"operation_id": op, "machine": machine, "scope_key": scopeKey, "key_path_key": keyPathKey}
	if !q.ShowDeleted {
		filter["gone_at"] = bson.M{"$exists": false}
	}
	if q.Search != "" {
		pat := regexp.QuoteMeta(strings.ToLower(q.Search))
		filter["$or"] = []bson.M{
			{"name_key": bson.M{"$regex": pat}},
			{"data_text": bson.M{"$regex": pat}},
		}
	}
	dir := 1
	if q.Desc {
		dir = -1
	}
	var sortSpec bson.D
	switch q.Sort {
	case "type":
		sortSpec = bson.D{{Key: "default_rank", Value: 1}, {Key: "type", Value: dir}, {Key: "name_key", Value: 1}}
	case "size":
		sortSpec = bson.D{{Key: "default_rank", Value: 1}, {Key: "size_key", Value: dir}, {Key: "name_key", Value: 1}}
	default:
		sortSpec = bson.D{{Key: "default_rank", Value: 1}, {Key: "name_key", Value: dir}}
	}
	skip := int64(0)
	if q.After != "" {
		if cur, ok := decodeRegCursor(q.After); ok {
			skip = cur.Offset
		}
	}
	cur, err := c.Find(ctx, filter, options.Find().SetSort(sortSpec).SetSkip(skip).SetLimit(limit+1))
	if err != nil {
		return nil, "", err
	}
	defer cur.Close(ctx)
	var rows []models.RegValueEntry
	if err := cur.All(ctx, &rows); err != nil {
		return nil, "", err
	}
	var next string
	if int64(len(rows)) > limit {
		rows = rows[:limit]
		next = encodeRegCursor(regCursor{Offset: skip + limit})
	}
	return rows, next, nil
}

func (r *regEntryRepository) Search(ctx context.Context, op uuid.UUID, machine, scopeKey, rootPathKey, pattern string, showDeleted bool, after string, first int64) ([]RegSearchHit, string, error) {
	cKeys, err := r.keys.RawCollection()
	if err != nil {
		return nil, "", err
	}
	cVals, err := r.values.RawCollection()
	if err != nil {
		return nil, "", err
	}
	limit := clampPageLimit(first, 100, 500)
	keyFilter := bson.M{"operation_id": op, "machine": machine, "name_key": bson.M{"$regex": pattern}}
	valFilter := bson.M{
		"operation_id": op, "machine": machine,
		"$or": []bson.M{
			{"name_key": bson.M{"$regex": pattern}},
			{"data_text": bson.M{"$regex": pattern}},
		},
	}
	if scopeKey != "" {
		keyFilter["scope_key"] = scopeKey
		valFilter["scope_key"] = scopeKey
	}
	if rootPathKey != "" {
		prefix := "^" + regexp.QuoteMeta(rootPathKey+`\`)
		keyFilter["$or"] = []bson.M{{"path_key": rootPathKey}, {"path_key": bson.M{"$regex": prefix}}}
		valFilter["key_path_key"] = bson.M{"$in": []string{rootPathKey}}
		// Use $and for key_path_key prefix when rootPathKey is given.
		delete(valFilter, "key_path_key")
		valFilter["$and"] = []bson.M{
			{"$or": []bson.M{{"key_path_key": rootPathKey}, {"key_path_key": bson.M{"$regex": prefix}}}},
		}
	}
	if !showDeleted {
		keyFilter["gone_at"] = bson.M{"$exists": false}
		valFilter["gone_at"] = bson.M{"$exists": false}
	}
	skip := int64(0)
	if after != "" {
		if cur, ok := decodeRegCursor(after); ok {
			skip = cur.Offset
		}
	}
	fetchLimit := skip + limit + 1
	var matchedKeys []models.RegKeyEntry
	curK, err := cKeys.Find(ctx, keyFilter, options.Find().SetSort(bson.D{{Key: "path_key", Value: 1}}).SetLimit(fetchLimit))
	if err != nil {
		return nil, "", err
	}
	if err := curK.All(ctx, &matchedKeys); err != nil {
		_ = curK.Close(ctx)
		return nil, "", err
	}
	_ = curK.Close(ctx)

	var matchedVals []models.RegValueEntry
	curV, err := cVals.Find(ctx, valFilter, options.Find().SetSort(bson.D{{Key: "key_path_key", Value: 1}, {Key: "name_key", Value: 1}}).SetLimit(fetchLimit))
	if err != nil {
		return nil, "", err
	}
	if err := curV.All(ctx, &matchedVals); err != nil {
		_ = curV.Close(ctx)
		return nil, "", err
	}
	_ = curV.Close(ctx)

	hits := make([]RegSearchHit, 0, len(matchedKeys)+len(matchedVals))
	for i := range matchedKeys {
		k := matchedKeys[i]
		hits = append(hits, RegSearchHit{Kind: "key", ScopeKey: k.ScopeKey, Key: &k})
	}
	for i := range matchedVals {
		v := matchedVals[i]
		hits = append(hits, RegSearchHit{Kind: "value", ScopeKey: v.ScopeKey, Value: &v})
	}
	sort.Slice(hits, func(i, j int) bool {
		pi, pj := hitSortKey(hits[i]), hitSortKey(hits[j])
		if pi != pj {
			return pi < pj
		}
		return hits[i].Kind < hits[j].Kind
	})
	if skip >= int64(len(hits)) {
		return nil, "", nil
	}
	hits = hits[skip:]
	var next string
	if int64(len(hits)) > limit {
		hits = hits[:limit]
		next = encodeRegCursor(regCursor{Offset: skip + limit})
	}
	return hits, next, nil
}

func hitSortKey(h RegSearchHit) string {
	if h.Key != nil {
		return h.ScopeKey + "\x00" + h.Key.PathKey
	}
	return h.ScopeKey + "\x00" + h.Value.KeyPathKey + "\x00" + h.Value.NameKey
}

func (r *regEntryRepository) DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error {
	for _, coll := range []database.Collection{r.keys, r.values, r.scopes, r.machines} {
		c, err := coll.RawCollection()
		if err != nil {
			return err
		}
		if _, err := c.DeleteMany(ctx, bson.M{"operation_id": operationID}); err != nil {
			return err
		}
	}
	return nil
}

type regCursor struct {
	Name   string `json:"n,omitempty"`
	Path   string `json:"p,omitempty"`
	Offset int64  `json:"o,omitempty"`
}

func encodeRegCursor(c regCursor) string {
	b, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(b)
}

func decodeRegCursor(s string) (regCursor, bool) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return regCursor{}, false
	}
	var c regCursor
	return c, json.Unmarshal(b, &c) == nil
}

func clampPageLimit(v, def, max int64) int64 {
	if v <= 0 {
		return def
	}
	if v > max {
		return max
	}
	return v
}

func ignoreBulkDuplicate(err error) error {
	var bwe mongo.BulkWriteException
	if errors.As(err, &bwe) {
		for _, we := range bwe.WriteErrors {
			if we.Code != 11000 {
				return err
			}
		}
		return nil
	}
	return err
}

func (r *regEntryRepository) DeleteTree(ctx context.Context, op uuid.UUID, machine, scopeKey, rootPathKey string) (int64, int64, error) {
	cKeys, err := r.keys.RawCollection()
	if err != nil {
		return 0, 0, err
	}
	cVals, err := r.values.RawCollection()
	if err != nil {
		return 0, 0, err
	}
	prefix := "^" + regexp.QuoteMeta(rootPathKey+`\`)
	keyRes, err := cKeys.DeleteMany(ctx, bson.M{
		"operation_id": op,
		"machine":      machine,
		"scope_key":    scopeKey,
		"$or": bson.A{
			bson.M{"path_key": rootPathKey},
			bson.M{"path_key": bson.M{"$regex": prefix}},
		},
	})
	if err != nil {
		return 0, 0, err
	}
	valRes, err := cVals.DeleteMany(ctx, bson.M{
		"operation_id": op,
		"machine":      machine,
		"scope_key":    scopeKey,
		"$or": bson.A{
			bson.M{"key_path_key": rootPathKey},
			bson.M{"key_path_key": bson.M{"$regex": prefix}},
		},
	})
	if err != nil {
		return keyRes.DeletedCount, 0, err
	}
	if scopeKey != "" && rootPathKey == "hkcu" {
		if cScopes, serr := r.scopes.RawCollection(); serr == nil {
			_, _ = cScopes.DeleteOne(ctx, bson.M{
				"operation_id": op,
				"machine":      machine,
				"scope_key":    scopeKey,
			})
		}
	}
	return keyRes.DeletedCount, valRes.DeletedCount, nil
}

// RegSizeKey returns a non-negative sort key for a value size.
func RegSizeKey(sz *int64) int64 {
	if sz == nil {
		return -1
	}
	return *sz
}
