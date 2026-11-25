package models

import (
	"github.com/google/uuid"
	"github.com/qiniu/qmgo/field"
)

// OperationFile is a file an operator keeps in an operation (the Files page,
// docs: Core Infrastructure, operation files): uploaded from their computer
// and kept as it came, in the operation files bucket, until someone deletes
// it or the operation is deleted. Its bytes never change; its name can.
// CreateAt is when it was uploaded.
type OperationFile struct {
	field.DefaultField `bson:",inline"`

	FileID      uuid.UUID `bson:"file_id" json:"file_id"`
	OperationID uuid.UUID `bson:"operation_id" json:"operation_id"`
	// Name is the file's: the uploaded file's own, or what an operator
	// renamed it to. Not unique: two uploads of one name are two files.
	Name string `bson:"name" json:"name"`
	Size int64  `bson:"size" json:"size"`
	// SHA256 is the bytes', hex.
	SHA256 string `bson:"sha256" json:"sha256"`
	// ContentType is what its first bytes say it is (mimetype).
	ContentType string      `bson:"content_type" json:"content_type"`
	UploadedBy  ModuleActor `bson:"uploaded_by" json:"uploaded_by"`
}
