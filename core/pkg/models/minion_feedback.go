package models

import (
	"time"

	"github.com/google/uuid"
)

// MinionFeedback is a warning, an error or information a session's minion
// sent its operators (docs: contracts/minion-messages/sessions, Feedback;
// protocol.FeedbackItem): what it would otherwise only log on the host; or
// that core says of the session itself (Source FeedbackFromCore: a
// restart).
// Kept per session, the newest MaxSessionFeedback; read for everyone of the
// operation alike (MinionSession.FeedbackReadAt), and ignored by the
// session's ignore rules (MinionSession.FeedbackIgnores).
type MinionFeedback struct {
	// FeedbackID is core's, for paging and links.
	FeedbackID  uuid.UUID `bson:"feedback_id" json:"feedback_id"`
	OperationID uuid.UUID `bson:"operation_id" json:"operation_id"`
	SessionID   uuid.UUID `bson:"session_id" json:"session_id"`
	// MinionID is the minion's own id for it: one entry per id in a
	// session, so a message sent again adds nothing. Core's own entries
	// take an id of what they say ("core:restart:3"), longer than any
	// minion's, so one event says it once.
	MinionID []byte `bson:"minion_id" json:"-"`
	// Source is FeedbackFromCore for core's own; "" for the minion's.
	Source string `bson:"source,omitempty" json:"source,omitempty"`
	// Level is FeedbackWarning, FeedbackError or FeedbackInfo.
	Level string     `bson:"level" json:"level"`
	Msg   string     `bson:"msg" json:"msg"`
	Code  string     `bson:"code,omitempty" json:"code,omitempty"`
	Task  *uuid.UUID `bson:"task_id,omitempty" json:"task_id,omitempty"`
	// At is when it happened, as the minion says; nil when it did not.
	At *time.Time `bson:"at,omitempty" json:"at,omitempty"`
	// Count is how many times it happened (the minion folds repeats).
	Count      int       `bson:"count" json:"count"`
	ReceivedAt time.Time `bson:"received_at" json:"received_at"`
	// Ignored: one of its session's ignore rules matches it
	// (FeedbackIgnore), so it is counted nowhere as unread and marks no
	// task, whatever its level; still kept and shown. Set as it comes, and
	// again on every entry of its kind as a rule is added or removed.
	Ignored bool `bson:"ignored,omitempty" json:"ignored,omitempty"`
}

// Feedback levels, as core keeps them (protocol.FeedbackLevelName). All
// three are unread until marked read (MinionSession.FeedbackErrors,
// FeedbackWarnings, FeedbackInfos); a task counts all three
// (MinionTask.FeedbackErrors), and a task list marks it by errors and
// warnings. An ignored entry (Ignored) is none of these, whatever its
// level.
const (
	FeedbackWarning = "warning"
	FeedbackError   = "error"
	FeedbackInfo    = "info"
)

// MaxSessionFeedback is how many feedback entries a session keeps: older
// ones go as new ones come.
const MaxSessionFeedback = 1000

// FeedbackFromCore is MinionFeedback.Source for what core says of a session
// itself. Its codes start "core." (FeedbackCodeRestart).
const FeedbackFromCore = "core"

// Core's feedback codes.
const (
	// FeedbackCodeRestart: a new process claimed the persisted session
	// (MinionSession.Restarts), information.
	FeedbackCodeRestart = "core.restart"
	// FeedbackCodeMachineIDChanged: a persisted-session claim or hello
	// reported a different non-ephemeral machine id than the session held
	// before, warning.
	FeedbackCodeMachineIDChanged = "core.machine_id_changed"
	// FeedbackCodeHelloHookFailed: a non-required factory.hello hook failed
	// or timed out and core fell back to a plain hello_response, warning.
	FeedbackCodeHelloHookFailed = "core.hello_hook_failed"
)

// FeedbackIgnore is one of a session's ignore rules: the entries of a kind
// that count nowhere as unread and mark no task, for everyone of the
// operation, in this session alone (another session's flag them until
// ignored there too). A kind is a code, or for an entry without one its
// exact message (FeedbackKey).
type FeedbackIgnore struct {
	ID uuid.UUID `bson:"id" json:"id"`
	// Code, or Msg when Code is "": never both (FeedbackKey). Not
	// omitempty: a rule is matched whole.
	Code string `bson:"code" json:"code"`
	Msg  string `bson:"msg" json:"msg"`
	// Who added it and when; ByName as it was then.
	By     uuid.UUID `bson:"by" json:"by"`
	ByName string    `bson:"by_name,omitempty" json:"by_name,omitempty"`
	At     time.Time `bson:"at" json:"at"`
}

// MaxFeedbackIgnores is how many ignore rules a session holds.
const MaxFeedbackIgnores = 100

// FeedbackKey is the kind an entry is ignored by: its code, else its
// message.
func FeedbackKey(code, msg string) (string, string) {
	if code != "" {
		return code, ""
	}
	return "", msg
}

// Matches says whether the rule ignores an entry of code and msg.
func (r FeedbackIgnore) Matches(code, msg string) bool {
	c, m := FeedbackKey(code, msg)
	return r.Code == c && r.Msg == m
}

// FeedbackIgnored says whether any of rules ignores an entry of code and
// msg.
func FeedbackIgnored(rules []FeedbackIgnore, code, msg string) bool {
	for _, r := range rules {
		if r.Matches(code, msg) {
			return true
		}
	}
	return false
}
