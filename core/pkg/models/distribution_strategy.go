package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/qiniu/qmgo/field"
)

// DistributionStrategy is a way a file kept in an operation (OperationFile)
// may be handed out: how many downloads it has left, whether it is on, and
// until when. A file has none or any number of them; they go with it. Nothing
// hands files out by them yet: they are kept, shown and edited, for the
// distribution to come.
type DistributionStrategy struct {
	field.DefaultField `bson:",inline"`

	StrategyID  uuid.UUID `bson:"strategy_id" json:"strategy_id"`
	FileID      uuid.UUID `bson:"file_id" json:"file_id"`
	OperationID uuid.UUID `bson:"operation_id" json:"operation_id"`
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
// word), then ended, then used up; else active.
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
