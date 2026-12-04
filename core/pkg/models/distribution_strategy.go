package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/qiniu/qmgo/field"
)

// DistributionStrategy is a way files kept in an operation (OperationFile)
// are handed out (docs: contracts/file-distribution): by the channel
// instance it names, with that channel's params, while it has downloads
// left, is on, and has not ended. It holds one or more files of one group
// (Files, in order), and core picks the file of each fetch it grants by its
// Rolling: the channel knows the strategy alone, never how many files are
// behind it. A group has none or any number of them; they go with it, and a
// file deleted or moved out of the group leaves them (a strategy left with
// none stays, serving nothing). Core tells the instance which of the
// strategies naming it are active, each by its id and params alone, and
// takes a download off for each fetch it grants.
type DistributionStrategy struct {
	field.DefaultField `bson:",inline"`

	StrategyID  uuid.UUID `bson:"strategy_id" json:"strategy_id"`
	OperationID uuid.UUID `bson:"operation_id" json:"operation_id"`
	GroupID     uuid.UUID `bson:"group_id" json:"group_id"`
	// Files are the files it hands out, in its order (what in turn and
	// sequential go by), each with the downloads it granted of it.
	Files []StrategyFile `bson:"files" json:"files"`
	// Rolling is how core picks the file of each fetch.
	Rolling DistributionRolling `bson:"rolling" json:"rolling"`
	// PerFile is, for RollingSequential, how many downloads each file gets
	// before the next; 0 for the others.
	PerFile int64 `bson:"per_file,omitempty" json:"per_file,omitempty"`
	// Granted is how many downloads it granted, of all its files.
	Granted int64 `bson:"granted" json:"granted"`
	// Rules are what a fetch's recipient must be for core to grant it
	// (distribution_rules.go), combined by RulesMatch ("" is ALL); none:
	// anyone.
	Rules      []DistributionRule     `bson:"rules,omitempty" json:"rules,omitempty"`
	RulesMatch DistributionRulesMatch `bson:"rules_match,omitempty" json:"rules_match,omitempty"`
	// Revision moves with every write of it: a grant (the file it picks is
	// picked from the strategy as it was read) and a change of its files
	// hold only while it has not moved.
	Revision int64 `bson:"revision" json:"revision"`
	// Channel is the channel instance that distributes the files by it
	// (Module.Instance); empty: nothing distributes it until an operator
	// picks one.
	Channel string `bson:"channel" json:"channel"`
	// Params are the channel's params for it, by key, as an operator set
	// them (checked against the instance's declaration, Module.Distribution).
	Params JSONMap `bson:"params,omitempty" json:"params,omitempty"`
	// AvailableDownloads is how many downloads it has left, of all its
	// files: 0, used up.
	AvailableDownloads int64 `bson:"available_downloads" json:"available_downloads"`
	// Active is on or off, as an operator set it.
	Active bool `bson:"active" json:"active"`
	// ActiveUntil is when it ends; nil, it does not.
	ActiveUntil *time.Time  `bson:"active_until,omitempty" json:"active_until,omitempty"`
	CreatedBy   ModuleActor `bson:"created_by" json:"created_by"`
}

// StrategyFile is a file of a strategy, and the downloads the strategy
// granted of it.
type StrategyFile struct {
	FileID uuid.UUID `bson:"file_id" json:"file_id"`
	Grants int64     `bson:"grants" json:"grants"`
}

// DistributionRolling is how a strategy of several files picks the file of
// each fetch it grants.
type DistributionRolling string

const (
	// RollingInTurn gives its files in their order, each fetch the next,
	// from the first again after the last.
	RollingInTurn DistributionRolling = "IN_TURN"
	// RollingRandom gives any of its files, each as likely.
	RollingRandom DistributionRolling = "RANDOM"
	// RollingLeastDownloaded gives the file it granted least, the first of
	// those in its order.
	RollingLeastDownloaded DistributionRolling = "LEAST_DOWNLOADED"
	// RollingSequential gives its files in their order, each PerFile
	// downloads before the next, and is used up after the last.
	RollingSequential DistributionRolling = "SEQUENTIAL"
)

// Valid is whether r is one of the rollings.
func (r DistributionRolling) Valid() bool {
	switch r {
	case RollingInTurn, RollingRandom, RollingLeastDownloaded, RollingSequential:
		return true
	}
	return false
}

// FileIDs are the ids of its files, in its order.
func (d *DistributionStrategy) FileIDs() []uuid.UUID {
	ids := make([]uuid.UUID, len(d.Files))
	for i, f := range d.Files {
		ids[i] = f.FileID
	}
	return ids
}

// sequenceDone is whether a sequential strategy gave each of its files its
// share; false for one with no files (that is no state: nothing to give).
func (d *DistributionStrategy) sequenceDone() bool {
	if d.Rolling != RollingSequential || len(d.Files) == 0 {
		return false
	}
	for _, f := range d.Files {
		if f.Grants < d.PerFile {
			return false
		}
	}
	return true
}

// Pick is the file the next grant gives, by its rolling, among live (the
// indexes in Files of the files that are there, in its order): an index in
// Files; false when none may be given (none live, or a sequence each live
// file had its share of). rnd(n) is a number in [0, n) for RollingRandom.
func (d *DistributionStrategy) Pick(live []int, rnd func(n int) int) (int, bool) {
	if len(live) == 0 {
		return 0, false
	}
	switch d.Rolling {
	case RollingRandom:
		return live[rnd(len(live))], true
	case RollingLeastDownloaded:
		best := live[0]
		for _, i := range live[1:] {
			if d.Files[i].Grants < d.Files[best].Grants {
				best = i
			}
		}
		return best, true
	case RollingSequential:
		for _, i := range live {
			if d.Files[i].Grants < d.PerFile {
				return i, true
			}
		}
		return 0, false
	}
	// In turn (and a rolling not known: as in turn).
	return live[int(d.Granted%int64(len(live)))], true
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
// word), then ended (now is not before its end), then used up (no downloads
// left, or a sequence that gave each file its share); else active.
// Only an active one reaches the channel it names and has its fetches
// granted: the state is core's alone.
func (d *DistributionStrategy) StateAt(now time.Time) DistributionStrategyState {
	switch {
	case !d.Active:
		return DistributionStrategyInactive
	case d.ActiveUntil != nil && !now.Before(*d.ActiveUntil):
		return DistributionStrategyExpired
	case d.AvailableDownloads <= 0 || d.sequenceDone():
		return DistributionStrategyUsedUp
	}
	return DistributionStrategyActive
}
