package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/qiniu/qmgo/field"
)

// OperationFile is a file an operator keeps in an operation (the Files page,
// docs: Core Infrastructure, operation files): uploaded from their computer
// and kept as it came, in the operation files bucket, in one of the
// operation's groups (OperationFileGroup), until someone deletes it, its
// group or the operation. Its bytes never change; its name and its group
// can. CreateAt is when it was uploaded.
type OperationFile struct {
	field.DefaultField `bson:",inline"`

	FileID      uuid.UUID `bson:"file_id" json:"file_id"`
	OperationID uuid.UUID `bson:"operation_id" json:"operation_id"`
	// GroupID is the group it is in.
	GroupID uuid.UUID `bson:"group_id" json:"group_id"`
	// Name is the file's: the uploaded file's own, or what an operator
	// renamed it to. Not unique: two uploads of one name are two files.
	Name string `bson:"name" json:"name"`
	Size int64  `bson:"size" json:"size"`
	// SHA256 is the bytes', hex.
	SHA256 string `bson:"sha256" json:"sha256"`
	// ContentType is what its first bytes say it is (mimetype).
	ContentType string      `bson:"content_type" json:"content_type"`
	UploadedBy  ModuleActor `bson:"uploaded_by" json:"uploaded_by"`
	// DeletedAt is set when it is deleted, alone or with its group: gone
	// from the lists and the downloads from then on, its bytes and its
	// record removed after (a sweep finishes what a failure left).
	DeletedAt *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}

// OperationFileGroup is a group of an operation's files, one level: made by
// an upload, which names it, its name its own from then on (a rename of its
// files leaves it). A file is in one group. Deleting a group deletes its
// files, and a group whose last file is deleted or moved out goes with it.
//
// Files and Size count its files not deleted, each change in one write: a
// file comes in by being counted in first, which a deleted group refuses,
// and a group goes only while it counts none (operationfiles.Service).
// UpdateAt is when a file last came in, or it was renamed.
type OperationFileGroup struct {
	field.DefaultField `bson:",inline"`

	GroupID     uuid.UUID `bson:"group_id" json:"group_id"`
	OperationID uuid.UUID `bson:"operation_id" json:"operation_id"`
	// Name is what the upload that made it named it, or an operator renamed
	// it to. Not unique.
	Name      string      `bson:"name" json:"name"`
	Files     int64       `bson:"files" json:"files"`
	Size      int64       `bson:"size" json:"size"`
	CreatedBy ModuleActor `bson:"created_by" json:"created_by"`
	// Ephemeral marks the group as temporary/service-managed (hidden from
	// default operator listings unless includeEphemeral is true).
	Ephemeral bool `bson:"ephemeral,omitempty" json:"ephemeral,omitempty"`
	// OwnerTaskID is the factory task that created this group via an lgf_ token.
	OwnerTaskID *uuid.UUID `bson:"owner_task_id,omitempty" json:"owner_task_id,omitempty"`
	// Keep exempts the group from automatic idle-strategy cleanup.
	Keep bool `bson:"keep,omitempty" json:"keep,omitempty"`
	// IdleSince is when all of the group's distribution strategies became
	// non-active (EXPIRED, INACTIVE, or USED_UP); nil when any strategy is
	// ACTIVE or when the group has no strategies.
	IdleSince *time.Time `bson:"idle_since,omitempty" json:"idle_since,omitempty"`
	// DeletingAt is set when it is deleted: gone from the lists from then
	// on, its files marked deleted and removed in the background, then its
	// record.
	DeletingAt *time.Time `bson:"deleting_at,omitempty" json:"deleting_at,omitempty"`
}
