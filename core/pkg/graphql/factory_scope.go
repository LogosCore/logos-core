package graphql

import (
	"context"

	"github.com/99designs/gqlgen/graphql"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

var factoryQueryScopes = map[string]string{
	// Session & build (ID also checked against token's own SessionID/BuildID)
	"minionSession": protocol.ScopeSessionRead,
	"build":         protocol.ScopeBuildRead,

	// Machines
	"machine":            protocol.ScopeMachinesRead,
	"machines":           protocol.ScopeMachinesRead,
	"sessionMachine":     protocol.ScopeMachinesRead,
	"parseMachineImport": protocol.ScopeMachinesWrite,

	// Credentials
	"credential":     protocol.ScopeCredentialsRead,
	"credentials":    protocol.ScopeCredentialsRead,
	"credentialTags": protocol.ScopeCredentialsRead,

	// Hashes
	"hash":   protocol.ScopeHashesRead,
	"hashes": protocol.ScopeHashesRead,

	// Wiki
	"wikiDocument":          protocol.ScopeWikiRead,
	"wikiDocuments":         protocol.ScopeWikiRead,
	"wikiDocumentTree":      protocol.ScopeWikiRead,
	"wikiTemplates":         protocol.ScopeWikiRead,
	"wikiDocumentMarkdown":  protocol.ScopeWikiRead,
	"wikiDocumentTags":      protocol.ScopeWikiRead,
	"wikiDocumentPageTypes": protocol.ScopeWikiRead,
	"wikiSearch":            protocol.ScopeWikiRead,
	"wikiDocumentChildren":  protocol.ScopeWikiRead,
	"wikiDocumentBacklinks": protocol.ScopeWikiRead,

	// Task board
	"task":  protocol.ScopeTasksRead,
	"tasks": protocol.ScopeTasksRead,

	// Timeline
	"timelineBuckets":     protocol.ScopeTimelineRead,
	"timelineEventsByDay": protocol.ScopeTimelineRead,

	// Files
	"operationFileGroups": protocol.ScopeFilesRead,
	"operationFileGroup":  protocol.ScopeFilesRead,
	"operationFiles":      protocol.ScopeFilesRead,
	"minionFiles":         protocol.ScopeFilesRead,
	"minionFileStrings":   protocol.ScopeFilesRead,

	// Distribution
	"distributionChannels":     protocol.ScopeDistributionRead,
	"distributionStrategies":   protocol.ScopeDistributionRead,
	"distributionRecords":      protocol.ScopeDistributionRead,
	"distributionRecordFacets": protocol.ScopeDistributionRead,
}

var factoryMutationScopes = map[string]string{
	// Machines
	"createMachine":        protocol.ScopeMachinesWrite,
	"createMachines":       protocol.ScopeMachinesWrite,
	"updateMachine":        protocol.ScopeMachinesWrite,
	"enrichSessionMachine": protocol.ScopeMachinesWrite,

	// Credentials
	"createCredential":     protocol.ScopeCredentialsWrite,
	"createCredentials":    protocol.ScopeCredentialsWrite,
	"updateCredential":     protocol.ScopeCredentialsWrite,
	"addCredentialComment": protocol.ScopeCredentialsWrite,

	// Hashes
	"createHash":       protocol.ScopeHashesWrite,
	"bulkImportHashes": protocol.ScopeHashesWrite,
	"updateHash":       protocol.ScopeHashesWrite,
	"markHashCracked":  protocol.ScopeHashesWrite,

	// Wiki
	"createWikiDocument":          protocol.ScopeWikiWrite,
	"setWikiDocumentContent":      protocol.ScopeWikiWrite,
	"editWikiDocumentContent":     protocol.ScopeWikiWrite,
	"updateWikiDocument":          protocol.ScopeWikiWrite,
	"setWikiDocumentTemplate":     protocol.ScopeWikiWrite,
	"reorderWikiDocumentSiblings": protocol.ScopeWikiWrite,

	// Task board
	"createTask":                  protocol.ScopeTasksWrite,
	"createTasks":                 protocol.ScopeTasksWrite,
	"updateTask":                  protocol.ScopeTasksWrite,
	"changeTaskStage":             protocol.ScopeTasksWrite,
	"setTaskAssignees":            protocol.ScopeTasksWrite,
	"setTaskWikiReferences":       protocol.ScopeTasksWrite,
	"addTaskWikiReference":        protocol.ScopeTasksWrite,
	"setTaskCredentialReferences": protocol.ScopeTasksWrite,

	// Timeline
	"createCustomTimelineEvent": protocol.ScopeTimelineWrite,

	// Files
	"renameOperationFileGroup": protocol.ScopeFilesWrite,
	"deleteOperationFileGroup": protocol.ScopeFilesWrite,
	"renameOperationFile":      protocol.ScopeFilesWrite,
	"moveOperationFile":        protocol.ScopeFilesWrite,

	// Distribution
	"createDistributionStrategy":      protocol.ScopeDistributionWrite,
	"updateDistributionStrategy":      protocol.ScopeDistributionWrite,
	"addDistributionStrategyFiles":    protocol.ScopeDistributionWrite,
	"removeDistributionStrategyFiles": protocol.ScopeDistributionWrite,
	"deleteDistributionStrategy":      protocol.ScopeDistributionWrite,
}

func checkFactoryTaskField(ctx context.Context) error {
	ft := gqlctx.AuthFromContext(ctx).FactoryTask
	if ft == nil {
		return nil
	}
	fc := graphql.GetFieldContext(ctx)
	if fc == nil || fc.Field.ObjectDefinition == nil {
		return nil
	}
	var table map[string]string
	switch fc.Field.ObjectDefinition.Name {
	case "Query":
		table = factoryQueryScopes
	case "Mutation":
		table = factoryMutationScopes
	default:
		return nil
	}
	scope, ok := table[fc.Field.Name]
	if !ok {
		return apierr.Forbidden("factory task token may not access %s.%s", fc.Field.ObjectDefinition.Name, fc.Field.Name)
	}
	if !ft.HasScope(scope) {
		return apierr.Forbidden("factory task token lacks %s scope", scope)
	}
	switch fc.Field.Name {
	case "minionSession":
		if id, _ := fc.Args["id"].(string); id != ft.SessionID.String() {
			return apierr.Forbidden("session:read is confined to the task's own session")
		}
	case "sessionMachine", "enrichSessionMachine":
		if id, _ := fc.Args["sessionId"].(string); id != ft.SessionID.String() {
			return apierr.Forbidden("%s is confined to the task's own session", fc.Field.Name)
		}
	case "build":
		if id, _ := fc.Args["id"].(string); id != ft.BuildID.String() {
			return apierr.Forbidden("build:read is confined to the session's own build")
		}
	}
	return nil
}
