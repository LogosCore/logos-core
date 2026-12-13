package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// RegSharedScope is the scope key for machine-wide hives (HKCR, HKLM, HKU, HKCC).
const RegSharedScope = ""

// RegKeyEntry is a Windows registry key in a machine's registry snapshot
// (docs: contracts/registry-browser.md).
type RegKeyEntry struct {
	OperationID uuid.UUID `bson:"operation_id" json:"operation_id"`
	Machine     string    `bson:"machine" json:"machine"`
	// ScopeKey is "" for shared hives (HKCR, HKLM, HKU, HKCC), or the HKCU
	// user scope key ("sid:<SID>" or "user:<lowercase_user>").
	ScopeKey string `bson:"scope_key" json:"scope_key"`
	Hive     string `bson:"hive" json:"hive"`

	Path      string `bson:"path" json:"path"`
	PathKey   string `bson:"path_key" json:"-"`
	Parent    string `bson:"parent" json:"parent"`
	ParentKey string `bson:"parent_key" json:"-"`
	Name      string `bson:"name" json:"name"`
	NameKey   string `bson:"name_key" json:"-"`

	Modified *int64 `bson:"modified,omitempty" json:"modified,omitempty"`

	ChangedAt time.Time  `bson:"changed_at" json:"changed_at"`
	Known     bool       `bson:"known,omitempty" json:"known,omitempty"`
	SeenAt    *time.Time `bson:"seen_at,omitempty" json:"seen_at,omitempty"`
	SeenBy    *FsTaskRef `bson:"seen_by,omitempty" json:"seen_by,omitempty"`
	GoneAt    *time.Time `bson:"gone_at,omitempty" json:"gone_at,omitempty"`
	GoneBy    *FsTaskRef `bson:"gone_by,omitempty" json:"gone_by,omitempty"`
	GoneHow   string     `bson:"gone_how,omitempty" json:"gone_how,omitempty"`

	ListedAt  *time.Time `bson:"listed_at,omitempty" json:"listed_at,omitempty"`
	ListedBy  *FsTaskRef `bson:"listed_by,omitempty" json:"listed_by,omitempty"`
	ListErr   string     `bson:"list_err,omitempty" json:"list_err,omitempty"`
	ListErrAt *time.Time `bson:"list_err_at,omitempty" json:"list_err_at,omitempty"`
	ListErrBy *FsTaskRef `bson:"list_err_by,omitempty" json:"list_err_by,omitempty"`
}

// RegValueEntry is a Windows registry value on a key in a machine's snapshot.
type RegValueEntry struct {
	OperationID uuid.UUID `bson:"operation_id" json:"operation_id"`
	Machine     string    `bson:"machine" json:"machine"`
	ScopeKey    string    `bson:"scope_key" json:"scope_key"`
	KeyPath     string    `bson:"key_path" json:"key_path"`
	KeyPathKey  string    `bson:"key_path_key" json:"-"`

	Name        string `bson:"name" json:"name"`
	NameKey     string `bson:"name_key" json:"-"`
	DefaultRank int    `bson:"default_rank" json:"-"` // 0 for (Default) "", 1 for named values

	Type      string  `bson:"type" json:"type"`
	RawType   *uint64 `bson:"raw_type,omitempty" json:"raw_type,omitempty"`
	Size      *int64  `bson:"size,omitempty" json:"size,omitempty"`
	SizeKey   int64   `bson:"size_key" json:"-"`
	Data      any     `bson:"data,omitempty" json:"data,omitempty"`
	DataText  string  `bson:"data_text,omitempty" json:"-"` // lowercase string for search
	Truncated bool    `bson:"truncated,omitempty" json:"truncated,omitempty"`

	ChangedAt time.Time  `bson:"changed_at" json:"changed_at"`
	SeenAt    *time.Time `bson:"seen_at,omitempty" json:"seen_at,omitempty"`
	SeenBy    *FsTaskRef `bson:"seen_by,omitempty" json:"seen_by,omitempty"`
	WrittenAt *time.Time `bson:"written_at,omitempty" json:"written_at,omitempty"`
	WrittenBy *FsTaskRef `bson:"written_by,omitempty" json:"written_by,omitempty"`
	GoneAt    *time.Time `bson:"gone_at,omitempty" json:"gone_at,omitempty"`
	GoneBy    *FsTaskRef `bson:"gone_by,omitempty" json:"gone_by,omitempty"`
	GoneHow   string     `bson:"gone_how,omitempty" json:"gone_how,omitempty"`
}

// RegHKCUScope records an HKCU user scope seen on a Windows machine.
type RegHKCUScope struct {
	OperationID uuid.UUID `bson:"operation_id" json:"operation_id"`
	Machine     string    `bson:"machine" json:"machine"`
	ScopeKey    string    `bson:"scope_key" json:"scope_key"`
	User        string    `bson:"user,omitempty" json:"user,omitempty"`
	UserKey     string    `bson:"user_key,omitempty" json:"-"`
	SID         string    `bson:"sid,omitempty" json:"sid,omitempty"`
	ProfilePath string    `bson:"profile_path,omitempty" json:"profile_path,omitempty"`
	Loaded      *bool     `bson:"loaded,omitempty" json:"loaded,omitempty"`
	LastSeenAt  time.Time `bson:"last_seen_at" json:"last_seen_at"`
}

// RegMachineMeta records machine-level registry snapshot metadata (such as
// when list_reg_users last ran).
type RegMachineMeta struct {
	OperationID   uuid.UUID  `bson:"operation_id" json:"operation_id"`
	Machine       string     `bson:"machine" json:"machine"`
	UsersListedAt *time.Time `bson:"users_listed_at,omitempty" json:"users_listed_at,omitempty"`
	UsersListedBy *FsTaskRef `bson:"users_listed_by,omitempty" json:"users_listed_by,omitempty"`
}

// RegListing tracks a multi-piece registry key listing as its pieces arrive.
type RegListing struct {
	TaskID    uuid.UUID         `bson:"task_id"`
	ID        uint64            `bson:"id"`
	Path      string            `bson:"path,omitempty"`
	Modified  *int64            `bson:"modified,omitempty"`
	SID       string            `bson:"sid,omitempty"`
	User      string            `bson:"user,omitempty"`
	At        time.Time         `bson:"at"`
	Last      *uint64           `bson:"last,omitempty"`
	Partial   bool              `bson:"partial,omitempty"`
	Err       string            `bson:"err,omitempty"`
	Applied   []uint64          `bson:"applied,omitempty"`
	Whole     bool              `bson:"whole,omitempty"`
	Pending   []RegPendingPiece `bson:"pending,omitempty"`
	CreatedAt time.Time         `bson:"created_at"`
}

// RegPendingPiece is a piece that arrived before part 0 of its registry listing.
type RegPendingPiece struct {
	Part    uint64               `bson:"part"`
	Subkeys []protocol.RegSubkey `bson:"subkeys,omitempty"`
	Values  []protocol.RegValue  `bson:"values,omitempty"`
}

// Complete reports whether every piece 0..Last has been applied.
func (l RegListing) Complete() bool {
	if l.Last == nil {
		return false
	}
	if uint64(len(l.Applied)) <= *l.Last {
		return false
	}
	seen := make(map[uint64]bool, len(l.Applied))
	for _, p := range l.Applied {
		seen[p] = true
	}
	for i := uint64(0); i <= *l.Last; i++ {
		if !seen[i] {
			return false
		}
	}
	return true
}
