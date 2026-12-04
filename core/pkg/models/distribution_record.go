package models

import (
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/qiniu/qmgo/field"
)

// DistributionRecord is one fetch of a distribution strategy's file that core
// decided (docs: contracts/file-distribution, What core records): granted, a
// download taken off, of the file the strategy's rolling picked, or refused,
// and why. It is kept with the strategy's group, follows the file to
// another group, and goes with the group or the operation; a file deleted
// leaves its records (FileName is its name then). A refusal decided before
// a file was picked names none (FileID uuid.Nil, FileName "").
type DistributionRecord struct {
	field.DefaultField `bson:",inline"`

	RecordID    uuid.UUID `bson:"record_id" json:"record_id"`
	OperationID uuid.UUID `bson:"operation_id" json:"operation_id"`
	GroupID     uuid.UUID `bson:"group_id" json:"group_id"`
	FileID      uuid.UUID `bson:"file_id" json:"file_id"`
	FileName    string    `bson:"file_name" json:"file_name"`
	StrategyID  uuid.UUID `bson:"strategy_id" json:"strategy_id"`
	// Channel is the instance that asked; ChannelKind its module's name
	// ("http"), when core knew the instance: the group page keeps the
	// fields highlighted by kind.
	Channel     string `bson:"channel" json:"channel"`
	ChannelKind string `bson:"channel_kind,omitempty" json:"channel_kind,omitempty"`
	// Address and Details are who the file was for, as the channel said
	// (protocol.DistributionRecipient): the details in the channel's own
	// structure, as a log record's attrs.
	Address string              `bson:"address,omitempty" json:"address,omitempty"`
	Details JSONMap             `bson:"details,omitempty" json:"details,omitempty"`
	Outcome DistributionOutcome `bson:"outcome" json:"outcome"`
	// Reason is why a refused fetch was refused; empty for a grant.
	Reason DistributionRefusal `bson:"reason,omitempty" json:"reason,omitempty"`
	// ReasonDetail says more of a refusal by RefusedRules: the rule that did
	// not hold, or that none did.
	ReasonDetail string `bson:"reason_detail,omitempty" json:"reason_detail,omitempty"`
	// DownloadsLeft is what a grant left the strategy.
	DownloadsLeft *int64 `bson:"downloads_left,omitempty" json:"downloads_left,omitempty"`
	// SearchText is what the group page's search matches each word against
	// (DistributionSearchText), lowercased.
	SearchText string `bson:"search_text" json:"-"`
}

// DistributionSearchText is r's search text: its outcome, reason (and the
// rule a refusal by rules names), file,
// channel and address, then its details as path=value pairs (AttrPairsText,
// as the web app writes a log line's attrs), lowercased: the group page's
// search matches each word of a query in it, as the Logs tab's filter does
// in a line.
func DistributionSearchText(r *DistributionRecord) string {
	parts := []string{string(r.Outcome), string(r.Reason), r.ReasonDetail, r.FileName, r.Channel, r.ChannelKind, r.Address, AttrPairsText(r.Details)}
	return strings.ToLower(strings.Join(slices.DeleteFunc(parts, func(p string) bool { return p == "" }), " "))
}

// DistributionOutcome is what core decided of a fetch.
type DistributionOutcome string

const (
	DistributionGranted DistributionOutcome = "GRANTED"
	DistributionRefused DistributionOutcome = "REFUSED"
)

// DistributionRefusal is why core refused a fetch: the operators' to read;
// the channel is told only the protocol's code.
type DistributionRefusal string

const (
	// RefusedInactive: the strategy is turned off.
	RefusedInactive DistributionRefusal = "INACTIVE"
	// RefusedExpired: it is past its end.
	RefusedExpired DistributionRefusal = "EXPIRED"
	// RefusedUsedUp: it has no downloads left.
	RefusedUsedUp DistributionRefusal = "USED_UP"
	// RefusedRules: its recipient does not meet the strategy's rules.
	RefusedRules DistributionRefusal = "RULES"
	// RefusedOtherChannel: it names another instance.
	RefusedOtherChannel DistributionRefusal = "OTHER_CHANNEL"
	// RefusedNoFiles: none of its files is there (deleted, being deleted,
	// moved out of its group).
	RefusedNoFiles DistributionRefusal = "NO_FILES"
	// RefusedChannelNotRegistered: the asking instance is not registered.
	RefusedChannelNotRegistered DistributionRefusal = "CHANNEL_NOT_REGISTERED"
	// RefusedNoDistribution: the asking instance declares no distribution.
	RefusedNoDistribution DistributionRefusal = "NO_DISTRIBUTION"
)

// RefusalFor is why a strategy in state is refused; "" for an active one.
func RefusalFor(state DistributionStrategyState) DistributionRefusal {
	switch state {
	case DistributionStrategyInactive:
		return RefusedInactive
	case DistributionStrategyExpired:
		return RefusedExpired
	case DistributionStrategyUsedUp:
		return RefusedUsedUp
	}
	return ""
}
