package eventbus

// Typed payload structs and constructor functions for each event topic.
// Use these instead of NewEvent() directly — the compiler enforces correct
// payload types at publish sites, eliminating runtime type-assertion surprises.
//
// Payload structs use simple primitives (no models import) to keep the
// eventbus package decoupled from the domain layer.

// --- User event payloads ---

// UserEventPayload is the payload for TopicUserCreated and TopicUserUpdated.
type UserEventPayload struct {
	UserID   string
	Username string
}

// UserDeletedPayload is the payload for TopicUserDeleted.
type UserDeletedPayload struct {
	UserID string
}

// --- Operation event payloads ---

// OperationEventPayload is the payload for TopicOperationCreated and TopicOperationUpdated.
type OperationEventPayload struct {
	OperationID string
	Name        string
}

// OperationDeletedPayload is the payload for TopicOperationDeleted.
type OperationDeletedPayload struct {
	OperationID string
}

// OperationMemberPayload is the payload for member add/remove/update events.
type OperationMemberPayload struct {
	OperationID string
	MemberID    string
}

// --- Auth event payloads ---

// AuthEventPayload is the payload for auth events (login, logout, refresh, enroll, replay).
type AuthEventPayload struct {
	UserID   string
	Username string
	// Method is how the user authenticated: "password" or "oidc". Empty on
	// events that have no login step (logout, refresh).
	Method string
}

// --- Typed constructors ---

func NewUserCreatedEvent(actor Actor, p UserEventPayload) Event {
	return NewEvent(TopicUserCreated, actor, p)
}

func NewUserUpdatedEvent(actor Actor, p UserEventPayload) Event {
	return NewEvent(TopicUserUpdated, actor, p)
}

func NewUserDeletedEvent(actor Actor, p UserDeletedPayload) Event {
	return NewEvent(TopicUserDeleted, actor, p)
}

func NewOperationCreatedEvent(actor Actor, p OperationEventPayload) Event {
	return NewEvent(TopicOperationCreated, actor, p)
}

func NewOperationUpdatedEvent(actor Actor, p OperationEventPayload) Event {
	return NewEvent(TopicOperationUpdated, actor, p)
}

func NewOperationDeletedEvent(actor Actor, p OperationDeletedPayload) Event {
	return NewEvent(TopicOperationDeleted, actor, p)
}

func NewOperationMemberAddedEvent(actor Actor, p OperationMemberPayload) Event {
	return NewEvent(TopicOperationMemberAdded, actor, p)
}

func NewOperationMemberRemovedEvent(actor Actor, p OperationMemberPayload) Event {
	return NewEvent(TopicOperationMemberRemoved, actor, p)
}

func NewOperationMemberUpdatedEvent(actor Actor, p OperationMemberPayload) Event {
	return NewEvent(TopicOperationMemberUpdated, actor, p)
}

func NewAuthLoginEvent(actor Actor, p AuthEventPayload) Event {
	return NewEvent(TopicAuthLogin, actor, p)
}

func NewAuthLogoutEvent(actor Actor) Event {
	return NewEvent(TopicAuthLogout, actor, AuthEventPayload{UserID: actor.ID})
}

func NewAuthRefreshEvent(actor Actor) Event {
	return NewEvent(TopicAuthRefresh, actor, AuthEventPayload{UserID: actor.ID})
}

func NewAuthReplayDetectedEvent(actor Actor) Event {
	return NewEvent(TopicAuthReplayDetected, actor, AuthEventPayload{UserID: actor.ID})
}

func NewAuthEnrollEvent(actor Actor, p AuthEventPayload) Event {
	return NewEvent(TopicAuthEnroll, actor, p)
}

// --- Session event payloads ---

// SessionEventPayload is the payload for session events.
type SessionEventPayload struct {
	SessionID string
	UserID    string
	Reason    string // termination reason (only for terminated events)
}

func NewSessionCreatedEvent(actor Actor, p SessionEventPayload) Event {
	return NewEvent(TopicSessionCreated, actor, p)
}

func NewSessionRefreshedEvent(actor Actor, p SessionEventPayload) Event {
	return NewEvent(TopicSessionRefreshed, actor, p)
}

func NewSessionTerminatedEvent(actor Actor, p SessionEventPayload) Event {
	return NewEvent(TopicSessionTerminated, actor, p)
}

// --- Wiki document event payloads ---

// WikiDocumentEventPayload is the payload for wiki document events.
//
// PreviousParentDocumentID is populated only for moved events; it carries the
// parent the document just moved out of so subscribers can surgically
// invalidate exactly two parent buckets instead of an entire operation.
type WikiDocumentEventPayload struct {
	DocumentID               string
	OperationID              string
	ParentDocumentID         string // empty if root
	PreviousParentDocumentID string // populated on moved events; empty otherwise
	Title                    string
	DeletedAt                string // empty if active, ISO timestamp if soft-deleted
}

// WikiPresencePayload is the payload for wiki presence events.
type WikiPresencePayload struct {
	DocumentID  string
	OperationID string
	UserID      string
	Username    string
}

func NewWikiDocumentCreatedEvent(actor Actor, p WikiDocumentEventPayload) Event {
	return NewEvent(TopicWikiDocumentCreated, actor, p)
}

func NewWikiDocumentUpdatedEvent(actor Actor, p WikiDocumentEventPayload) Event {
	return NewEvent(TopicWikiDocumentUpdated, actor, p)
}

func NewWikiDocumentSoftDeletedEvent(actor Actor, p WikiDocumentEventPayload) Event {
	return NewEvent(TopicWikiDocumentSoftDeleted, actor, p)
}

func NewWikiDocumentRestoredEvent(actor Actor, p WikiDocumentEventPayload) Event {
	return NewEvent(TopicWikiDocumentRestored, actor, p)
}

func NewWikiDocumentMovedEvent(actor Actor, p WikiDocumentEventPayload) Event {
	return NewEvent(TopicWikiDocumentMoved, actor, p)
}

func NewWikiDocumentHardDeletedEvent(actor Actor, p WikiDocumentEventPayload) Event {
	return NewEvent(TopicWikiDocumentHardDeleted, actor, p)
}

func NewWikiPresenceJoinedEvent(actor Actor, p WikiPresencePayload) Event {
	return NewEvent(TopicWikiPresenceJoined, actor, p)
}

func NewWikiPresenceLeftEvent(actor Actor, p WikiPresencePayload) Event {
	return NewEvent(TopicWikiPresenceLeft, actor, p)
}

// --- Credential event payloads ---

// CredentialEventPayload is the payload for credential create/update/delete events.
type CredentialEventPayload struct {
	CredentialID string
	OperationID  string
}

func NewCredentialCreatedEvent(actor Actor, p CredentialEventPayload) Event {
	return NewEvent(TopicCredentialCreated, actor, p)
}

func NewCredentialUpdatedEvent(actor Actor, p CredentialEventPayload) Event {
	return NewEvent(TopicCredentialUpdated, actor, p)
}

func NewCredentialDeletedEvent(actor Actor, p CredentialEventPayload) Event {
	return NewEvent(TopicCredentialDeleted, actor, p)
}

func NewCredentialCommentAddedEvent(actor Actor, p CredentialEventPayload) Event {
	return NewEvent(TopicCredentialCommentAdded, actor, p)
}

func NewCredentialCommentUpdatedEvent(actor Actor, p CredentialEventPayload) Event {
	return NewEvent(TopicCredentialCommentUpdated, actor, p)
}

func NewCredentialCommentRemovedEvent(actor Actor, p CredentialEventPayload) Event {
	return NewEvent(TopicCredentialCommentRemoved, actor, p)
}

// --- Hash event payloads ---

// HashEventPayload is the payload for hash create/update/delete and comment events.
type HashEventPayload struct {
	HashID      string
	OperationID string
}

// HashCrackedPayload is the payload for TopicHashCracked. CredentialID is the
// id of the credential that the cracked hash was linked to (either newly
// created or selected from the operation).
type HashCrackedPayload struct {
	HashID       string
	OperationID  string
	CredentialID string
}

// HashBulkImportPayload is the payload for TopicHashBulkImported. Carries the
// summary count rather than per-row ids — the timeline subscriber writes a
// single "imported N hashes" row regardless of batch size.
type HashBulkImportPayload struct {
	OperationID string
	Count       int
}

func NewHashCreatedEvent(actor Actor, p HashEventPayload) Event {
	return NewEvent(TopicHashCreated, actor, p)
}

func NewHashUpdatedEvent(actor Actor, p HashEventPayload) Event {
	return NewEvent(TopicHashUpdated, actor, p)
}

func NewHashDeletedEvent(actor Actor, p HashEventPayload) Event {
	return NewEvent(TopicHashDeleted, actor, p)
}

func NewHashCrackedEvent(actor Actor, p HashCrackedPayload) Event {
	return NewEvent(TopicHashCracked, actor, p)
}

func NewHashBulkImportedEvent(actor Actor, p HashBulkImportPayload) Event {
	return NewEvent(TopicHashBulkImported, actor, p)
}

// --- Machine event payloads ---

// MachineEventPayload is the payload for machine create/update/delete events.
type MachineEventPayload struct {
	MachineID   string
	OperationID string
}

func NewMachineCreatedEvent(actor Actor, p MachineEventPayload) Event {
	return NewEvent(TopicMachineCreated, actor, p)
}

func NewMachineUpdatedEvent(actor Actor, p MachineEventPayload) Event {
	return NewEvent(TopicMachineUpdated, actor, p)
}

func NewMachineDeletedEvent(actor Actor, p MachineEventPayload) Event {
	return NewEvent(TopicMachineDeleted, actor, p)
}

// --- Minion session event payloads ---

// MinionSessionEventPayload is the payload for minion session events.
type MinionSessionEventPayload struct {
	SessionID   string
	OperationID string
}

func NewMinionSessionCreatedEvent(p MinionSessionEventPayload) Event {
	return NewEvent(TopicMinionSessionCreated, SystemActor(), p)
}

func NewMinionSessionUpdatedEvent(p MinionSessionEventPayload) Event {
	return NewEvent(TopicMinionSessionUpdated, SystemActor(), p)
}

// MinionTaskEventPayload is the payload for minion task events.
type MinionTaskEventPayload struct {
	TaskID      string
	SessionID   string
	OperationID string
	// Sent: the task went out to its minion, and nothing else changed: news
	// for the console, none for the minion's connections (minionsync's
	// WatchTasks does not push for it).
	Sent bool
	// Progress: the task moved on in a way only its console shows (the
	// minion acked it, a part that does not end it, a file's bytes): no
	// news for the minion's connections either (WatchTasks).
	Progress bool
}

func NewMinionTaskChangedEvent(p MinionTaskEventPayload) Event {
	return NewEvent(TopicMinionTaskChanged, SystemActor(), p)
}

// MinionTargetEventPayload is the payload for minion target events;
// Deleted when the target is gone.
type MinionTargetEventPayload struct {
	TargetID    string
	OperationID string
	Deleted     bool
}

func NewMinionTargetChangedEvent(p MinionTargetEventPayload) Event {
	return NewEvent(TopicMinionTargetChanged, SystemActor(), p)
}

// OperationFileEventPayload is the payload for operation file events: a
// file's (FileID, in GroupID) or a group's (no FileID); Deleted when that
// file or group is gone.
type OperationFileEventPayload struct {
	OperationID string
	GroupID     string
	FileID      string
	Deleted     bool
	// Change is what changed in the group: OperationFileChangeFiles (its
	// files, or the group: "" reads as it), ...Strategies (its distribution
	// strategies) or ...Records (a fetch decided: a record, and the
	// strategy's downloads).
	Change string
}

// What an operation file event says changed.
const (
	OperationFileChangeFiles      = "FILES"
	OperationFileChangeStrategies = "STRATEGIES"
	OperationFileChangeRecords    = "RECORDS"
)

func NewOperationFileChangedEvent(p OperationFileEventPayload) Event {
	return NewEvent(TopicOperationFileChanged, SystemActor(), p)
}

// OperationalPortEventPayload is an operational port of a tunnel task
// changing: opened (Opened), its streams' numbers, or closed (Closed).
type OperationalPortEventPayload struct {
	TaskID      string
	OperationID string
	Opened      bool
	Closed      bool
}

func NewOperationalPortChangedEvent(p OperationalPortEventPayload) Event {
	return NewEvent(TopicOperationalPortChanged, SystemActor(), p)
}

// MinionListenerEventPayload is a reverse port forward's listener changing:
// opened (Opened), where the minion listens, its streams' numbers, or
// closed (Closed).
type MinionListenerEventPayload struct {
	TaskID      string
	OperationID string
	Opened      bool
	Closed      bool
}

func NewMinionListenerChangedEvent(p MinionListenerEventPayload) Event {
	return NewEvent(TopicMinionListenerChanged, SystemActor(), p)
}

// VPNTunnelEventPayload is a VPN tunnel changing: opened (Opened), its
// clients or streams' numbers, or closed (Closed).
type VPNTunnelEventPayload struct {
	TaskID      string
	OperationID string
	Opened      bool
	Closed      bool
}

func NewVPNTunnelChangedEvent(p VPNTunnelEventPayload) Event {
	return NewEvent(TopicVPNTunnelChanged, SystemActor(), p)
}

// FileBrowserEventPayload is a machine's snapshot changing: its operation,
// its key (models.FsMachineKey), and the folder that changed most.
type FileBrowserEventPayload struct {
	OperationID string
	Machine     string
	Folder      string
}

func NewFileBrowserChangedEvent(p FileBrowserEventPayload) Event {
	return NewEvent(TopicFileBrowserChanged, SystemActor(), p)
}

// RegBrowserEventPayload is a Windows machine's registry snapshot changing.
type RegBrowserEventPayload struct {
	OperationID string
	Machine     string
	ScopeKey    string
	KeyPath     string
}

func NewRegBrowserChangedEvent(p RegBrowserEventPayload) Event {
	return NewEvent(TopicRegBrowserChanged, SystemActor(), p)
}

// --- Admin deletion audit payloads ---

// MinionTaskResultDeletedPayload records an admin deleting an ended minion
// task's result (output, data, events, files, recordings).
type MinionTaskResultDeletedPayload struct {
	OperationID       string
	SessionID         string
	SessionNumber     int64
	Host              string
	TaskID            string
	Command           string
	Line              string
	Reason            string
	DeletedFiles      int
	DeletedRecordings int
}

func NewMinionTaskResultDeletedEvent(actor Actor, p MinionTaskResultDeletedPayload) Event {
	return NewEvent(TopicMinionTaskResultDeleted, actor, p)
}

// FileBrowserTreeDeletedPayload records an admin deleting a subtree from a
// machine's file system snapshot.
type FileBrowserTreeDeletedPayload struct {
	OperationID    string
	SessionID      string
	SessionNumber  int64
	Machine        string
	Host           string
	Path           string
	Reason         string
	DeletedEntries int64
	DeletedFiles   int
}

func NewFileBrowserTreeDeletedEvent(actor Actor, p FileBrowserTreeDeletedPayload) Event {
	return NewEvent(TopicFileBrowserTreeDeleted, actor, p)
}

// RegBrowserTreeDeletedPayload records an admin deleting a subtree from a
// Windows machine's registry snapshot.
type RegBrowserTreeDeletedPayload struct {
	OperationID   string
	SessionID     string
	SessionNumber int64
	Machine       string
	Host          string
	ScopeKey      string
	Path          string
	Reason        string
	DeletedKeys   int64
	DeletedValues int64
}

func NewRegBrowserTreeDeletedEvent(actor Actor, p RegBrowserTreeDeletedPayload) Event {
	return NewEvent(TopicRegBrowserTreeDeleted, actor, p)
}

// --- Task event payloads ---

// TaskEventPayload is the payload for every task topic. The bus stays
// decoupled from the models package, so this carries primitives only —
// subscribers that need the full task refetch via the task repository.
//
// Name is snapshotted at publish time so the timeline subscriber can
// render a stable SubjectName even after the row is hard-deleted.
//
// OldStage is populated for stage_changed events; for every other topic
// it is empty. Stage/Status reflect the row state *after* the mutation
// that triggered the event.
//
// DeletedAt is the ISO timestamp when the event represents a soft-delete;
// empty for active rows. Mirrors the wiki document payload convention.
type TaskEventPayload struct {
	TaskID      string
	OperationID string
	Name        string
	Stage       string
	Status      string
	OldStage    string
	DeletedAt   string
}

func NewTaskCreatedEvent(actor Actor, p TaskEventPayload) Event {
	return NewEvent(TopicTaskCreated, actor, p)
}

func NewTaskUpdatedEvent(actor Actor, p TaskEventPayload) Event {
	return NewEvent(TopicTaskUpdated, actor, p)
}

func NewTaskStageChangedEvent(actor Actor, p TaskEventPayload) Event {
	return NewEvent(TopicTaskStageChanged, actor, p)
}

func NewTaskStatusSetEvent(actor Actor, p TaskEventPayload) Event {
	return NewEvent(TopicTaskStatusSet, actor, p)
}

func NewTaskAssigneesChangedEvent(actor Actor, p TaskEventPayload) Event {
	return NewEvent(TopicTaskAssigneesChanged, actor, p)
}

func NewTaskReferencesChangedEvent(actor Actor, p TaskEventPayload) Event {
	return NewEvent(TopicTaskReferencesChanged, actor, p)
}

func NewTaskSoftDeletedEvent(actor Actor, p TaskEventPayload) Event {
	return NewEvent(TopicTaskSoftDeleted, actor, p)
}

func NewTaskRestoredEvent(actor Actor, p TaskEventPayload) Event {
	return NewEvent(TopicTaskRestored, actor, p)
}

func NewTaskHardDeletedEvent(actor Actor, p TaskEventPayload) Event {
	return NewEvent(TopicTaskHardDeleted, actor, p)
}

// --- Module lifecycle event payloads ---

// SkillEventPayload is the payload for the community skill registry topics.
// Primitives only, like the other payloads; subscribers refetch the listing.
type SkillEventPayload struct {
	SkillID string
	Name    string
	// Version is the one just published, or zero for a removal.
	Version int
}

func NewSkillPublishedEvent(actor Actor, p SkillEventPayload) Event {
	return NewEvent(TopicSkillPublished, actor, p)
}

func NewSkillRemovedEvent(actor Actor, p SkillEventPayload) Event {
	return NewEvent(TopicSkillRemoved, actor, p)
}

// ModuleEventPayload is the payload for every module lifecycle topic. Carries
// primitives only (no models import); subscribers refetch the full row via the
// module registry repository. Status reflects the row state *after* the
// transition that triggered the event.
type ModuleEventPayload struct {
	Instance string
	Type     string // module_type: "channel" | "factory"
	Status   string // "registered" | "deregistered" | "dead" | "blocked"; "" once deleted
	// Heartbeat marks a module.updated that only carries a heartbeat (last
	// seen, health, status values), so clients can skip history refetches.
	Heartbeat bool
}

func NewModuleRegisteredEvent(actor Actor, p ModuleEventPayload) Event {
	return NewEvent(TopicModuleRegistered, actor, p)
}

func NewModuleDeregisteredEvent(actor Actor, p ModuleEventPayload) Event {
	return NewEvent(TopicModuleDeregistered, actor, p)
}

func NewModuleDeadEvent(actor Actor, p ModuleEventPayload) Event {
	return NewEvent(TopicModuleDead, actor, p)
}

func NewModuleBlockedEvent(actor Actor, p ModuleEventPayload) Event {
	return NewEvent(TopicModuleBlocked, actor, p)
}

func NewModuleUnblockedEvent(actor Actor, p ModuleEventPayload) Event {
	return NewEvent(TopicModuleUnblocked, actor, p)
}

func NewModuleDeletedEvent(actor Actor, p ModuleEventPayload) Event {
	return NewEvent(TopicModuleDeleted, actor, p)
}

// NewModuleUpdatedEvent signals a change on a module row other than a
// lifecycle transition: a heartbeat (health, status values), config written,
// apply result recorded, action finished.
func NewModuleUpdatedEvent(actor Actor, p ModuleEventPayload) Event {
	return NewEvent(TopicModuleUpdated, actor, p)
}

// --- Timeline event payload ---

// OperationEventLoggedPayload is the payload for TopicOperationEventLogged.
// It carries only the primitives needed for routing — subscribers refetch
// the full OperationEvent from the operation_event repository so the
// eventbus stays decoupled from the models package.
type OperationEventLoggedPayload struct {
	EventID     string
	OperationID string
}

func NewOperationEventLoggedEvent(actor Actor, p OperationEventLoggedPayload) Event {
	return NewEvent(TopicOperationEventLogged, actor, p)
}

// --- Agent activity payload ---

// AgentActionPayload describes one MCP tool call for the live activity rail.
//
// Unlike most payloads this carries display strings rather than only ids: the
// rail renders straight from the event, and refetching a row per call would
// put a database read on the hot path of an agent that may run dozens of
// tools a minute. OperationID is empty for calls that are not
// operation-scoped, which the subscription filter treats as "not for any
// operation stream".
type AgentActionPayload struct {
	AgentKeyID  string
	AgentName   string
	AgentLabel  string // "Claude — Nightfall (via alice)"
	OwnerUserID string
	OperationID string
	Tool        string
	Write       bool
	Outcome     string
	Summary     string
}

func NewAgentActionEvent(actor Actor, p AgentActionPayload) Event {
	return NewEvent(TopicAgentAction, actor, p)
}

// BuildEventPayload names the build that changed, and its operation;
// Deleted when it is gone.
type BuildEventPayload struct {
	BuildID     string
	OperationID string
	Deleted     bool
}

func NewBuildChangedEvent(p BuildEventPayload) Event {
	return NewEvent(TopicBuildChanged, SystemActor(), p)
}
