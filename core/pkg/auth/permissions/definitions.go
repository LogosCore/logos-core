package permissions

const (
	// User
	UserReadPermission      string = "user:read"
	UserCreatePermission    string = "user:create"
	UserUpdatePermission    string = "user:update"
	UserDeletePermission    string = "user:delete"
	UserUpdateOwnPermission string = "user:update:own"

	// Operation
	OperationReadPermission   string = "operation:read"
	OperationCreatePermission string = "operation:create"
	OperationUpdatePermission string = "operation:update"
	OperationDeletePermission string = "operation:delete"
	OperationMemberPermission string = "operation:member" // can participate in operations (gate for operation-level auth)

	// Session
	SessionReadPermission      string = "session:read"       // admin: read any user's sessions
	SessionReadOwnPermission   string = "session:read:own"   // user: read own sessions
	SessionRevokePermission    string = "session:revoke"     // admin: revoke any session
	SessionRevokeOwnPermission string = "session:revoke:own" // user: revoke own sessions

	// Module — app-admin management of the module-instance registry.
	ModuleReadPermission              string = "module:read"               // admin: list module instances
	ModuleDeletePermission            string = "module:delete"             // admin: remove (deregister) a module instance
	ModuleCredentialsManagePermission string = "module:credentials:manage" // create/rotate/revoke/sync module RabbitMQ credentials

	// Module management — declared properties and actions (see
	// module_management.graphql). Reading a module's management view is gated
	// by module:read today; module:config:read is reserved for splitting it out.
	ModuleConfigReadPermission       string = "module:config:read"        // reserved
	ModuleConfigWritePermission      string = "module:config:write"       // set/clear property values
	ModuleActionInvokePermission     string = "module:action:invoke"      // run a low-risk declared action
	ModuleActionInvokeHighPermission string = "module:action:invoke:high" // additionally required for risk "high"
	ModuleLogsReadPermission         string = "module:logs:read"          // live tail of a module's logs

	// Storage — the object store core keeps its files in (SeaweedFS): its
	// buckets, disk and volumes (storage.graphql).
	StorageReadPermission   string = "storage:read"   // admin: the store's state and what core keeps there
	StorageManagePermission string = "storage:manage" // admin: its maintenance (reclaim space, add a volume)
)
