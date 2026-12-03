package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/qiniu/qmgo/field"
)

// DistributionStrategy is a way a file kept in an operation (OperationFile)
// is handed out (docs: contracts/file-distribution): by the channel instance
// it names, with that channel's params, while it has downloads left, is on,
// and has not ended. A file has none or any number of them; they go with it.
// Core tells the instance which of the strategies naming it are active, each
// by its id and params alone, and takes a download off for each fetch it
// grants.
type DistributionStrategy struct {
	field.DefaultField `bson:",inline"`

	StrategyID  uuid.UUID `bson:"strategy_id" json:"strategy_id"`
	FileID      uuid.UUID `bson:"file_id" json:"file_id"`
	OperationID uuid.UUID `bson:"operation_id" json:"operation_id"`
	// Channel is the channel instance that distributes the file by it
	// (Module.Instance); empty on one kept before strategies named one,
	// which nothing distributes until an operator picks one.
	Channel string `bson:"channel" json:"channel"`
	// Params are the channel's params for it, by key, as an operator set
	// them (checked against the instance's declaration, Module.Distribution).
	Params JSONMap `bson:"params,omitempty" json:"params,omitempty"`
	// AvailableDownloads is how many downloads it has left: 0, used up.
	AvailableDownloads int64 `bson:"available_downloads" json:"available_downloads"`
	// Active is on or off, as an operator set it.
	Active bool `bson:"active" json:"active"`
	// ActiveUntil is when it ends; nil, it does not.
	ActiveUntil *time.Time  `bson:"active_until,omitempty" json:"active_until,omitempty"`
	CreatedBy   ModuleActor `bson:"created_by" json:"created_by"`
}

// DistributionStrategyState is what a strategy comes to at a time.
type DistributionStrategyState string

const (
	// DistributionStrategyActive is on, before its end, with downloads left.
	DistributionStrategyActive DistributionStrategyState = "ACTIVE"
	// DistributionStrategyInactive is turned off.
	DistributionStrategyInactive DistributionStrategyState = "INACTIVE"
	// DistributionStrategyExpired is past its end.
	DistributionStrategyExpired DistributionStrategyState = "EXPIRED"
	// DistributionStrategyUsedUp has no downloads left.
	DistributionStrategyUsedUp DistributionStrategyState = "USED_UP"
)

// StateAt is what the strategy comes to at now: off first (an operator's
// word), then ended (now is not before its end), then used up; else active.
// Only an active one reaches the channel it names and has its fetches
// granted: the state is core's alone.
func (d *DistributionStrategy) StateAt(now time.Time) DistributionStrategyState {
	switch {
	case !d.Active:
		return DistributionStrategyInactive
	case d.ActiveUntil != nil && !now.Before(*d.ActiveUntil):
		return DistributionStrategyExpired
	case d.AvailableDownloads <= 0:
		return DistributionStrategyUsedUp
	}
	return DistributionStrategyActive
}
