package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/qiniu/qmgo"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// IMinionTaskProcessingRepository is what the task processing service reads
// and writes of tasks in PREPROCESSING or POSTPROCESSING.
type IMinionTaskProcessingRepository interface {
	ProcessDue(ctx context.Context, now time.Time, limit int64) ([]uuid.UUID, error)
	ClaimProcess(ctx context.Context, taskID uuid.UUID, by string, now, until time.Time) (*models.MinionTask, error)
	ReleaseProcess(ctx context.Context, taskID uuid.UUID, by string) error
	UpdateProcess(ctx context.Context, taskID uuid.UUID, set map[string]any, unset []string) (*models.MinionTask, error)
	FinishPreprocess(ctx context.Context, taskID uuid.UUID, op int, wire []byte, upload *models.MinionTaskUpload,
		credentialIDs []uuid.UUID, wireArgs models.JSONMap, ctxBytes []byte, at time.Time) (*models.MinionTask, error)
	SetCommandCtlUploadedFile(ctx context.Context, taskID, fileID uuid.UUID) (*uuid.UUID, error)
	FinishCommandCtlPrepare(ctx context.Context, taskID uuid.UUID, payload []byte, upload *models.MinionTaskUpload) (*models.MinionTask, error)
	FinishPostprocess(ctx context.Context, taskID uuid.UUID, res PostprocessApply) (*models.MinionTask, error)
	EndProcess(ctx context.Context, taskID uuid.UUID, state string, ok *bool, errMsg string, at time.Time) (*models.MinionTask, error)
}

// PostprocessApply is the final result produced by factory.postprocess.
type PostprocessApply struct {
	OK        bool
	Err       string
	Exit      *int64
	ClearExit bool
	// ReplaceOut/ReplaceData control whether the task's parts' output or data
	// are replaced (with Out/Data, which may be empty to clear them).
	ReplaceOut  bool
	Out         []byte
	OutCut      bool
	ReplaceData bool
	Data        []byte
	DataCut     bool
	Problem     string
	At          time.Time
}

func (r *minionTaskRepository) ProcessDue(ctx context.Context, now time.Time, limit int64) ([]uuid.UUID, error) {
	filter := bson.M{
		"state": bson.M{"$in": bson.A{models.MinionTaskPreprocessing, models.MinionTaskPostprocessing}},
		"$or": bson.A{
			bson.M{"processing.wake_at": bson.M{"$exists": false}},
			bson.M{"processing.wake_at": bson.M{"$lte": now}},
		},
	}
	var rows []struct {
		TaskID uuid.UUID `bson:"task_id"`
	}
	q := r.tasks.Find(ctx, filter).Select(bson.M{"task_id": 1})
	if limit > 0 {
		q = q.Limit(limit)
	}
	if err := q.All(&rows); err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.TaskID
	}
	return ids, nil
}

func (r *minionTaskRepository) ClaimProcess(ctx context.Context, taskID uuid.UUID, by string, now, until time.Time) (*models.MinionTask, error) {
	filter := bson.M{
		"task_id": taskID,
		"state":   bson.M{"$in": bson.A{models.MinionTaskPreprocessing, models.MinionTaskPostprocessing}},
		"$or": bson.A{
			bson.M{"processing.lease_until": bson.M{"$exists": false}},
			bson.M{"processing.lease_until": bson.M{"$lte": now}},
			bson.M{"processing.lease_by": by},
		},
	}
	var after models.MinionTask
	err := r.tasks.Find(ctx, filter).Apply(qmgo.Change{
		Update:    bson.M{"$set": bson.M{"processing.lease_by": by, "processing.lease_until": until}},
		ReturnNew: true,
	}, &after)
	if err != nil {
		return nil, err
	}
	return &after, nil
}

func (r *minionTaskRepository) ReleaseProcess(ctx context.Context, taskID uuid.UUID, by string) error {
	err := r.tasks.UpdateOne(ctx,
		bson.M{"task_id": taskID, "processing.lease_by": by},
		bson.M{"$unset": bson.M{"processing.lease_by": "", "processing.lease_until": ""}})
	if IsNotFound(err) {
		return nil
	}
	return err
}

func (r *minionTaskRepository) UpdateProcess(ctx context.Context, taskID uuid.UUID, set map[string]any, unset []string) (*models.MinionTask, error) {
	update := bson.M{"$inc": bumpRev}
	if len(set) > 0 {
		s := bson.M{}
		for k, v := range set {
			s["processing."+k] = v
		}
		update["$set"] = s
	}
	if len(unset) > 0 {
		u := bson.M{}
		for _, k := range unset {
			u["processing."+k] = ""
		}
		update["$unset"] = u
	}
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{
		"task_id": taskID,
		"state":   bson.M{"$in": bson.A{models.MinionTaskPreprocessing, models.MinionTaskPostprocessing}},
	}).Apply(qmgo.Change{Update: update, ReturnNew: true}, &after)
	if err != nil {
		return nil, err
	}
	return &after, nil
}

func (r *minionTaskRepository) FinishPreprocess(ctx context.Context, taskID uuid.UUID, op int, wire []byte, upload *models.MinionTaskUpload,
	credentialIDs []uuid.UUID, wireArgs models.JSONMap, ctxBytes []byte, at time.Time) (*models.MinionTask, error) {
	set := bson.M{"state": models.MinionTaskQueued, "op": op}
	unset := bson.M{
		"processing.wake_at":       "",
		"processing.silent_since":  "",
		"processing.call_at":       "",
		"processing.call_deadline": "",
		"processing.lease_by":      "",
		"processing.lease_until":   "",
	}
	if len(wire) > 0 {
		set["wire_args"] = wire
	} else {
		unset["wire_args"] = ""
	}
	if upload != nil {
		set["upload"] = upload
	} else {
		unset["upload"] = ""
	}
	if len(credentialIDs) > 0 {
		set["credential_ids"] = credentialIDs
	} else {
		unset["credential_ids"] = ""
	}
	if wireArgs != nil {
		set["processing.wire_args"] = wireArgs
	}
	if len(ctxBytes) > 0 {
		set["processing.ctx"] = ctxBytes
	}
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"task_id": taskID, "state": models.MinionTaskPreprocessing}).Apply(qmgo.Change{
		Update:    bson.M{"$set": set, "$unset": unset, "$inc": bumpRev},
		ReturnNew: true,
	}, &after)
	if err != nil {
		return nil, err
	}
	return &after, nil
}

func (r *minionTaskRepository) SetCommandCtlUploadedFile(ctx context.Context, taskID, fileID uuid.UUID) (*uuid.UUID, error) {
	var before models.MinionTask
	err := r.tasks.Find(ctx, bson.M{
		"task_id":     taskID,
		"state":       models.MinionTaskPreprocessing,
		"command_ctl": bson.M{"$exists": true},
	}).Apply(qmgo.Change{
		Update:    bson.M{"$set": bson.M{"command_ctl.uploaded_file_id": fileID}, "$inc": bumpRev},
		ReturnNew: false,
	}, &before)
	if err != nil {
		return nil, err
	}
	if before.CommandCtl != nil && before.CommandCtl.UploadedFileID != nil && *before.CommandCtl.UploadedFileID != fileID {
		return before.CommandCtl.UploadedFileID, nil
	}
	return nil, nil
}

func (r *minionTaskRepository) FinishCommandCtlPrepare(ctx context.Context, taskID uuid.UUID, payload []byte, upload *models.MinionTaskUpload) (*models.MinionTask, error) {
	set := bson.M{"state": models.MinionTaskQueued}
	unset := bson.M{
		"command_ctl.uploaded_file_id": "",
		"processing.wake_at":           "",
		"processing.silent_since":      "",
		"processing.call_at":           "",
		"processing.call_deadline":     "",
		"processing.lease_by":          "",
		"processing.lease_until":       "",
	}
	if len(payload) > 0 {
		set["command_ctl.payload"] = payload
	} else {
		unset["command_ctl.payload"] = ""
	}
	if upload != nil {
		set["upload"] = upload
	} else {
		unset["upload"] = ""
	}
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{
		"task_id":     taskID,
		"state":       models.MinionTaskPreprocessing,
		"command_ctl": bson.M{"$exists": true},
	}).Apply(qmgo.Change{
		Update:    bson.M{"$set": set, "$unset": unset, "$inc": bumpRev},
		ReturnNew: true,
	}, &after)
	if err != nil {
		return nil, err
	}
	return &after, nil
}

func (r *minionTaskRepository) FinishPostprocess(ctx context.Context, taskID uuid.UUID, res PostprocessApply) (*models.MinionTask, error) {
	state := models.MinionTaskDone
	if !res.OK {
		state = models.MinionTaskFailed
	}
	set := bson.M{"state": state, "done_at": res.At, "ok": res.OK}
	unset := bson.M{
		"processing.ctx":           "",
		"processing.wake_at":       "",
		"processing.silent_since":  "",
		"processing.call_at":       "",
		"processing.call_deadline": "",
		"processing.lease_by":      "",
		"processing.lease_until":   "",
	}
	if res.Err != "" {
		set["err"] = res.Err
	} else {
		unset["err"] = ""
	}
	switch {
	case res.ClearExit:
		unset["exit"] = ""
	case res.Exit != nil:
		set["exit"] = *res.Exit
	}
	if res.Problem != "" {
		set["data_problem"] = res.Problem
	} else {
		unset["data_problem"] = ""
	}

	if res.ReplaceOut || res.ReplaceData {
		existing, err := r.Parts(ctx, taskID)
		if err != nil {
			return nil, err
		}
		var out []byte
		if res.ReplaceOut {
			out = res.Out
		} else {
			for _, p := range existing {
				out = append(out, p.Out...)
			}
		}
		var data []byte
		if res.ReplaceData {
			data = res.Data
		} else {
			for _, p := range existing {
				if len(p.DataCBOR) > 0 {
					data = p.DataCBOR
				}
			}
		}
		if _, err := r.parts.RemoveAll(ctx, bson.M{"task_id": taskID}); err != nil {
			return nil, err
		}
		if len(out) > 0 || len(data) > 0 {
			part := models.MinionTaskPart{TaskID: taskID, Seq: 0, Out: out, DataCBOR: data, At: res.At}
			if _, err := r.parts.InsertOne(ctx, &part); err != nil && !mongo.IsDuplicateKeyError(err) {
				return nil, err
			}
			set["parts"] = 1
			set["done_seq"] = uint64(0)
			set["out_size"] = len(out)
			set["data_size"] = len(data)
			if len(data) > 0 {
				set["data_parts"] = 1
			} else {
				set["data_parts"] = 0
			}
		} else {
			set["parts"] = 0
			set["out_size"] = 0
			set["data_size"] = 0
			set["data_parts"] = 0
			unset["done_seq"] = ""
		}
		if res.OutCut {
			set["out_truncated"] = true
		} else {
			unset["out_truncated"] = ""
		}
		if res.DataCut {
			set["data_truncated"] = true
		} else {
			unset["data_truncated"] = ""
		}
		unset["latest_data"] = ""
		unset["latest_data_seq"] = ""
	}

	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{"task_id": taskID, "state": models.MinionTaskPostprocessing}).Apply(qmgo.Change{
		Update:    bson.M{"$set": set, "$unset": unset, "$inc": bumpRev},
		ReturnNew: true,
	}, &after)
	if err != nil {
		return nil, err
	}
	return &after, nil
}

func (r *minionTaskRepository) EndProcess(ctx context.Context, taskID uuid.UUID, state string, ok *bool, errMsg string, at time.Time) (*models.MinionTask, error) {
	set := bson.M{"state": state, "done_at": at}
	if ok != nil {
		set["ok"] = *ok
	}
	if errMsg != "" {
		set["err"] = errMsg
	}
	var after models.MinionTask
	err := r.tasks.Find(ctx, bson.M{
		"task_id": taskID,
		"state":   bson.M{"$in": bson.A{models.MinionTaskPreprocessing, models.MinionTaskPostprocessing}},
	}).Apply(qmgo.Change{
		Update: bson.M{
			"$set": set,
			"$unset": bson.M{
				"processing.ctx":           "",
				"processing.wake_at":       "",
				"processing.silent_since":  "",
				"processing.call_at":       "",
				"processing.call_deadline": "",
				"processing.lease_by":      "",
				"processing.lease_until":   "",
			},
			"$inc": bumpRev,
		},
		ReturnNew: true,
	}, &after)
	if err != nil {
		return nil, err
	}
	return &after, nil
}
