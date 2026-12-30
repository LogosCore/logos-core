package repository

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/models"
	opts "github.com/qiniu/qmgo/options"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	fsEntryCollection           = "fs_entries"
	fsShareCredentialCollection = "fs_share_credentials"
)

// IFsEntryRepository keeps the file browser's snapshots (models.FsEntry;
// docs: contracts/file-browser.md). Every change takes a time, its task's
// end: an entry takes a change only newer than the one it holds.
type IFsEntryRepository interface {
	// Listing applies a folder's listing at at: the folder listed by ref,
	// its children the entries given (seen), and, when the listing is
	// whole, those it no longer has gone. False when the folder holds a
	// newer listing, and nothing changed.
	Listing(ctx context.Context, op uuid.UUID, machine string, folder models.FsEntry, children []models.FsEntry, whole bool, at time.Time, ref models.FsTaskRef) (bool, error)
	// ListingPiece applies a piece of a folder's listing at at: the folder
	// listed by ref, the entries given seen. A listing's pieces share its
	// at. False when the folder holds a newer listing, and nothing changed.
	ListingPiece(ctx context.Context, op uuid.UUID, machine string, folder models.FsEntry, children []models.FsEntry, at time.Time, ref models.FsTaskRef) (bool, error)
	// ListingWhole ends a whole listing of at: what the folder no longer
	// has, gone (unless a newer change holds it).
	ListingWhole(ctx context.Context, op uuid.UUID, machine string, folder models.FsEntry, at time.Time, ref models.FsTaskRef) error
	// ListingFailed records that ref could not read the folder at at, why.
	ListingFailed(ctx context.Context, op uuid.UUID, machine string, folder models.FsEntry, why string, at time.Time, ref models.FsTaskRef) error
	// Gone marks an entry, and what is under it, gone at at.
	Gone(ctx context.Context, op uuid.UUID, machine string, e models.FsEntry, how string, at time.Time, ref models.FsTaskRef) error
	// Transfer records a file a task moved: the entry seen (a file of its
	// size), and the transfer in its downloaded or uploaded.
	// Transfer records t in the entry's list (models.FsDownloaded,
	// FsUploaded, FsStreamed).
	Transfer(ctx context.Context, op uuid.UUID, machine string, e models.FsEntry, list string, t models.FsTransfer, ref models.FsTaskRef) error
	// Ensure makes the entries on the way to one (its parents), as folders,
	// where there are none.
	Ensure(ctx context.Context, op uuid.UUID, machine string, entries []models.FsEntry) error
	// Volumes records the machine's volumes as a task listed them at at:
	// each entry given (a drive's root, a mount point; its Volume set) a
	// folder that holds its volume, and a volume listed before that this
	// list no longer has, gone from its entry. The paths whose volume went.
	// A list older than the machine's newest changes nothing: it would
	// bring back a volume the newer one no longer had.
	Volumes(ctx context.Context, op uuid.UUID, machine string, volumes []models.FsEntry, at time.Time) ([]string, error)

	Get(ctx context.Context, op uuid.UUID, machine, pathKey string) (*models.FsEntry, error)
	// Children are a folder's entries, a page at a time (FsPage).
	Children(ctx context.Context, op uuid.UUID, machine, parentKey string, q FsQuery) ([]models.FsEntry, string, error)
	// Search is the machine's entries whose names match pattern (a
	// regular expression over the lowercase name), by path, a page at a time.
	Search(ctx context.Context, op uuid.UUID, machine string, pattern string, showDeleted bool, after string, first int64) ([]models.FsEntry, string, error)
	// Downloaded are the machine's entries that hold at least one downloaded
	// transfer (including entries later marked gone), ordered by path_key.
	Downloaded(ctx context.Context, op uuid.UUID, machine string) ([]models.FsEntry, error)
	// DownloadedForMachineTree returns downloaded entries for machine and all
	// its machine-scoped SMB snapshots ("<machine>/smb:*").
	DownloadedForMachineTree(ctx context.Context, op uuid.UUID, machine string) ([]models.FsEntry, error)
	// DownloadedInOperation are all entries across the operation that hold at
	// least one downloaded transfer, ordered by machine and path_key.
	DownloadedInOperation(ctx context.Context, op uuid.UUID) ([]models.FsEntry, error)
	// WalkFiles streams file entries (type == "file") of a machine snapshot in
	// path_key order, optionally restricted to entries under pathPrefix (a
	// cleaned path_key prefix ending with its separator, or "" for the whole
	// snapshot). When includeDeleted is false, entries with gone_at are skipped.
	WalkFiles(ctx context.Context, op uuid.UUID, machine, pathPrefix string, includeDeleted bool, fn func(models.FsEntry) error) error
	// NetworkHosts are the machine's SMB hosts ("<machine>/smb:<host>" snapshots
	// and share credential bindings, stripped to "<host>"), sorted alphabetically.
	NetworkHosts(ctx context.Context, op uuid.UUID, machine string) ([]string, error)
	// ShareCredentials are the machine's SMB host/share credential bindings,
	// sorted by path_key.
	ShareCredentials(ctx context.Context, op uuid.UUID, machine string) ([]models.FsShareCredential, error)
	// SetShareCredential upserts the credential binding for a machine's SMB
	// host ("\\host") or share ("\\host\share"); nil clears it to session identity.
	SetShareCredential(ctx context.Context, op uuid.UUID, machine, pathKey, path string, credentialID *uuid.UUID, at time.Time) error
	// SetShareCredentialIfUnset records a default credential for pathKey only
	// when no binding exists yet (preserving explicit operator choices).
	SetShareCredentialIfUnset(ctx context.Context, op uuid.UUID, machine, pathKey, path string, credentialID uuid.UUID, at time.Time) error
	// DeleteTree hard-deletes root and all descendants under it in machine's
	// snapshot, returning the number of deleted entries and any kept downloaded
	// file IDs they referenced. When clearShareCreds is true, matching SMB
	// host/share credential bindings under root on baseMachine are removed too.
	DeleteTree(ctx context.Context, op uuid.UUID, machine, baseMachine string, root models.FsEntry, clearShareCreds bool) (int64, []uuid.UUID, error)
	// RemoveDownloadedFiles pulls deleted file IDs out of fs_entries' downloaded lists.
	RemoveDownloadedFiles(ctx context.Context, op uuid.UUID, fileIDs []uuid.UUID) error
	DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error
}

// FsQuery is how a folder's entries are asked for.
type FsQuery struct {
	// Sort: "name" (default), "size" or "modified"; Desc reverses it.
	// Folders come first either way.
	Sort string
	Desc bool
	// Search keeps the entries whose names hold it, any case.
	Search      string
	ShowDeleted bool
	// FoldersOnly: the folders (the tree).
	FoldersOnly bool
	After       string
	First       int64
}

type fsEntryRepository struct {
	coll       database.Collection
	shareCreds database.Collection
}

func NewFsEntryRepository(db database.Database) IFsEntryRepository {
	db.EnsureIndexes(context.Background(), fsEntryCollection, []opts.IndexModel{
		{Key: []string{"operation_id", "machine", "path_key"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		{Key: []string{"operation_id", "machine", "parent_key", "dir_rank", "name_key", "path_key"}},
		{Key: []string{"operation_id", "machine", "parent_key", "dir_rank", "size_key", "path_key"}},
		{Key: []string{"operation_id", "machine", "parent_key", "dir_rank", "mod_key", "path_key"}},
		{Key: []string{"operation_id", "machine", "parent_key", "changed_at"}},
		{
			Key:          []string{"operation_id", "machine", "path_key"},
			IndexOptions: new(options.IndexOptions).SetName("downloaded_entries").SetPartialFilterExpression(bson.M{"downloaded.0": bson.M{"$exists": true}}),
		},
	})
	shareCreds := db.Collection(fsShareCredentialCollection)
	if raw, err := shareCreds.RawCollection(); err == nil {
		// Drop the previous operation-wide index if upgrading from an older dev DB.
		_, _ = raw.Indexes().DropOne(context.Background(), "operation_id_1_path_key_1")
	}
	db.EnsureIndexes(context.Background(), fsShareCredentialCollection, []opts.IndexModel{
		{
			Key:          []string{"operation_id", "machine", "path_key"},
			IndexOptions: new(options.IndexOptions).SetName("machine_share_credential").SetUnique(true),
		},
	})
	return &fsEntryRepository{
		coll:       db.Collection(fsEntryCollection),
		shareCreds: shareCreds,
	}
}

// identity is what an entry is, set when it is made.
func identity(op uuid.UUID, machine string, e models.FsEntry) bson.M {
	return withKeys(keysOf(op, machine, e), spelling(e))
}

// keysOf is what finds an entry: on Windows its keys are lowercase, so one
// entry holds a path however its case is written.
func keysOf(op uuid.UUID, machine string, e models.FsEntry) bson.M {
	return bson.M{"operation_id": op, "machine": machine, "path_key": e.PathKey, "parent_key": e.ParentKey,
		"name_key": e.NameKey, "sep": e.Sep}
}

// spelling is how an entry is written: the case its host gives it, which a
// file renamed by case alone changes (README to readme, on Windows) while
// its keys stay.
func spelling(e models.FsEntry) bson.M {
	return bson.M{"path": e.Path, "parent": e.Parent, "name": e.Name}
}

// olderThan matches an entry holding no change newer than at.
func olderThan(at time.Time) bson.M {
	return bson.M{"$or": bson.A{bson.M{"changed_at": bson.M{"$lt": at}}, bson.M{"changed_at": bson.M{"$exists": false}}}}
}

// described is what a listing entry says of a path.
func described(e models.FsEntry) bson.M {
	size, mod := int64(-1), int64(math.MinInt64)
	if e.Size != nil {
		size = *e.Size
	}
	if e.Modified != nil {
		mod = *e.Modified
	}
	rank := 1
	if e.Type == "dir" {
		rank = 0
	}
	return bson.M{"type": e.Type, "dir_rank": rank, "size": e.Size, "modified": e.Modified, "mode": e.Mode, "owner": e.Owner,
		"group": e.Group, "target": e.Target, "hidden": e.Hidden, "size_key": size, "mod_key": mod, "known": true}
}

func (r *fsEntryRepository) raw() (*mongo.Collection, error) { return r.coll.RawCollection() }

func (r *fsEntryRepository) Listing(ctx context.Context, op uuid.UUID, machine string, folder models.FsEntry, children []models.FsEntry, whole bool, at time.Time, ref models.FsTaskRef) (bool, error) {
	applied, err := r.ListingPiece(ctx, op, machine, folder, children, at, ref)
	if err != nil || !applied || !whole {
		return applied, err
	}
	return true, r.ListingWhole(ctx, op, machine, folder, at, ref)
}

func (r *fsEntryRepository) ListingPiece(ctx context.Context, op uuid.UUID, machine string, folder models.FsEntry, children []models.FsEntry, at time.Time, ref models.FsTaskRef) (bool, error) {
	c, err := r.raw()
	if err != nil {
		return false, err
	}
	// The folder, unless a newer listing holds it (this one's earlier
	// pieces hold it at the same at). A listing clears a failed one.
	folderSet := bson.M{"type": "dir", "dir_rank": 0, "known": true, "listed_at": at, "listed_by": ref, "seen_at": at, "seen_by": ref}
	_, err = c.UpdateOne(ctx, bson.M{"operation_id": op, "machine": machine, "path_key": folder.PathKey,
		"$or": bson.A{bson.M{"listed_at": bson.M{"$lte": at}}, bson.M{"listed_at": bson.M{"$exists": false}}}},
		bson.M{"$set": folderSet, "$unset": bson.M{"gone_at": "", "gone_by": "", "gone_how": "", "list_err": "", "list_err_at": "", "list_err_by": ""},
			"$setOnInsert": withKeys(identity(op, machine, folder), bson.M{"size_key": int64(-1), "mod_key": int64(math.MinInt64), "changed_at": at})},
		options.Update().SetUpsert(true))
	if mongo.IsDuplicateKeyError(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("the listed folder: %w", err)
	}

	// Its children: seen at at, unless a newer change holds them.
	for start := 0; start < len(children); start += 1000 {
		var models_ []mongo.WriteModel
		for _, e := range children[start:min(start+1000, len(children))] {
			filter := withKeys(bson.M{"operation_id": op, "machine": machine, "path_key": e.PathKey}, olderThan(at))
			// Spelled as the folder's read gives it (a name in a directory is
			// as the host writes it), its keys set once.
			set := withKeys(withKeys(described(e), spelling(e)), bson.M{"changed_at": at, "seen_at": at, "seen_by": ref})
			models_ = append(models_, mongo.NewUpdateOneModel().SetFilter(filter).SetUpsert(true).SetUpdate(bson.M{
				"$set": set, "$unset": bson.M{"gone_at": "", "gone_by": "", "gone_how": ""},
				"$setOnInsert": keysOf(op, machine, e),
			}))
		}
		if _, err := c.BulkWrite(ctx, models_, options.BulkWrite().SetOrdered(false)); err != nil && !onlyDuplicates(err) {
			return false, fmt.Errorf("the listed entries: %w", err)
		}
	}
	return true, nil
}

func (r *fsEntryRepository) ListingWhole(ctx context.Context, op uuid.UUID, machine string, folder models.FsEntry, at time.Time, ref models.FsTaskRef) error {
	c, err := r.raw()
	if err != nil {
		return err
	}
	// What it no longer has: gone, unless a newer change holds it. Only a
	// whole listing says so: one cut short says nothing of what it lacks.
	_, err = c.UpdateMany(ctx, bson.M{"operation_id": op, "machine": machine, "parent_key": folder.PathKey,
		"changed_at": bson.M{"$lt": at}, "gone_at": bson.M{"$exists": false}},
		bson.M{"$set": bson.M{"gone_at": at, "gone_by": ref, "gone_how": models.FsGoneNotListed, "changed_at": at}})
	if err != nil {
		return fmt.Errorf("the entries no longer listed: %w", err)
	}
	return nil
}

func (r *fsEntryRepository) ListingFailed(ctx context.Context, op uuid.UUID, machine string, folder models.FsEntry, why string, at time.Time, ref models.FsTaskRef) error {
	c, err := r.raw()
	if err != nil {
		return err
	}
	// The folder is there (it was named, and refused): unless a newer
	// failure or listing holds it.
	_, err = c.UpdateOne(ctx, bson.M{"operation_id": op, "machine": machine, "path_key": folder.PathKey,
		"$and": bson.A{
			bson.M{"$or": bson.A{bson.M{"list_err_at": bson.M{"$lt": at}}, bson.M{"list_err_at": bson.M{"$exists": false}}}},
			bson.M{"$or": bson.A{bson.M{"listed_at": bson.M{"$lt": at}}, bson.M{"listed_at": bson.M{"$exists": false}}}},
		}},
		bson.M{"$set": bson.M{"type": "dir", "dir_rank": 0, "known": true, "list_err": why, "list_err_at": at, "list_err_by": ref, "seen_at": at, "seen_by": ref},
			"$unset":       bson.M{"gone_at": "", "gone_by": "", "gone_how": ""},
			"$setOnInsert": withKeys(identity(op, machine, folder), bson.M{"size_key": int64(-1), "mod_key": int64(math.MinInt64), "changed_at": at})},
		options.Update().SetUpsert(true))
	if err != nil && !mongo.IsDuplicateKeyError(err) {
		return fmt.Errorf("the folder not read: %w", err)
	}
	return nil
}

// onlyDuplicates: a bulk write's errors are all duplicate keys (an upsert
// whose entry holds a newer change: nothing to do).
func onlyDuplicates(err error) bool {
	var bwe mongo.BulkWriteException
	if !errors.As(err, &bwe) || bwe.WriteConcernError != nil {
		return false
	}
	for _, we := range bwe.WriteErrors {
		if we.Code != 11000 {
			return false
		}
	}
	return true
}

func withKeys(a, b bson.M) bson.M {
	out := bson.M{}
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}

func (r *fsEntryRepository) Gone(ctx context.Context, op uuid.UUID, machine string, e models.FsEntry, how string, at time.Time, ref models.FsTaskRef) error {
	c, err := r.raw()
	if err != nil {
		return err
	}
	set := bson.M{"gone_at": at, "gone_by": ref, "gone_how": how, "changed_at": at}
	_, err = c.UpdateOne(ctx, withKeys(bson.M{"operation_id": op, "machine": machine, "path_key": e.PathKey}, olderThan(at)),
		bson.M{"$set": set, "$setOnInsert": withKeys(identity(op, machine, e),
			bson.M{"type": "other", "dir_rank": 1, "size_key": int64(-1), "mod_key": int64(math.MinInt64)})},
		options.Update().SetUpsert(true))
	if err != nil && !mongo.IsDuplicateKeyError(err) {
		return err
	}
	// What is under it: the paths that start with it and a separator (a
	// root ends with one already).
	under := e.PathKey
	if !strings.HasSuffix(under, e.Sep) {
		under += e.Sep
	}
	prefix := "^" + regexp.QuoteMeta(under)
	_, err = c.UpdateMany(ctx, bson.M{"operation_id": op, "machine": machine, "path_key": bson.M{"$regex": prefix},
		"gone_at": bson.M{"$exists": false}, "changed_at": bson.M{"$lt": at}}, bson.M{"$set": set})
	return err
}

func (r *fsEntryRepository) Transfer(ctx context.Context, op uuid.UUID, machine string, e models.FsEntry, list string, t models.FsTransfer, ref models.FsTaskRef) error {
	switch list {
	case models.FsDownloaded, models.FsUploaded, models.FsStreamed:
	default:
		return fmt.Errorf("no transfer list %q", list)
	}
	c, err := r.raw()
	if err != nil {
		return err
	}
	size := t.Size
	e.Type, e.Size = "file", &size
	set := withKeys(described(e), bson.M{"changed_at": t.At, "seen_at": t.At, "seen_by": ref})
	delete(set, "modified")
	delete(set, "mod_key")
	delete(set, "mode")
	delete(set, "owner")
	delete(set, "group")
	delete(set, "hidden")
	_, err = c.UpdateOne(ctx, withKeys(bson.M{"operation_id": op, "machine": machine, "path_key": e.PathKey}, olderThan(t.At)),
		bson.M{"$set": set, "$unset": bson.M{"gone_at": "", "gone_by": "", "gone_how": ""},
			"$setOnInsert": withKeys(identity(op, machine, e), bson.M{"mod_key": int64(math.MinInt64)})},
		options.Update().SetUpsert(true))
	if err != nil && !mongo.IsDuplicateKeyError(err) {
		return err
	}
	_, err = c.UpdateOne(ctx, bson.M{"operation_id": op, "machine": machine, "path_key": e.PathKey},
		bson.M{"$push": bson.M{list: t}})
	return err
}

func (r *fsEntryRepository) Ensure(ctx context.Context, op uuid.UUID, machine string, entries []models.FsEntry) error {
	if len(entries) == 0 {
		return nil
	}
	c, err := r.raw()
	if err != nil {
		return err
	}
	var models_ []mongo.WriteModel
	for _, e := range entries {
		models_ = append(models_, mongo.NewUpdateOneModel().SetUpsert(true).
			SetFilter(bson.M{"operation_id": op, "machine": machine, "path_key": e.PathKey}).
			SetUpdate(bson.M{"$setOnInsert": withKeys(identity(op, machine, e), bson.M{"type": "dir", "dir_rank": 0,
				"size_key": int64(-1), "mod_key": int64(math.MinInt64), "changed_at": time.Time{}})}))
	}
	_, err = c.BulkWrite(ctx, models_, options.BulkWrite().SetOrdered(false))
	if err != nil && !onlyDuplicates(err) {
		return err
	}
	return nil
}

func (r *fsEntryRepository) Volumes(ctx context.Context, op uuid.UUID, machine string, volumes []models.FsEntry, at time.Time) ([]string, error) {
	c, err := r.raw()
	if err != nil {
		return nil, err
	}
	newer, err := c.CountDocuments(ctx, bson.M{"operation_id": op, "machine": machine, "volume.seen_at": bson.M{"$gt": at}},
		options.Count().SetLimit(1))
	if err != nil || newer > 0 {
		return nil, err
	}
	keys := make(bson.A, 0, len(volumes))
	var models_ []mongo.WriteModel
	for _, e := range volumes {
		keys = append(keys, e.PathKey)
		// A volume's path is a folder. Its listing's times stay: holding a
		// volume says nothing of what is in it.
		models_ = append(models_, mongo.NewUpdateOneModel().SetUpsert(true).
			SetFilter(bson.M{"operation_id": op, "machine": machine, "path_key": e.PathKey,
				"$or": bson.A{bson.M{"volume.seen_at": bson.M{"$lte": at}}, bson.M{"volume": bson.M{"$exists": false}}}}).
			SetUpdate(bson.M{"$set": bson.M{"type": "dir", "dir_rank": 0, "known": true, "volume": e.Volume},
				"$setOnInsert": withKeys(identity(op, machine, e), bson.M{"size_key": int64(-1), "mod_key": int64(math.MinInt64),
					"changed_at": time.Time{}})}))
	}
	if len(models_) > 0 {
		// A duplicate key: the entry holds a volume listed later.
		if _, err := c.BulkWrite(ctx, models_, options.BulkWrite().SetOrdered(false)); err != nil && !onlyDuplicates(err) {
			return nil, fmt.Errorf("the volumes: %w", err)
		}
	}
	// The ones no longer listed: a machine has few volumes, so they are
	// read first, to say which went.
	gone := bson.M{"operation_id": op, "machine": machine, "volume.seen_at": bson.M{"$lt": at}, "path_key": bson.M{"$nin": keys}}
	var went []models.FsEntry
	if err := r.coll.Find(ctx, gone).Select(bson.M{"path": 1}).All(&went); err != nil {
		return nil, fmt.Errorf("the volumes no longer listed: %w", err)
	}
	if len(went) == 0 {
		return nil, nil
	}
	if _, err := c.UpdateMany(ctx, gone, bson.M{"$unset": bson.M{"volume": ""}}); err != nil {
		return nil, fmt.Errorf("the volumes no longer listed: %w", err)
	}
	paths := make([]string, 0, len(went))
	for _, e := range went {
		paths = append(paths, e.Path)
	}
	return paths, nil
}

func (r *fsEntryRepository) Get(ctx context.Context, op uuid.UUID, machine, pathKey string) (*models.FsEntry, error) {
	var e models.FsEntry
	if err := r.coll.Find(ctx, bson.M{"operation_id": op, "machine": machine, "path_key": pathKey}).One(&e); err != nil {
		return nil, err
	}
	return &e, nil
}

// fsCursor is where a page ends: the last entry's sort keys.
type fsCursor struct {
	Rank int    `json:"r"`
	Name string `json:"n,omitempty"`
	Num  int64  `json:"k,omitempty"`
	Path string `json:"p"`
}

func encodeFsCursor(c fsCursor) string {
	b, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(b)
}

func decodeFsCursor(s string) (*fsCursor, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	var c fsCursor
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *fsEntryRepository) Children(ctx context.Context, op uuid.UUID, machine, parentKey string, q FsQuery) ([]models.FsEntry, string, error) {
	filter := bson.M{"operation_id": op, "machine": machine, "parent_key": parentKey}
	if !q.ShowDeleted {
		filter["gone_at"] = bson.M{"$exists": false}
	}
	if q.Search != "" {
		filter["name_key"] = bson.M{"$regex": regexp.QuoteMeta(strings.ToLower(q.Search))}
	}
	if q.FoldersOnly {
		filter["dir_rank"] = 0
	}
	field := map[string]string{"size": "size_key", "modified": "mod_key"}[q.Sort]
	if field == "" {
		field = "name_key"
	}
	dir, op2 := 1, "$gt"
	if q.Desc {
		dir, op2 = -1, "$lt"
	}
	if q.After != "" {
		c, err := decodeFsCursor(q.After)
		if err != nil {
			return nil, "", fmt.Errorf("a bad cursor")
		}
		var k any = c.Name
		if field != "name_key" {
			k = c.Num
		}
		filter["$or"] = bson.A{
			bson.M{"dir_rank": bson.M{"$gt": c.Rank}},
			bson.M{"dir_rank": c.Rank, field: bson.M{op2: k}},
			bson.M{"dir_rank": c.Rank, field: k, "path_key": bson.M{op2: c.Path}},
		}
	}
	first := q.First
	if first <= 0 || first > 500 {
		first = 200
	}
	var out []models.FsEntry
	sortKeys := []string{"dir_rank", sign(dir) + field, sign(dir) + "path_key"}
	if err := r.coll.Find(ctx, filter).Sort(sortKeys...).Limit(first + 1).All(&out); err != nil {
		return nil, "", err
	}
	next := ""
	if int64(len(out)) > first {
		out = out[:first]
		last := out[len(out)-1]
		c := fsCursor{Rank: last.DirRank, Path: last.PathKey}
		switch field {
		case "size_key":
			c.Num = last.SizeKey
		case "mod_key":
			c.Num = last.ModKey
		default:
			c.Name = last.NameKey
		}
		next = encodeFsCursor(c)
	}
	return out, next, nil
}

func sign(dir int) string {
	if dir < 0 {
		return "-"
	}
	return ""
}

func (r *fsEntryRepository) Search(ctx context.Context, op uuid.UUID, machine string, pattern string, showDeleted bool, after string, first int64) ([]models.FsEntry, string, error) {
	filter := bson.M{"operation_id": op, "machine": machine, "name_key": bson.M{"$regex": pattern}}
	if !showDeleted {
		filter["gone_at"] = bson.M{"$exists": false}
	}
	if after != "" {
		c, err := decodeFsCursor(after)
		if err != nil {
			return nil, "", fmt.Errorf("a bad cursor")
		}
		filter["path_key"] = bson.M{"$gt": c.Path}
	}
	if first <= 0 || first > 500 {
		first = 200
	}
	var out []models.FsEntry
	if err := r.coll.Find(ctx, filter).Sort("path_key").Limit(first + 1).All(&out); err != nil {
		return nil, "", err
	}
	next := ""
	if int64(len(out)) > first {
		out = out[:first]
		next = encodeFsCursor(fsCursor{Path: out[len(out)-1].PathKey})
	}
	return out, next, nil
}

func (r *fsEntryRepository) Downloaded(ctx context.Context, op uuid.UUID, machine string) ([]models.FsEntry, error) {
	var out []models.FsEntry
	err := r.coll.Find(ctx, bson.M{
		"operation_id": op,
		"machine":      machine,
		"downloaded.0": bson.M{"$exists": true},
	}).Sort("path_key").All(&out)
	return out, err
}

func (r *fsEntryRepository) DownloadedForMachineTree(ctx context.Context, op uuid.UUID, machine string) ([]models.FsEntry, error) {
	var out []models.FsEntry
	prefix := "^" + regexp.QuoteMeta(machine+"/smb:")
	err := r.coll.Find(ctx, bson.M{
		"operation_id": op,
		"downloaded.0": bson.M{"$exists": true},
		"$or": bson.A{
			bson.M{"machine": machine},
			bson.M{"machine": bson.M{"$regex": prefix}},
		},
	}).Sort("machine", "path_key").All(&out)
	return out, err
}

func (r *fsEntryRepository) DownloadedInOperation(ctx context.Context, op uuid.UUID) ([]models.FsEntry, error) {
	var out []models.FsEntry
	err := r.coll.Find(ctx, bson.M{
		"operation_id": op,
		"downloaded.0": bson.M{"$exists": true},
	}).Sort("machine", "path_key").All(&out)
	return out, err
}

func (r *fsEntryRepository) WalkFiles(ctx context.Context, op uuid.UUID, machine, pathPrefix string, includeDeleted bool, fn func(models.FsEntry) error) error {
	c, err := r.raw()
	if err != nil {
		return err
	}
	filter := bson.M{
		"operation_id": op,
		"machine":      machine,
		"type":         "file",
	}
	if pathPrefix != "" {
		filter["path_key"] = bson.M{"$regex": "^" + regexp.QuoteMeta(pathPrefix)}
	}
	if !includeDeleted {
		filter["gone_at"] = bson.M{"$exists": false}
	}
	findOpts := options.Find().
		SetSort(bson.D{{Key: "path_key", Value: 1}}).
		SetProjection(bson.M{"path": 1, "size": 1, "modified": 1, "sep": 1, "type": 1})
	cur, err := c.Find(ctx, filter, findOpts)
	if err != nil {
		return err
	}
	defer func() { _ = cur.Close(ctx) }()
	for cur.Next(ctx) {
		var e models.FsEntry
		if err := cur.Decode(&e); err != nil {
			return err
		}
		if err := fn(e); err != nil {
			return err
		}
	}
	return cur.Err()
}

func (r *fsEntryRepository) NetworkHosts(ctx context.Context, op uuid.UUID, machine string) ([]string, error) {
	prefix := machine + "/smb:"
	var raw []string
	err := r.coll.Find(ctx, bson.M{
		"operation_id": op,
		"machine":      bson.M{"$regex": "^" + regexp.QuoteMeta(prefix)},
	}).Distinct("machine", &raw)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(raw))
	out := make([]string, 0, len(raw))
	for _, m := range raw {
		if h := strings.TrimPrefix(m, prefix); h != "" && h != m && !seen[h] {
			seen[h] = true
			out = append(out, h)
		}
	}
	if creds, err := r.ShareCredentials(ctx, op, machine); err == nil {
		for _, c := range creds {
			rest := strings.TrimPrefix(c.PathKey, `\\`)
			host, _, _ := strings.Cut(rest, `\`)
			if host != "" && !seen[host] {
				seen[host] = true
				out = append(out, host)
			}
		}
	}
	// Distinct order is unspecified in MongoDB: sort deterministically.
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out, nil
}

func (r *fsEntryRepository) ShareCredentials(ctx context.Context, op uuid.UUID, machine string) ([]models.FsShareCredential, error) {
	var out []models.FsShareCredential
	err := r.shareCreds.Find(ctx, bson.M{"operation_id": op, "machine": machine}).Sort("path_key").All(&out)
	return out, err
}

func (r *fsEntryRepository) SetShareCredential(ctx context.Context, op uuid.UUID, machine, pathKey, path string, credentialID *uuid.UUID, at time.Time) error {
	c, err := r.shareCreds.RawCollection()
	if err != nil {
		return err
	}
	set := bson.M{
		"operation_id": op,
		"machine":      machine,
		"path_key":     pathKey,
		"path":         path,
		"updated_at":   at,
	}
	update := bson.M{"$set": set}
	if credentialID != nil {
		set["credential_id"] = *credentialID
	} else {
		update["$unset"] = bson.M{"credential_id": ""}
	}
	_, err = c.UpdateOne(ctx, bson.M{"operation_id": op, "machine": machine, "path_key": pathKey}, update, options.Update().SetUpsert(true))
	return err
}

func (r *fsEntryRepository) SetShareCredentialIfUnset(ctx context.Context, op uuid.UUID, machine, pathKey, path string, credentialID uuid.UUID, at time.Time) error {
	c, err := r.shareCreds.RawCollection()
	if err != nil {
		return err
	}
	_, err = c.UpdateOne(ctx, bson.M{"operation_id": op, "machine": machine, "path_key": pathKey}, bson.M{
		"$setOnInsert": bson.M{
			"operation_id":  op,
			"machine":       machine,
			"path_key":      pathKey,
			"path":          path,
			"credential_id": credentialID,
			"updated_at":    at,
		},
	}, options.Update().SetUpsert(true))
	if mongo.IsDuplicateKeyError(err) {
		return nil
	}
	return err
}

func (r *fsEntryRepository) DeleteTree(ctx context.Context, op uuid.UUID, machine, baseMachine string, root models.FsEntry, clearShareCreds bool) (int64, []uuid.UUID, error) {
	c, err := r.raw()
	if err != nil {
		return 0, nil, err
	}
	under := root.PathKey
	if !strings.HasSuffix(under, root.Sep) {
		under += root.Sep
	}
	prefix := "^" + regexp.QuoteMeta(under)
	treeMatch := bson.M{
		"operation_id": op,
		"machine":      machine,
		"$or": bson.A{
			bson.M{"path_key": root.PathKey},
			bson.M{"path_key": bson.M{"$regex": prefix}},
		},
	}

	dlFilter := bson.M{
		"operation_id": op,
		"machine":      machine,
		"downloaded.0": bson.M{"$exists": true},
		"$or": bson.A{
			bson.M{"path_key": root.PathKey},
			bson.M{"path_key": bson.M{"$regex": prefix}},
		},
	}
	var withDownloads []models.FsEntry
	if err := r.coll.Find(ctx, dlFilter).Select(bson.M{"downloaded": 1}).All(&withDownloads); err != nil {
		return 0, nil, err
	}
	seenFiles := make(map[uuid.UUID]struct{})
	var fileIDs []uuid.UUID
	for _, e := range withDownloads {
		for _, dl := range e.Downloaded {
			if dl.FileID != nil && *dl.FileID != uuid.Nil {
				if _, exists := seenFiles[*dl.FileID]; !exists {
					seenFiles[*dl.FileID] = struct{}{}
					fileIDs = append(fileIDs, *dl.FileID)
				}
			}
		}
	}

	res, err := c.DeleteMany(ctx, treeMatch)
	if err != nil {
		return 0, nil, err
	}
	if clearShareCreds && baseMachine != "" {
		sc, err := r.shareCreds.RawCollection()
		if err != nil {
			return res.DeletedCount, fileIDs, err
		}
		_, _ = sc.DeleteMany(ctx, bson.M{
			"operation_id": op,
			"machine":      baseMachine,
			"$or": bson.A{
				bson.M{"path_key": root.PathKey},
				bson.M{"path_key": bson.M{"$regex": prefix}},
			},
		})
	}
	return res.DeletedCount, fileIDs, nil
}

func (r *fsEntryRepository) RemoveDownloadedFiles(ctx context.Context, op uuid.UUID, fileIDs []uuid.UUID) error {
	if len(fileIDs) == 0 {
		return nil
	}
	c, err := r.raw()
	if err != nil {
		return err
	}
	_, err = c.UpdateMany(ctx,
		bson.M{"operation_id": op, "downloaded.file_id": bson.M{"$in": fileIDs}},
		bson.M{"$pull": bson.M{"downloaded": bson.M{"file_id": bson.M{"$in": fileIDs}}}},
	)
	return err
}

func (r *fsEntryRepository) DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error {
	if _, err := r.shareCreds.RemoveAll(ctx, bson.M{"operation_id": operationID}); err != nil {
		return err
	}
	_, err := r.coll.RemoveAll(ctx, bson.M{"operation_id": operationID})
	return err
}
