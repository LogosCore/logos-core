package resolver

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/authorization"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/logger"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/wiki"
	transfermd "github.com/logoscore/logos-core/core/pkg/wikitransfer/markdown"
	"go.uber.org/zap"
)

const (
	maxTitleLength  = 200
	maxContentSize  = 1 * 1024 * 1024 // 1 MB
	maxNestingDepth = 10
	maxSearchLength = 200
	// maxBacklinks caps both the standalone query and the WikiDocument.backlinks
	// field. Past this point the UI would degrade into a wall of rows and the
	// right fix is editing the referrers, not paginating the list.
	maxBacklinks = 200
)

// The title and search caps count characters, as their messages say: a byte
// count refused half as much Cyrillic as the forms allow.

// checkTitle refuses a title over the cap.
func checkTitle(title string) error {
	if utf8.RuneCountInString(title) > maxTitleLength {
		return fmt.Errorf("title exceeds maximum length of %d characters", maxTitleLength)
	}
	return nil
}

// copyTitle is a duplicate's title: "Copy of " and the source's, cut to the
// cap between characters, never inside one.
func copyTitle(title string) string {
	t := []rune("Copy of " + title)
	if len(t) > maxTitleLength {
		t = t[:maxTitleLength]
	}
	return string(t)
}

// searchQuery is a search as run: trimmed, and refused over the cap.
func searchQuery(raw string) (string, error) {
	q := strings.TrimSpace(raw)
	if utf8.RuneCountInString(q) > maxSearchLength {
		return "", fmt.Errorf("search query exceeds %d characters", maxSearchLength)
	}
	return q, nil
}

// IWikiDocumentResolver defines the business logic methods for wiki documents and backups.
type IWikiDocumentResolver interface {
	// Document mutations
	CreateWikiDocument(ctx context.Context, operationID string, input model.CreateWikiDocumentInput) (*models.WikiDocument, error)
	UpdateWikiDocument(ctx context.Context, id string, input model.UpdateWikiDocumentInput) (*models.WikiDocument, error)
	SetWikiDocumentContent(ctx context.Context, id, markdown string, mode model.WikiContentMode) (*models.WikiDocument, error)
	EditWikiDocumentContent(ctx context.Context, id, oldText, newText string, replaceAll *bool) (*model.WikiContentEdit, error)
	ReorderWikiDocumentSiblings(ctx context.Context, input model.ReorderWikiDocumentSiblingsInput) ([]*models.WikiDocument, error)
	DeleteWikiDocument(ctx context.Context, id string) (bool, error)
	DuplicateWikiDocument(ctx context.Context, id string, withChildren *bool) (*models.WikiDocument, error)
	SetWikiDocumentTemplate(ctx context.Context, id string, isTemplate bool) (*models.WikiDocument, error)
	InstantiateTemplate(ctx context.Context, templateID string, targetOperationID string, parentDocumentID *string, title *string, emoji *string, icon *string, color *string) (*models.WikiDocument, error)
	RestoreWikiDocument(ctx context.Context, id string, cascade *bool) (*models.WikiDocument, error)
	PermanentlyDeleteWikiDocument(ctx context.Context, id string) (bool, error)
	EmptyWikiDocumentTrash(ctx context.Context, operationID string) (bool, error)

	// Backup mutations
	CreateWikiDocumentBackup(ctx context.Context, documentID string, description *string) (*models.WikiDocumentBackup, error)
	RestoreWikiDocumentBackup(ctx context.Context, documentID string, backupID string) (*models.WikiDocument, error)
	DeleteWikiDocumentBackup(ctx context.Context, id string) (bool, error)

	// Document queries
	WikiDocument(ctx context.Context, id string) (*models.WikiDocument, error)
	WikiDocuments(ctx context.Context, operationID string, parentDocumentID *string, search *string, sort *model.WikiDocumentSortField, first *int, after *string, last *int, before *string) (*model.WikiDocumentConnection, error)
	WikiDocumentTree(ctx context.Context, operationID string) ([]*models.WikiDocument, error)
	WikiTemplates(ctx context.Context, operationID string) ([]*models.WikiDocument, error)

	// WikiDocumentMarkdown renders a document's body as Markdown.
	//
	// Deliberately not WikiDocument.content: that field is a plain-text search
	// projection written by the sidecar, with headings and lists flattened and
	// inline marks rendered as pseudo-tags. content_state is the authoritative
	// body, so it is converted back through the same sidecar that wrote it.
	WikiDocumentMarkdown(ctx context.Context, id string) (string, error)

	// WikiDrawingScene renders a drawing page's body as an Excalidraw file,
	// the same one a wiki export writes.
	WikiDrawingScene(ctx context.Context, id string) (string, error)
	WikiDocumentChildren(ctx context.Context, operationID string, parentDocumentID *string) ([]*models.WikiDocument, error)
	WikiDocumentTreeRevealPath(ctx context.Context, documentID string) ([]*models.WikiDocument, error)
	WikiDocumentDescendantIDs(ctx context.Context, documentID string) ([]string, error)
	WikiDocumentTrash(ctx context.Context, operationID string, first *int, after *string, last *int, before *string) (*model.WikiDocumentConnection, error)
	WikiDocumentTrashCount(ctx context.Context, operationID string) (int, error)
	WikiDocumentTrashedDescendants(ctx context.Context, documentID string) ([]*models.WikiDocument, error)
	WikiDocumentBacklinks(ctx context.Context, documentID string) ([]*models.WikiDocument, error)
	// WikiDocumentsReferencingCredential is the standalone counterpart of
	// Credential.backlinks — the cross-domain join that powers the
	// "Referenced in" section on the Findings credentials details dialog.
	WikiDocumentsReferencingCredential(ctx context.Context, credentialID string) ([]*models.WikiDocument, error)
	// CredentialBacklinks resolves Credential.backlinks. Same data as the
	// standalone query above; pulled out so the field resolver in the
	// credential resolver can delegate here without re-authorizing.
	CredentialBacklinks(ctx context.Context, cred *models.Credential) ([]*models.WikiDocument, error)
	// CredentialBacklinkCount resolves Credential.backlinkCount as a single
	// Mongo countDocuments. Cheap enough to call per-row from the list
	// resolver; the batched variant below is preferred when a page of
	// credentials is being rendered.
	CredentialBacklinkCount(ctx context.Context, cred *models.Credential) (int, error)
	// WikiDocumentsReferencingHash is the standalone counterpart of
	// Hash.backlinks — the cross-domain join that powers the hash details
	// dialog's "Referenced in" section. Sibling of
	// WikiDocumentsReferencingCredential.
	WikiDocumentsReferencingHash(ctx context.Context, hashID string) ([]*models.WikiDocument, error)
	// HashBacklinks resolves Hash.backlinks. Same data as the standalone query
	// but auth happens upstream (gqlgen passes the authorized parent hash).
	HashBacklinks(ctx context.Context, hash *models.Hash) ([]*models.WikiDocument, error)
	// HashBacklinkCount resolves Hash.backlinkCount as a single count.
	HashBacklinkCount(ctx context.Context, hash *models.Hash) (int, error)
	// CleanupHashReferences strips a deleted hash's id from hash_references
	// across the operation's wiki documents. Sibling of
	// CleanupCredentialReferences.
	CleanupHashReferences(ctx context.Context, operationID, hashID uuid.UUID) error
	// CleanupHostReferences strips a deleted host's id from host_references
	// across the operation's wiki documents. Called from the host delete path
	// so dangling UUIDs don't accumulate in the inverse index. Sibling of
	// CleanupCredentialReferences.
	CleanupHostReferences(ctx context.Context, operationID, hostID uuid.UUID) error
	// CleanupCredentialReferences strips a deleted credential's id from
	// credential_references across the operation's wiki documents. Called
	// from the credential delete path so dangling UUIDs don't accumulate
	// in the inverse index.
	CleanupCredentialReferences(ctx context.Context, operationID, credentialID uuid.UUID) error
	WikiSearch(ctx context.Context, operationID string, scope *string, query string, offset *int, limit *int) (*model.WikiSearchConnection, error)

	// Metadata aggregation queries
	WikiDocumentTags(ctx context.Context, operationID string) ([]*model.WikiTagCount, error)
	WikiDocumentPageTypes(ctx context.Context, operationID string) ([]*model.WikiPageTypeCount, error)

	// Backup queries
	WikiDocumentBackups(ctx context.Context, documentID string, trigger *models.WikiDocumentBackupTrigger, first *int, after *string, last *int, before *string) (*model.WikiDocumentBackupConnection, error)
	WikiDocumentBackup(ctx context.Context, id string) (*models.WikiDocumentBackup, error)

	// Presence queries
	WikiDocumentPresence(ctx context.Context, documentID string) (*model.WikiDocumentPresence, error)
	WikiOperationPresence(ctx context.Context, operationID string) ([]*model.WikiDocumentPresence, error)

	// WikiDocument field resolvers
	WikiDocumentID(ctx context.Context, obj *models.WikiDocument) (string, error)
	WikiDocumentOperationID(ctx context.Context, obj *models.WikiDocument) (string, error)
	WikiDocumentParentDocument(ctx context.Context, obj *models.WikiDocument) (*models.WikiDocument, error)
	WikiDocumentParentDocumentID(ctx context.Context, obj *models.WikiDocument) (*string, error)
	WikiDocumentHasContent(ctx context.Context, obj *models.WikiDocument) (bool, error)
	WikiDocumentExcerpt(ctx context.Context, obj *models.WikiDocument, maxLength *int) (string, error)
	WikiDocumentSourceTemplateID(ctx context.Context, obj *models.WikiDocument) (*string, error)
	WikiDocumentChildDocuments(ctx context.Context, obj *models.WikiDocument) ([]*models.WikiDocument, error)
	WikiDocumentChildCount(ctx context.Context, obj *models.WikiDocument) (int, error)
	WikiDocumentBacklinksField(ctx context.Context, obj *models.WikiDocument) ([]*models.WikiDocument, error)
	WikiDocumentAncestors(ctx context.Context, obj *models.WikiDocument) ([]*model.WikiDocumentAncestor, error)
	WikiDocumentCreatedBy(ctx context.Context, obj *models.WikiDocument) (*models.User, error)
	WikiDocumentLastUpdatedBy(ctx context.Context, obj *models.WikiDocument) (*models.User, error)
	WikiDocumentLastUpdatedAt(ctx context.Context, obj *models.WikiDocument) (*string, error)
	WikiDocumentDeletedBy(ctx context.Context, obj *models.WikiDocument) (*models.User, error)
	WikiDocumentLastBackupAt(ctx context.Context, obj *models.WikiDocument) (*string, error)
	WikiDocumentDeletedAt(ctx context.Context, obj *models.WikiDocument) (*string, error)
	WikiDocumentCreatedAt(ctx context.Context, obj *models.WikiDocument) (string, error)
	WikiDocumentUpdatedAt(ctx context.Context, obj *models.WikiDocument) (string, error)

	// WikiDocumentBackup field resolvers
	WikiDocumentBackupID(ctx context.Context, obj *models.WikiDocumentBackup) (string, error)
	WikiDocumentBackupDocumentID(ctx context.Context, obj *models.WikiDocumentBackup) (string, error)
	WikiDocumentBackupContentLength(ctx context.Context, obj *models.WikiDocumentBackup) (int, error)
	WikiDocumentBackupCreatedBy(ctx context.Context, obj *models.WikiDocumentBackup) (*models.User, error)
	WikiDocumentBackupCreatedAt(ctx context.Context, obj *models.WikiDocumentBackup) (string, error)
}

type wikiDocumentResolver struct {
	docRepo       repository.IWikiDocumentRepository
	backupRepo    repository.IWikiDocumentBackupRepository
	operationRepo repository.IOperationRepository
	userRepo      repository.IUserRepository
	visitRepo     repository.IWikiDocumentVisitRepository
	// credRepo is only consulted by the credential-backlinks join — it lets
	// the standalone `wikiDocumentsReferencingCredential` query resolve the
	// credential's operation_id before authorizing and querying referrers.
	// The field resolvers on Credential never need it because gqlgen passes
	// the parent credential as `obj`.
	credRepo repository.ICredentialRepository
	// hashRepo is the hash-backlinks counterpart of credRepo — consulted only
	// by the standalone `wikiDocumentsReferencingHash` query to resolve a
	// hash's operation_id before authorizing and querying referrers.
	hashRepo repository.IHashRepository
	// hostRepo names the host behind a `logos://host/<id>` chip when a page
	// is rendered as markdown for somewhere else. Nil is acceptable: the
	// chip then keeps its generic label.
	hostRepo repository.IHostRepository
	// taskRepo (optional) is used by the hard-delete paths to strip the
	// deleted document's UUID from every task's wiki_references array. Nil
	// is acceptable for tests and any pre-Tasks wiring.
	taskRepo repository.ITaskRepository
	eventBus eventbus.IEventBus
	presence *wiki.PresenceTracker
	// renderer converts content_state back to Markdown. Declared as a
	// one-method interface here rather than taking *wiki.HocuspocusClient so
	// this resolver depends on the conversion, not on the sidecar client.
	// Nil is acceptable — WikiDocumentMarkdown is the only caller and says so.
	renderer MarkdownRenderer
	// drawings is the Markdown renderer's counterpart for a drawing page:
	// the same builder the wiki export uses, so the editor's Export menu and
	// an export of the tree cannot disagree about what the scene is. Nil is
	// acceptable — WikiDrawingScene is the only caller and says so.
	drawings *wiki.DrawingFileRenderer
	// restorer puts a backup back through the page's live room. Nil is
	// acceptable for tests and wiring without a sidecar: the restore then
	// falls back to writing the row, which is all a room that cannot be
	// loaded leaves.
	restorer BackupRestorer
	// writer writes Markdown into a page's live room
	// (setWikiDocumentContent, editWikiDocumentContent). Nil: refused.
	writer MarkdownWriter
}

// BackupRestorer restores a page's body inside its live room, as an edit.
// Satisfied by *wiki.HocuspocusClient.
type BackupRestorer interface {
	RestoreDrawing(ctx context.Context, documentID string, contentState []byte, userID string) (wiki.RestoreDrawingResult, error)
	RestoreDocument(ctx context.Context, documentID string, contentState []byte, markdown, userID string) (wiki.RestoreDocumentResult, error)
}

// LiveDrawingReader reads a drawing's Y.js state from its live room.
// Satisfied by *wiki.HocuspocusClient; asserted from the restorer rather
// than added to BackupRestorer, so a wiring without it still exports the row.
type LiveDrawingReader interface {
	ReadDrawingState(ctx context.Context, documentID string) ([]byte, error)
}

// drawingExportImageBudget caps the image bytes one editor Export embeds.
// The file travels back as a single GraphQL string, base64'd — a third
// larger again — so the budget is what keeps one download from holding
// every picture on a huge canvas in memory several times over. Images past
// it are left out and logged, and draw as empty frames in the file.
const drawingExportImageBudget = 32 << 20

// MarkdownRenderer converts a document's Y.js binary state back to Markdown.
// Satisfied by *wiki.HocuspocusClient.
type MarkdownRenderer interface {
	YjsToMarkdown(ctx context.Context, contentState []byte) (string, error)
}

// NewWikiDocumentResolver creates a new wiki document resolver with the given dependencies.
// taskRepo is optional; pass nil if Tasks are not wired (tests).
func NewWikiDocumentResolver(
	docRepo repository.IWikiDocumentRepository,
	backupRepo repository.IWikiDocumentBackupRepository,
	operationRepo repository.IOperationRepository,
	userRepo repository.IUserRepository,
	visitRepo repository.IWikiDocumentVisitRepository,
	credRepo repository.ICredentialRepository,
	hashRepo repository.IHashRepository,
	hostRepo repository.IHostRepository,
	taskRepo repository.ITaskRepository,
	eventBus eventbus.IEventBus,
	presence *wiki.PresenceTracker,
	renderer MarkdownRenderer,
	drawings *wiki.DrawingFileRenderer,
	restorer BackupRestorer,
	writer MarkdownWriter,
) IWikiDocumentResolver {
	return &wikiDocumentResolver{
		docRepo:       docRepo,
		backupRepo:    backupRepo,
		operationRepo: operationRepo,
		userRepo:      userRepo,
		visitRepo:     visitRepo,
		credRepo:      credRepo,
		hashRepo:      hashRepo,
		hostRepo:      hostRepo,
		taskRepo:      taskRepo,
		eventBus:      eventBus,
		presence:      presence,
		renderer:      renderer,
		drawings:      drawings,
		restorer:      restorer,
		writer:        writer,
	}
}

// stampLastUpdated adds last_updated_by_id/last_updated_at to a $set map so
// every metadata mutation attributes the edit to the caller. Callers that use
// this inside an update path get "lastUpdatedBy" semantics matching the
// content-edit path written by Hocuspocus. Safe to call even if the caller's
// UserID is empty (in which case attribution is skipped and caller gets only
// the timestamp) — but that path only triggers when JWTAuth middleware was
// bypassed, which should not happen in protected routes.
func stampLastUpdated(updates map[string]interface{}, callerID uuid.UUID) {
	updates["last_updated_by_id"] = callerID
	updates["last_updated_at"] = time.Now().UTC()
}

// authorizeForOperation loads the operation and checks the caller's role.
func (r *wikiDocumentResolver) authorizeForOperation(ctx context.Context, operationID uuid.UUID, minRole models.OperationRole) error {
	op, err := gqlctx.LoadOperation(ctx, r.operationRepo, operationID)
	if err != nil {
		return fmt.Errorf("operation not found: %w", err)
	}
	return authorization.AuthorizeOperationRole(ctx, &op, minRole)
}

func (r *wikiDocumentResolver) wikiDocPayload(doc *models.WikiDocument) eventbus.WikiDocumentEventPayload {
	p := eventbus.WikiDocumentEventPayload{
		DocumentID:  doc.DocumentID.String(),
		OperationID: doc.OperationID.String(),
		Title:       doc.Title,
	}
	if doc.ParentDocumentID != nil {
		p.ParentDocumentID = doc.ParentDocumentID.String()
	}
	if doc.DeletedAt != nil {
		p.DeletedAt = doc.DeletedAt.Format(time.RFC3339)
	}
	return p
}

// --- Document mutations ---

func (r *wikiDocumentResolver) CreateWikiDocument(ctx context.Context, operationID string, input model.CreateWikiDocumentInput) (*models.WikiDocument, error) {
	auth := gqlctx.AuthFromContext(ctx)

	opUID, err := uuid.Parse(operationID)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}

	if err := r.authorizeForOperation(ctx, opUID, models.OperationRoleOperator); err != nil {
		return nil, err
	}

	// Validate title length
	if err := checkTitle(input.Title); err != nil {
		return nil, err
	}

	// A drawing's body is an Excalidraw scene written by the canvas over the
	// collaborative session, never Markdown handed to this mutation. Refuse the
	// combination rather than dropping the content silently — a caller that
	// sent prose for a drawing has misunderstood something, and an empty page
	// appearing instead would hide that.
	kind := models.WikiDocumentKindDocument
	if input.Kind != nil {
		kind = input.Kind.Or()
	}
	if kind.IsDrawing() && input.Content != nil && *input.Content != "" {
		return nil, fmt.Errorf("a drawing page cannot be created with Markdown content")
	}
	// Refused rather than dropped for the same reason: a drawing renders a
	// fixed glyph, so an icon sent for one would be stored and never shown —
	// except where a reader forgot to check the kind.
	if kind.FixedIconConflict(input.Emoji, input.Icon, input.Color) {
		return nil, models.ErrFixedIcon
	}

	// Validate content size
	content := ""
	if input.Content != nil {
		content = *input.Content
		if len(content) > maxContentSize {
			return nil, fmt.Errorf("content exceeds maximum size of 1 MB")
		}
	}

	// Validate nesting depth
	var (
		parentDocID *uuid.UUID
		pathIDs     []uuid.UUID
	)
	if input.ParentDocumentID != nil {
		pid, err := uuid.Parse(*input.ParentDocumentID)
		if err != nil {
			return nil, fmt.Errorf("invalid parent document ID: %w", err)
		}
		parentDocID = &pid

		// Verify parent exists and is in the same operation
		parent, err := r.docRepo.FindByID(ctx, pid)
		if err != nil {
			return nil, fmt.Errorf("parent document not found: %w", err)
		}
		if parent.OperationID != opUID {
			return nil, fmt.Errorf("parent document belongs to a different operation")
		}
		if parent.DeletedAt != nil {
			return nil, fmt.Errorf("cannot create child under a deleted document")
		}

		// Check nesting depth
		depth, err := r.docRepo.NestingDepth(ctx, pid)
		if err != nil {
			return nil, fmt.Errorf("failed to check nesting depth: %w", err)
		}
		if depth >= maxNestingDepth {
			return nil, fmt.Errorf("maximum nesting depth of %d levels exceeded", maxNestingDepth)
		}

		// Materialize the ancestor chain so scoped search is a single
		// multikey-index probe (see WikiDocument.PathIDs). Repo helper builds
		// the new slice without aliasing parent.PathIDs.
		pathIDs = repository.ComposePathIDs(parent.PathIDs, parent.DocumentID)
	} else {
		pathIDs = []uuid.UUID{}
	}

	callerUID, err := uuid.Parse(auth.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid caller ID: %w", err)
	}

	sortOrder := ""
	if input.SortOrder != nil {
		sortOrder = *input.SortOrder
	}

	emoji := ""
	if input.Emoji != nil {
		emoji = *input.Emoji
	}

	color := ""
	if input.Color != nil {
		color = *input.Color
	}

	icon := ""
	if input.Icon != nil {
		icon = *input.Icon
	}

	pageType := ""
	if input.PageType != nil {
		pageType = *input.PageType
	}

	var tags []string
	if len(input.Tags) > 0 {
		tags = input.Tags
	}

	var status models.WikiDocumentStatus
	if input.Status != nil {
		status = models.WikiDocumentStatus(strings.ToLower(string(*input.Status)))
		if !status.Valid() {
			return nil, fmt.Errorf("invalid status %q: must be draft, stable or deprecated", *input.Status)
		}
	}

	now := time.Now().UTC()
	doc := &models.WikiDocument{
		DocumentID:       uuid.New(),
		OperationID:      opUID,
		ParentDocumentID: parentDocID,
		PathIDs:          pathIDs,
		Title:            input.Title,
		TitleLower:       strings.ToLower(input.Title),
		Kind:             kind,
		Content:          content,
		PageType:         pageType,
		Tags:             tags,
		Status:           status,
		Emoji:            emoji,
		Color:            color,
		Icon:             icon,
		SortOrder:        sortOrder,
		CreatedByID:      callerUID,
		// Seed the attribution pair with the creator/now so a freshly created
		// doc renders "You created just now" instead of falling back to the
		// creator-only path reserved for legacy rows.
		LastUpdatedByID: &callerUID,
		LastUpdatedAt:   &now,
	}

	if err := r.docRepo.Create(ctx, doc); err != nil {
		return nil, fmt.Errorf("failed to create wiki document: %w", err)
	}

	r.eventBus.Publish(eventbus.NewWikiDocumentCreatedEvent(
		eventActor(auth), r.wikiDocPayload(doc),
	))

	return doc, nil
}

func (r *wikiDocumentResolver) UpdateWikiDocument(ctx context.Context, id string, input model.UpdateWikiDocumentInput) (*models.WikiDocument, error) {
	auth := gqlctx.AuthFromContext(ctx)

	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid document ID: %w", err)
	}

	doc, err := r.docRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}

	if err := r.authorizeForOperation(ctx, doc.OperationID, models.OperationRoleOperator); err != nil {
		return nil, err
	}

	if doc.Kind.FixedIconConflict(input.Emoji, input.Icon, input.Color) {
		return nil, models.ErrFixedIcon
	}

	updates := make(map[string]interface{})
	moved := false
	previousParentID := doc.ParentDocumentID

	if input.Title != nil {
		if err := checkTitle(*input.Title); err != nil {
			return nil, err
		}
		updates["title"] = *input.Title
		updates["title_lower"] = strings.ToLower(*input.Title)
	}
	if input.Emoji != nil {
		updates["emoji"] = *input.Emoji
	}
	if input.Color != nil {
		updates["color"] = *input.Color
	}
	if input.Icon != nil {
		updates["icon"] = *input.Icon
	}
	if input.SortOrder != nil {
		updates["sort_order"] = *input.SortOrder
	}
	if input.PageType != nil {
		updates["page_type"] = *input.PageType
	}
	if input.Tags != nil {
		updates["tags"] = input.Tags
	}
	if input.Status != nil {
		status := models.WikiDocumentStatus(strings.ToLower(string(*input.Status)))
		if !status.Valid() {
			return nil, fmt.Errorf("invalid status %q: must be draft, stable or deprecated", *input.Status)
		}
		updates["status"] = string(status)
	}

	// Reparent — only treated as a "move" if the new parent actually differs
	// from the current parent. A client that redundantly echoes the current
	// parent in the input must not trigger the cascade-rebuild or the moved
	// event.
	if input.ParentDocumentID != nil {
		newParentStr := *input.ParentDocumentID
		var newParent *uuid.UUID
		if newParentStr == "" {
			// Move to root
			newParent = nil
		} else {
			newParentUID, err := uuid.Parse(newParentStr)
			if err != nil {
				return nil, fmt.Errorf("invalid parent document ID: %w", err)
			}
			// Verify parent exists and is in the same operation
			parent, err := r.docRepo.FindByID(ctx, newParentUID)
			if err != nil {
				return nil, fmt.Errorf("parent document not found: %w", err)
			}
			if parent.OperationID != doc.OperationID {
				return nil, fmt.Errorf("parent document belongs to a different operation")
			}
			if parent.DeletedAt != nil {
				return nil, fmt.Errorf("cannot move under a deleted document")
			}
			// Prevent circular reference
			if newParentUID == doc.DocumentID {
				return nil, fmt.Errorf("cannot make a document its own parent")
			}
			// ...including under its own descendant, which would detach the
			// whole subtree from the tree and leave a parent cycle behind it.
			// The candidate parent's path_ids is its materialized ancestor
			// chain, so the check is a scan of a short slice rather than a
			// walk upward. The move dialog hides the subtree client-side; this
			// is the same rule where it cannot be bypassed.
			for _, ancestorID := range parent.PathIDs {
				if ancestorID == doc.DocumentID {
					return nil, fmt.Errorf("cannot move a document under its own descendant")
				}
			}
			// Check nesting depth
			depth, err := r.docRepo.NestingDepth(ctx, newParentUID)
			if err != nil {
				return nil, fmt.Errorf("failed to check nesting depth: %w", err)
			}
			if depth >= maxNestingDepth {
				return nil, fmt.Errorf("maximum nesting depth of %d levels exceeded", maxNestingDepth)
			}
			newParent = &newParentUID
		}

		if !sameParent(doc.ParentDocumentID, newParent) {
			if newParent == nil {
				updates["parent_document_id"] = nil
			} else {
				updates["parent_document_id"] = *newParent
			}
			moved = true
		}
	}

	if len(updates) == 0 {
		return &doc, nil
	}

	callerUID, err := uuid.Parse(auth.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid caller ID: %w", err)
	}
	stampLastUpdated(updates, callerUID)

	if err := r.docRepo.Update(ctx, &doc, updates); err != nil {
		return nil, fmt.Errorf("failed to update wiki document: %w", err)
	}

	// A reparent invalidates path_ids for the moved doc AND all descendants;
	// recompute before publishing the moved event so any downstream scoped
	// search sees consistent state. Best-effort recovery is via the startup
	// backfill if this fails mid-flight.
	if moved {
		if err := r.docRepo.RebuildPathIDsCascade(ctx, uid); err != nil {
			return nil, fmt.Errorf("failed to rebuild path_ids after move: %w", err)
		}
	}

	updated, err := r.docRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch updated document: %w", err)
	}

	// Publish exactly one event per mutation. Both Moved and Updated map to
	// EventActionUpdated on the wikiDocumentChanged subscription, so emitting
	// both made every actor refetch twice. Pick the more specific topic so
	// downstream subscribers can distinguish a reparent from a content edit.
	payload := r.wikiDocPayload(&updated)
	if moved {
		if previousParentID != nil {
			payload.PreviousParentDocumentID = previousParentID.String()
		}
		r.eventBus.Publish(eventbus.NewWikiDocumentMovedEvent(eventActor(auth), payload))
	} else {
		r.eventBus.Publish(eventbus.NewWikiDocumentUpdatedEvent(eventActor(auth), payload))
	}

	return &updated, nil
}

// rebalancedSortOrderAt computes a single-letter sortOrder for the i-th of
// `count` total siblings using the same A..z (65..122) bucketing the frontend
// uses in wiki-tree-helpers.ts. The mutation and the optimistic client math
// must agree byte-for-byte so a successful round trip leaves the cache
// consistent without a refetch.
func rebalancedSortOrderAt(index, count int) string {
	fraction := float64(index+1) / float64(count+1)
	return string(rune(65 + int(fraction*57)))
}

// ReorderWikiDocumentSiblings replaces the N-mutation rebalance loop the
// drag-and-drop UI used to fire on every drop. The client computes the final
// sibling order, including any document being moved in from another parent,
// and ships the full ordering. The server validates membership and nesting,
// rewrites sortOrders (and parents for incoming docs), and publishes one
// wikiDocumentChanged event per *affected parent bucket* — i.e. the target
// parent plus each unique previous parent. The frontend subscription
// invalidates exactly those buckets.
func (r *wikiDocumentResolver) ReorderWikiDocumentSiblings(
	ctx context.Context,
	input model.ReorderWikiDocumentSiblingsInput,
) ([]*models.WikiDocument, error) {
	auth := gqlctx.AuthFromContext(ctx)

	opUID, err := uuid.Parse(input.OperationID)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}
	if err := r.authorizeForOperation(ctx, opUID, models.OperationRoleOperator); err != nil {
		return nil, err
	}

	if len(input.OrderedIds) == 0 {
		return []*models.WikiDocument{}, nil
	}

	var targetParent *uuid.UUID
	if input.ParentDocumentID != nil && *input.ParentDocumentID != "" {
		pid, err := uuid.Parse(*input.ParentDocumentID)
		if err != nil {
			return nil, fmt.Errorf("invalid parent document ID: %w", err)
		}
		targetParent = &pid
	}

	// Reject duplicate ids up front — the rebalance math depends on each
	// position being unique.
	ids := make([]uuid.UUID, 0, len(input.OrderedIds))
	seen := make(map[uuid.UUID]struct{}, len(input.OrderedIds))
	for _, idStr := range input.OrderedIds {
		docUID, err := uuid.Parse(idStr)
		if err != nil {
			return nil, fmt.Errorf("invalid document ID %q: %w", idStr, err)
		}
		if _, dup := seen[docUID]; dup {
			return nil, fmt.Errorf("duplicate document ID in ordering: %s", idStr)
		}
		seen[docUID] = struct{}{}
		ids = append(ids, docUID)
	}

	// One read for every document and the target parent — this used to be a
	// query per document. The checks below only need each one's place in the
	// tree, so summaries do.
	lookup := ids
	if targetParent != nil {
		if _, listed := seen[*targetParent]; !listed {
			lookup = append(append(make([]uuid.UUID, 0, len(ids)+1), ids...), *targetParent)
		}
	}
	found, err := r.docRepo.FindSummariesByIDs(ctx, lookup)
	if err != nil {
		return nil, fmt.Errorf("failed to load documents: %w", err)
	}
	byID := make(map[uuid.UUID]models.WikiDocument, len(found))
	for i := range found {
		byID[found[i].DocumentID] = found[i]
	}

	if targetParent != nil {
		parent, ok := byID[*targetParent]
		if !ok {
			return nil, fmt.Errorf("parent document not found")
		}
		if parent.OperationID != opUID {
			return nil, fmt.Errorf("parent document belongs to a different operation")
		}
		if parent.DeletedAt != nil {
			return nil, fmt.Errorf("cannot reorder under a deleted document")
		}
	}

	docs := make([]models.WikiDocument, 0, len(ids))
	for _, id := range ids {
		doc, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("document not found: %s", id)
		}
		if doc.OperationID != opUID {
			return nil, fmt.Errorf("document %s belongs to a different operation", id)
		}
		if doc.DeletedAt != nil {
			return nil, fmt.Errorf("cannot reorder a trashed document: %s", id)
		}
		if targetParent != nil && *targetParent == doc.DocumentID {
			return nil, fmt.Errorf("cannot make a document its own parent")
		}
		docs = append(docs, doc)
	}

	// If reparenting any document, enforce nesting depth once (the new
	// parent's depth is the same for every incoming doc).
	if targetParent != nil {
		needsDepthCheck := false
		for i := range docs {
			if !sameParent(docs[i].ParentDocumentID, targetParent) {
				needsDepthCheck = true
				break
			}
		}
		if needsDepthCheck {
			depth, err := r.docRepo.NestingDepth(ctx, *targetParent)
			if err != nil {
				return nil, fmt.Errorf("failed to check nesting depth: %w", err)
			}
			if depth >= maxNestingDepth {
				return nil, fmt.Errorf("maximum nesting depth of %d levels exceeded", maxNestingDepth)
			}
		}
	}

	callerUID, err := uuid.Parse(auth.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid caller ID: %w", err)
	}

	// Pass 1: collect the updates that actually change something, and write
	// them in one ordered bulk write. Track which docs got reparented (so the
	// path_ids cascade only runs where needed) and which buckets lost
	// children (for the event fan-out).
	//
	// `sourceBuckets` keys: *uuid.UUID parent id, or nil sentinel for "root".
	// We store one representative doc per bucket so the published event
	// carries a real document for that bucket.
	count := len(docs)
	reparented := make([]uuid.UUID, 0)
	type bucketKey struct {
		id     uuid.UUID
		isRoot bool
	}
	sourceBuckets := make(map[bucketKey]uuid.UUID) // bucket -> representative doc id
	writes := make([]repository.DocumentUpdate, 0, count)
	for i := range docs {
		doc := &docs[i]
		newSort := rebalancedSortOrderAt(i, count)
		parentChanged := !sameParent(doc.ParentDocumentID, targetParent)
		sortChanged := doc.SortOrder != newSort
		if !parentChanged && !sortChanged {
			continue
		}

		updates := make(map[string]interface{})
		if sortChanged {
			updates["sort_order"] = newSort
		}
		if parentChanged {
			if targetParent == nil {
				updates["parent_document_id"] = nil
			} else {
				updates["parent_document_id"] = *targetParent
			}
			key := bucketKey{isRoot: true}
			if doc.ParentDocumentID != nil {
				key = bucketKey{id: *doc.ParentDocumentID}
			}
			if _, seen := sourceBuckets[key]; !seen {
				sourceBuckets[key] = doc.DocumentID
			}
			reparented = append(reparented, doc.DocumentID)
			// Reparenting is a meaningful edit; attribute it to the caller.
			// Sort-order-only changes (drag-to-resort within the same parent)
			// are bookkeeping and must not bump last_updated_*.
			stampLastUpdated(updates, callerUID)
		}
		writes = append(writes, repository.DocumentUpdate{DocumentID: doc.DocumentID, Set: updates})
	}
	if err := r.docRepo.BulkUpdate(ctx, opUID, writes); err != nil {
		return nil, fmt.Errorf("failed to reorder documents: %w", err)
	}

	// Pass 2: rebuild path_ids for each reparented subtree. Done after all
	// writes so descendants pick up the final parent chain.
	for _, id := range reparented {
		if err := r.docRepo.RebuildPathIDsCascade(ctx, id); err != nil {
			return nil, fmt.Errorf("failed to rebuild path_ids for %s: %w", id, err)
		}
	}

	// Pass 3: reload the docs, in one read, and return them in their final
	// order so the response (and the optimistic client cache) reflect
	// committed state.
	reloaded, err := r.docRepo.FindByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("failed to reload documents: %w", err)
	}
	resultsByID := make(map[uuid.UUID]*models.WikiDocument, len(reloaded))
	for i := range reloaded {
		resultsByID[reloaded[i].DocumentID] = &reloaded[i]
	}
	results := make([]*models.WikiDocument, 0, count)
	for _, id := range ids {
		doc, ok := resultsByID[id]
		if !ok {
			return nil, fmt.Errorf("failed to reload document %s", id)
		}
		results = append(results, doc)
	}

	// Fan out one event per *affected parent bucket*. Each event sets
	// `parentDocumentId` to the bucket id (empty for root) so the
	// subscription handler knows exactly which per-parent children cache to
	// drop. The event is an invalidation hint, not a single-doc state event
	// — the doc body in the payload exists only to keep the payload type
	// consistent with the single-doc update path.
	actor := eventActor(auth)

	r.publishBucketEvent(actor, results[0], targetParent)

	for bucket, repID := range sourceBuckets {
		rep := resultsByID[repID]
		var bucketID *uuid.UUID
		if !bucket.isRoot {
			b := bucket.id
			bucketID = &b
		}
		r.publishBucketEvent(actor, rep, bucketID)
	}

	return results, nil
}

// publishBucketEvent emits a single wikiDocumentChanged event whose
// `parentDocumentId` names the affected children bucket — `nil` for root,
// a uuid pointer otherwise. The doc fields come from `rep`, which only
// needs to belong to the same operation; the subscription uses the
// bucket id, not the doc, to invalidate caches.
func (r *wikiDocumentResolver) publishBucketEvent(
	actor eventbus.Actor,
	rep *models.WikiDocument,
	bucket *uuid.UUID,
) {
	p := r.wikiDocPayload(rep)
	if bucket == nil {
		p.ParentDocumentID = ""
	} else {
		p.ParentDocumentID = bucket.String()
	}
	r.eventBus.Publish(eventbus.NewWikiDocumentUpdatedEvent(actor, p))
}

func (r *wikiDocumentResolver) DeleteWikiDocument(ctx context.Context, id string) (bool, error) {
	auth := gqlctx.AuthFromContext(ctx)

	uid, err := uuid.Parse(id)
	if err != nil {
		return false, fmt.Errorf("invalid document ID: %w", err)
	}

	doc, err := r.docRepo.FindByID(ctx, uid)
	if err != nil {
		return false, fmt.Errorf("document not found: %w", err)
	}
	if doc.DeletedAt != nil {
		return false, fmt.Errorf("document is already in trash")
	}

	if err := r.authorizeForOperation(ctx, doc.OperationID, models.OperationRoleOperator); err != nil {
		return false, err
	}

	callerUID, err := uuid.Parse(auth.UserID)
	if err != nil {
		return false, fmt.Errorf("invalid caller ID: %w", err)
	}

	// Find all descendants for cascading soft-delete
	descendants, err := r.docRepo.FindDescendants(ctx, doc.OperationID, uid)
	if err != nil {
		return false, fmt.Errorf("failed to find descendants: %w", err)
	}

	// Create pre-delete safety backups for the document and all descendants
	allDocs := append([]models.WikiDocument{doc}, descendants...)
	for i := range allDocs {
		r.createSafetyBackup(ctx, &allDocs[i], callerUID, "Pre-delete snapshot")
	}

	// Soft-delete descendants
	if len(descendants) > 0 {
		descendantIDs := make([]uuid.UUID, len(descendants))
		for i, d := range descendants {
			descendantIDs[i] = d.DocumentID
		}
		if err := r.docRepo.SoftDeleteBatch(ctx, descendantIDs, callerUID); err != nil {
			return false, fmt.Errorf("failed to soft-delete descendants: %w", err)
		}
	}

	// Soft-delete the document itself
	if err := r.docRepo.SoftDelete(ctx, &doc, callerUID); err != nil {
		return false, fmt.Errorf("failed to soft-delete document: %w", err)
	}

	r.eventBus.Publish(eventbus.NewWikiDocumentSoftDeletedEvent(
		eventActor(auth), r.wikiDocPayload(&doc),
	))

	return true, nil
}

// DuplicateWikiDocument clones a document as a sibling immediately following
// the source. When withChildren is true the entire active subtree is cloned;
// trashed descendants are skipped (they stay in trash). The new root's title
// is prefixed "Copy of "; descendants keep their original titles. The sibling
// list under the source's parent is rebalanced so the duplicate sits right
// after the source in sortOrder. One create event is published for the root —
// frontend subscribers invalidate the parent's children bucket once and
// re-render the whole new subtree from one round trip.
func (r *wikiDocumentResolver) DuplicateWikiDocument(ctx context.Context, id string, withChildren *bool) (*models.WikiDocument, error) {
	auth := gqlctx.AuthFromContext(ctx)

	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid document ID: %w", err)
	}

	source, err := r.docRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}
	if source.DeletedAt != nil {
		return nil, fmt.Errorf("cannot duplicate a trashed document")
	}

	if err := r.authorizeForOperation(ctx, source.OperationID, models.OperationRoleOperator); err != nil {
		return nil, err
	}

	callerUID, err := uuid.Parse(auth.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid caller ID: %w", err)
	}

	cascade := withChildren != nil && *withChildren

	// "Copy of " prefix on the root only; descendants keep their original
	// titles.
	rootTitle := copyTitle(source.Title)

	now := time.Now().UTC()

	// Sibling shares the source's parent and therefore its ancestor chain.
	siblingPath := append([]uuid.UUID(nil), source.PathIDs...)

	rootDup := &models.WikiDocument{
		DocumentID:       uuid.New(),
		OperationID:      source.OperationID,
		ParentDocumentID: source.ParentDocumentID,
		PathIDs:          siblingPath,
		Title:            rootTitle,
		TitleLower:       strings.ToLower(rootTitle),
		// Kind travels with the body. ContentState is copied byte-for-byte, so
		// a drawing's scene arrives intact — but without the kind the copy
		// would be read as an empty prose page.
		Kind:                source.Kind,
		Content:             source.Content,
		ContentState:        source.ContentState,
		DrawingElementCount: source.DrawingElementCount,
		DrawingVersionSum:   source.DrawingVersionSum,
		Emoji:               source.Emoji,
		Color:               source.Color,
		Icon:                source.Icon,
		CreatedByID:         callerUID,
		LastUpdatedByID:     &callerUID,
		LastUpdatedAt:       &now,
	}

	rootDup.ClearFixedIcon()
	if err := r.docRepo.Create(ctx, rootDup); err != nil {
		return nil, fmt.Errorf("failed to create duplicate: %w", err)
	}

	if cascade {
		// BFS clone active descendants. Parents are always inserted before
		// children — Create's path_ids fallback reads from the just-written
		// parent if path_ids isn't pre-populated, but we pre-populate anyway
		// to keep the multikey index immediately accurate.
		idMap := map[uuid.UUID]uuid.UUID{source.DocumentID: rootDup.DocumentID}
		pathByNewID := map[uuid.UUID][]uuid.UUID{
			rootDup.DocumentID: repository.ComposePathIDs(rootDup.PathIDs, rootDup.DocumentID),
		}
		queue := []uuid.UUID{source.DocumentID}

		for len(queue) > 0 {
			oldParentID := queue[0]
			queue = queue[1:]
			newParentID := idMap[oldParentID]
			newParentPath := pathByNewID[newParentID]

			children, err := r.docRepo.FindChildDocuments(ctx, source.OperationID, oldParentID)
			if err != nil {
				return nil, fmt.Errorf("failed to fetch children of %s: %w", oldParentID, err)
			}

			// Pin parent id to a stack slot the loop won't overwrite — the new
			// child holds a pointer into it.
			parentID := newParentID
			for _, child := range children {
				newID := uuid.New()
				newChild := &models.WikiDocument{
					DocumentID:          newID,
					OperationID:         child.OperationID,
					ParentDocumentID:    &parentID,
					PathIDs:             append([]uuid.UUID(nil), newParentPath...),
					Title:               child.Title,
					TitleLower:          child.TitleLower,
					Kind:                child.Kind,
					Content:             child.Content,
					ContentState:        child.ContentState,
					DrawingElementCount: child.DrawingElementCount,
					DrawingVersionSum:   child.DrawingVersionSum,
					Emoji:               child.Emoji,
					Color:               child.Color,
					Icon:                child.Icon,
					SortOrder:           child.SortOrder,
					CreatedByID:         callerUID,
					LastUpdatedByID:     &callerUID,
					LastUpdatedAt:       &now,
				}

				newChild.ClearFixedIcon()
				if err := r.docRepo.Create(ctx, newChild); err != nil {
					return nil, fmt.Errorf("failed to clone descendant %s: %w", child.DocumentID, err)
				}

				idMap[child.DocumentID] = newID
				pathByNewID[newID] = repository.ComposePathIDs(newParentPath, newID)
				queue = append(queue, child.DocumentID)
			}
		}
	}

	// Rebalance the sibling order so the duplicate sits immediately after the
	// source. Reuses FindChildDocumentsWithCounts to cover both root-level
	// (parentDocumentID == nil) and nested cases in one call.
	siblings, _, err := r.docRepo.FindChildDocumentsWithCounts(ctx, source.OperationID, source.ParentDocumentID)
	if err != nil {
		return nil, fmt.Errorf("failed to load siblings for reorder: %w", err)
	}

	ordered := make([]models.WikiDocument, 0, len(siblings))
	for _, s := range siblings {
		if s.DocumentID == rootDup.DocumentID {
			// Skip the duplicate's current placement; we'll splice it in
			// right after the source below.
			continue
		}
		ordered = append(ordered, s)
		if s.DocumentID == source.DocumentID {
			ordered = append(ordered, *rootDup)
		}
	}

	total := len(ordered)
	for i, doc := range ordered {
		newSort := rebalancedSortOrderAt(i, total)
		if doc.SortOrder == newSort {
			continue
		}
		// Sort-order rebalance only — no last_updated stamp. Siblings weren't
		// edited by the caller; their position shifted to make room for the
		// duplicate.
		updates := map[string]interface{}{"sort_order": newSort}
		docCopy := doc
		if err := r.docRepo.Update(ctx, &docCopy, updates); err != nil {
			return nil, fmt.Errorf("failed to rebalance sibling %s: %w", doc.DocumentID, err)
		}
		if doc.DocumentID == rootDup.DocumentID {
			rootDup.SortOrder = newSort
		}
	}

	// One create event covers the whole new subtree — frontend subscribers
	// invalidate the parent bucket and refetch its children, which lazily pulls
	// in the duplicate's descendants on demand. Matches the cascade-delete
	// pattern (one event per root, not per descendant).
	r.eventBus.Publish(eventbus.NewWikiDocumentCreatedEvent(
		eventActor(auth), r.wikiDocPayload(rootDup),
	))

	reloaded, err := r.docRepo.FindByID(ctx, rootDup.DocumentID)
	if err != nil {
		return nil, fmt.Errorf("failed to reload duplicate: %w", err)
	}
	return &reloaded, nil
}

// InstantiateTemplate forks a template (any document flagged IsTemplate that
// the caller can read) into an operation's wiki tree. The new document's
// content is byte-copied from the template — Go never decodes the Y.js state,
// it just copies the bytes, which the Hocuspocus fetch() hook loads as a valid
// standalone document (see docs/checklists-feature-spec.md §16). The instance
// is an ordinary, non-template wiki document thereafter: independent CRDT, own
// children, searchable, and a later template edit never propagates to it.
func (r *wikiDocumentResolver) InstantiateTemplate(ctx context.Context, templateID string, targetOperationID string, parentDocumentID *string, title *string, emoji *string, icon *string, color *string) (*models.WikiDocument, error) {
	auth := gqlctx.AuthFromContext(ctx)

	templateUID, err := uuid.Parse(templateID)
	if err != nil {
		return nil, fmt.Errorf("invalid template ID: %w", err)
	}

	targetOpUID, err := uuid.Parse(targetOperationID)
	if err != nil {
		return nil, fmt.Errorf("invalid target operation ID: %w", err)
	}

	// Authorize the write target — the caller needs edit access where the
	// instance lands.
	if err := r.authorizeForOperation(ctx, targetOpUID, models.OperationRoleOperator); err != nil {
		return nil, err
	}

	// The source must be a live document flagged as a template.
	template, err := r.docRepo.FindByID(ctx, templateUID)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}
	if !template.IsTemplate {
		return nil, fmt.Errorf("document %s is not a template", templateID)
	}
	if template.DeletedAt != nil {
		return nil, fmt.Errorf("cannot instantiate a trashed template")
	}

	// Authorize *reading* the template: a caller may only fork templates they
	// can see (viewer role in the template's operation). Public templates are
	// readable by everyone (implicit operator ≥ viewer); operation-local
	// templates require viewer+ membership. App admins pass unconditionally.
	if err := r.authorizeForOperation(ctx, template.OperationID, models.OperationRoleViewer); err != nil {
		return nil, fmt.Errorf("not authorized to read template: %w", err)
	}

	// Validate the optional parent exactly as CreateWikiDocument does: it must
	// be a live document in the target operation, and within the depth cap.
	var (
		parentDocID *uuid.UUID
		pathIDs     []uuid.UUID
	)
	if parentDocumentID != nil {
		pid, err := uuid.Parse(*parentDocumentID)
		if err != nil {
			return nil, fmt.Errorf("invalid parent document ID: %w", err)
		}
		parentDocID = &pid

		parent, err := r.docRepo.FindByID(ctx, pid)
		if err != nil {
			return nil, fmt.Errorf("parent document not found: %w", err)
		}
		if parent.OperationID != targetOpUID {
			return nil, fmt.Errorf("parent document belongs to a different operation")
		}
		if parent.DeletedAt != nil {
			return nil, fmt.Errorf("cannot create child under a deleted document")
		}

		depth, err := r.docRepo.NestingDepth(ctx, pid)
		if err != nil {
			return nil, fmt.Errorf("failed to check nesting depth: %w", err)
		}
		if depth >= maxNestingDepth {
			return nil, fmt.Errorf("maximum nesting depth of %d levels exceeded", maxNestingDepth)
		}

		pathIDs = repository.ComposePathIDs(parent.PathIDs, parent.DocumentID)
	} else {
		pathIDs = []uuid.UUID{}
	}

	callerUID, err := uuid.Parse(auth.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid caller ID: %w", err)
	}

	// Instance name: the operator-supplied title when given, else the template's.
	instanceTitle := template.Title
	if title != nil {
		if trimmed := strings.TrimSpace(*title); trimmed != "" {
			instanceTitle = trimmed
		}
	}
	if err := checkTitle(instanceTitle); err != nil {
		return nil, err
	}

	// Icon: inherit each glyph from the template unless the operator overrode it
	// in the create dialog. A non-nil arg wins (including an explicit "" to clear
	// that glyph), nil inherits — so the forked instance can carry its own icon.
	// A drawing template forks into a drawing, whose icon is fixed: an explicit
	// override is refused like on create, and whatever the template itself
	// carries is cleared below.
	if template.Kind.FixedIconConflict(emoji, icon, color) {
		return nil, models.ErrFixedIcon
	}
	instanceEmoji := strDerefOr(emoji, template.Emoji)
	instanceIcon := strDerefOr(icon, template.Icon)
	instanceColor := strDerefOr(color, template.Color)

	now := time.Now().UTC()
	instance := &models.WikiDocument{
		DocumentID:       uuid.New(),
		OperationID:      targetOpUID,
		ParentDocumentID: parentDocID,
		PathIDs:          pathIDs,
		Title:            instanceTitle,
		TitleLower:       strings.ToLower(instanceTitle),
		// Copy both content projections. Content (Markdown) makes the instance
		// searchable before anyone opens it; ContentState (Y.js bytes) is the
		// editable CRDT seed. append(nil, …) so neither aliases the template.
		// Kind comes along too: a drawing template forks into a drawing, and
		// for one of those the Markdown copy above is an empty string doing
		// nothing — the scene rides entirely in ContentState.
		Kind:         template.Kind,
		Content:      template.Content,
		ContentState: append([]byte(nil), template.ContentState...),
		Emoji:        instanceEmoji,
		Color:        instanceColor,
		Icon:         instanceIcon,
		// Provenance + a pre-open-correct coverage bar. The instance is a
		// byte-for-byte copy of the template body, so its checklist items — and
		// thus these counts — are identical. Copying them (rather than waiting
		// for the sidecar's first reprojection) means the coverage bar renders
		// correctly the moment the instance opens, with no 0/0 flash. Total is
		// what gates whether the bar shows at all, so it must be copied too.
		SourceTemplateID:  &templateUID,
		ChecklistTotal:    template.ChecklistTotal,
		ChecklistRequired: template.ChecklistRequired,
		ChecklistAnswered: template.ChecklistAnswered,
		// Same reasoning for a drawing template: the instance is a byte-copy of
		// the scene, so it has exactly the same elements. Copying the counts
		// means hasContent is right before the sidecar ever reprojects — without
		// it a forked drawing reads as an empty page until somebody opens it.
		DrawingElementCount: template.DrawingElementCount,
		DrawingVersionSum:   template.DrawingVersionSum,
		PageType:            template.PageType,
		Tags:                append([]string(nil), template.Tags...),
		Status:              template.Status,
		CreatedByID:         callerUID,
		LastUpdatedByID:     &callerUID,
		LastUpdatedAt:       &now,
	}

	instance.ClearFixedIcon()
	if err := r.docRepo.Create(ctx, instance); err != nil {
		return nil, fmt.Errorf("failed to create template instance: %w", err)
	}

	r.eventBus.Publish(eventbus.NewWikiDocumentCreatedEvent(
		eventActor(auth), r.wikiDocPayload(instance),
	))

	return instance, nil
}

// SetWikiDocumentTemplate flags or unflags a document as a reusable template.
// The caller needs operator (edit) access to the document's operation — the
// same bar as any metadata edit. The is_template flag is the sole marker that a
// document is forkable via InstantiateTemplate; toggling it off simply removes
// the document from the create-from-template picker and never touches its body.
func (r *wikiDocumentResolver) SetWikiDocumentTemplate(ctx context.Context, id string, isTemplate bool) (*models.WikiDocument, error) {
	auth := gqlctx.AuthFromContext(ctx)

	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid document ID: %w", err)
	}

	doc, err := r.docRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}
	if doc.DeletedAt != nil {
		return nil, fmt.Errorf("cannot change the template flag on a trashed document")
	}

	if err := r.authorizeForOperation(ctx, doc.OperationID, models.OperationRoleOperator); err != nil {
		return nil, err
	}

	// No-op when the flag already matches — skip the write and the event so a
	// redundant toggle doesn't churn last_updated_* or fan out an invalidation.
	if doc.IsTemplate == isTemplate {
		return &doc, nil
	}

	callerUID, err := uuid.Parse(auth.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid caller ID: %w", err)
	}

	updates := map[string]interface{}{"is_template": isTemplate}
	stampLastUpdated(updates, callerUID)
	if err := r.docRepo.Update(ctx, &doc, updates); err != nil {
		return nil, fmt.Errorf("failed to update template flag: %w", err)
	}

	updated, err := r.docRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch updated document: %w", err)
	}

	r.eventBus.Publish(eventbus.NewWikiDocumentUpdatedEvent(
		eventActor(auth), r.wikiDocPayload(&updated),
	))

	return &updated, nil
}

func (r *wikiDocumentResolver) RestoreWikiDocument(ctx context.Context, id string, cascade *bool) (*models.WikiDocument, error) {
	auth := gqlctx.AuthFromContext(ctx)

	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid document ID: %w", err)
	}

	doc, err := r.docRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}
	if doc.DeletedAt == nil {
		return nil, fmt.Errorf("document is not in trash")
	}

	if err := r.authorizeForOperation(ctx, doc.OperationID, models.OperationRoleOperator); err != nil {
		return nil, err
	}

	// Pick where the restored doc should land. If the original parent is
	// alive, keep it there. Otherwise walk up and re-home under the nearest
	// still-alive ancestor — falling back to root when the whole chain is
	// gone (trashed or hard-deleted). Without this, restoring into a trashed
	// branch would hide the doc from the tree since trashed ancestors aren't
	// rendered.
	callerUID, err := uuid.Parse(auth.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid caller ID: %w", err)
	}

	if doc.ParentDocumentID != nil {
		newParent, err := r.resolveRestoreParent(ctx, &doc)
		if err != nil {
			return nil, err
		}
		if !sameParent(doc.ParentDocumentID, newParent) {
			updates := map[string]interface{}{"parent_document_id": nil}
			if newParent != nil {
				updates["parent_document_id"] = *newParent
			}
			stampLastUpdated(updates, callerUID)
			if err := r.docRepo.Update(ctx, &doc, updates); err != nil {
				return nil, fmt.Errorf("failed to reparent for restore: %w", err)
			}
			// Restore-time reparent invalidates path_ids for the doc and its
			// (still-trashed at this moment) descendants. Rebuild so the
			// search-scope multikey query reflects the new home immediately.
			if err := r.docRepo.RebuildPathIDsCascade(ctx, uid); err != nil {
				return nil, fmt.Errorf("failed to rebuild path_ids after restore-reparent: %w", err)
			}
		}
	}

	if err := r.docRepo.Restore(ctx, &doc); err != nil {
		return nil, fmt.Errorf("failed to restore document: %w", err)
	}
	// Restore() writes only deleted_at/deleted_by_id — also touch the
	// attribution pair so the restorer is credited with the update.
	stamp := map[string]interface{}{}
	stampLastUpdated(stamp, callerUID)
	if err := r.docRepo.Update(ctx, &doc, stamp); err != nil {
		return nil, fmt.Errorf("failed to stamp last updated on restore: %w", err)
	}

	// Cascade restore: bring back every still-trashed descendant in one
	// batch update. Mirrors DeleteWikiDocument's cascade-delete pattern,
	// which only publishes one event for the root — frontend subscribers
	// invalidate the whole tree on a single restore event, so per-descendant
	// events would just duplicate that work.
	if cascade != nil && *cascade {
		descendants, err := r.docRepo.FindTrashedDescendants(ctx, doc.OperationID, uid)
		if err != nil {
			return nil, fmt.Errorf("failed to find trashed descendants: %w", err)
		}
		if len(descendants) > 0 {
			cascadedIDs := make([]uuid.UUID, len(descendants))
			for i := range descendants {
				cascadedIDs[i] = descendants[i].DocumentID
			}
			if err := r.docRepo.RestoreBatch(ctx, cascadedIDs, callerUID); err != nil {
				return nil, fmt.Errorf("failed to cascade-restore descendants: %w", err)
			}
		}
	}

	restored, err := r.docRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch restored document: %w", err)
	}

	r.eventBus.Publish(eventbus.NewWikiDocumentRestoredEvent(
		eventActor(auth), r.wikiDocPayload(&restored),
	))

	return &restored, nil
}

// resolveRestoreParent returns the document ID the restored doc should be
// parented under: the nearest still-alive ancestor (walking from the original
// parent upward), or nil meaning restore to root. Assumes doc.ParentDocumentID
// is non-nil; callers skip this for root docs.
func (r *wikiDocumentResolver) resolveRestoreParent(ctx context.Context, doc *models.WikiDocument) (*uuid.UUID, error) {
	chain, err := r.docRepo.FindAncestors(ctx, *doc.ParentDocumentID)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve restore parent: %w", err)
	}
	// Chain is root→leaf and includes the original parent as the last entry.
	// Walk leaf→root so we prefer the closest live ancestor.
	for i := len(chain) - 1; i >= 0; i-- {
		a := chain[i]
		if a.OperationID != doc.OperationID {
			break // defensive: parent chain must stay inside the operation
		}
		if a.DeletedAt == nil {
			id := a.DocumentID
			return &id, nil
		}
	}
	return nil, nil // no live ancestor — restore to root
}

// sameParent reports whether two nullable parent IDs point at the same doc,
// so the restore flow can skip an Update when no reparenting is needed.
func sameParent(a *uuid.UUID, b *uuid.UUID) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func (r *wikiDocumentResolver) PermanentlyDeleteWikiDocument(ctx context.Context, id string) (bool, error) {
	auth := gqlctx.AuthFromContext(ctx)

	uid, err := uuid.Parse(id)
	if err != nil {
		return false, fmt.Errorf("invalid document ID: %w", err)
	}

	doc, err := r.docRepo.FindByID(ctx, uid)
	if err != nil {
		return false, fmt.Errorf("document not found: %w", err)
	}
	if doc.DeletedAt == nil {
		return false, fmt.Errorf("document must be in trash before permanent deletion")
	}

	if err := r.authorizeForOperation(ctx, doc.OperationID, models.OperationRoleAdmin); err != nil {
		return false, err
	}

	// Delete all backups for this document
	if err := r.backupRepo.DeleteByDocumentID(ctx, uid); err != nil {
		return false, fmt.Errorf("failed to delete backups: %w", err)
	}

	// Cascade visit history rows pointing at this doc — once the doc is
	// hard-deleted no user should see it as a ghost in their history.
	if err := r.visitRepo.DeleteByDocumentID(ctx, uid); err != nil {
		return false, fmt.Errorf("failed to delete visit history: %w", err)
	}

	if err := r.docRepo.HardDelete(ctx, &doc); err != nil {
		return false, fmt.Errorf("failed to permanently delete document: %w", err)
	}

	// Strip this doc's id from every task's wiki_references array in the
	// operation. Best-effort: a failed pull leaves a dangling pointer that
	// the task field resolver silently drops at read time.
	if r.taskRepo != nil {
		if err := r.taskRepo.PullWikiReference(ctx, doc.OperationID, doc.DocumentID); err != nil {
			logger.From(ctx).Warn("cleanup of task wiki references failed",
				zap.String("document_id", doc.DocumentID.String()),
				zap.Error(err),
			)
		}
	}

	r.eventBus.Publish(eventbus.NewWikiDocumentHardDeletedEvent(
		eventActor(auth), r.wikiDocPayload(&doc),
	))

	return true, nil
}

// emptyTrashChunk bounds the id lists the trash sweep sends per statement. A
// whole trash in one $in works, but makes a query document megabytes long;
// a thousand keeps each one small and still costs a handful of round trips.
const emptyTrashChunk = 1000

func (r *wikiDocumentResolver) EmptyWikiDocumentTrash(ctx context.Context, operationID string) (bool, error) {
	auth := gqlctx.AuthFromContext(ctx)

	opUID, err := uuid.Parse(operationID)
	if err != nil {
		return false, fmt.Errorf("invalid operation ID: %w", err)
	}

	if err := r.authorizeForOperation(ctx, opUID, models.OperationRoleAdmin); err != nil {
		return false, err
	}

	// Ids only, and all of them: the sweep used to load up to 10,000 whole
	// documents, and past that cap cleaned up after none of the rest while
	// still deleting them.
	ids, err := r.docRepo.FindTrashedIDs(ctx, opUID)
	if err != nil {
		return false, fmt.Errorf("failed to find trashed documents: %w", err)
	}
	if len(ids) == 0 {
		return true, nil
	}

	// Each chunk costs four round trips however many documents it names,
	// where this used to cost two per document. The set read above is the
	// set deleted: a document trashed while this runs stays in the trash
	// with its backups, instead of being purged without them.
	for chunk := range slices.Chunk(ids, emptyTrashChunk) {
		if err := r.backupRepo.DeleteByDocumentIDs(ctx, chunk); err != nil {
			return false, fmt.Errorf("failed to delete backups: %w", err)
		}
		if err := r.visitRepo.DeleteByDocumentIDs(ctx, chunk); err != nil {
			return false, fmt.Errorf("failed to delete visit history: %w", err)
		}
		if err := r.docRepo.HardDeleteTrashedByIDs(ctx, opUID, chunk); err != nil {
			return false, fmt.Errorf("failed to empty trash: %w", err)
		}
		// Strip the purged ids from every task's wiki_references in the
		// operation. Best-effort — surviving stale pointers are pruned at read.
		if r.taskRepo != nil {
			if err := r.taskRepo.PullWikiReferences(ctx, opUID, chunk); err != nil {
				logger.From(ctx).Warn("cleanup of task wiki references failed",
					zap.Int("documents", len(chunk)),
					zap.Error(err),
				)
			}
		}
	}

	r.eventBus.Publish(eventbus.NewWikiDocumentHardDeletedEvent(
		eventActor(auth), eventbus.WikiDocumentEventPayload{
			OperationID: operationID,
		},
	))

	return true, nil
}

// --- Backup mutations ---

func (r *wikiDocumentResolver) CreateWikiDocumentBackup(ctx context.Context, documentID string, description *string) (*models.WikiDocumentBackup, error) {
	auth := gqlctx.AuthFromContext(ctx)

	docUID, err := uuid.Parse(documentID)
	if err != nil {
		return nil, fmt.Errorf("invalid document ID: %w", err)
	}

	doc, err := r.docRepo.FindByID(ctx, docUID)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}

	if err := r.authorizeForOperation(ctx, doc.OperationID, models.OperationRoleOperator); err != nil {
		return nil, err
	}

	callerUID, err := uuid.Parse(auth.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid caller ID: %w", err)
	}

	desc := ""
	if description != nil {
		desc = *description
	}

	backup := &models.WikiDocumentBackup{
		BackupID:     uuid.New(),
		DocumentID:   doc.DocumentID,
		OperationID:  doc.OperationID,
		Title:        doc.Title,
		Kind:         doc.Kind,
		Content:      doc.Content,
		ContentState: doc.ContentState,
		Trigger:      models.WikiDocumentBackupTriggerManual,
		Description:  desc,
		CreatedByID:  callerUID,
	}
	backup.IndexReferences(doc.ImageReferences, doc.FileReferences)

	if err := r.backupRepo.Create(ctx, backup); err != nil {
		return nil, fmt.Errorf("failed to create backup: %w", err)
	}

	// Update lastBackupAt
	now := time.Now().UTC()
	_ = r.docRepo.Update(ctx, &doc, map[string]interface{}{"last_backup_at": now})

	return backup, nil
}

func (r *wikiDocumentResolver) RestoreWikiDocumentBackup(ctx context.Context, documentID string, backupID string) (*models.WikiDocument, error) {
	auth := gqlctx.AuthFromContext(ctx)

	docUID, err := uuid.Parse(documentID)
	if err != nil {
		return nil, fmt.Errorf("invalid document ID: %w", err)
	}

	backupUID, err := uuid.Parse(backupID)
	if err != nil {
		return nil, fmt.Errorf("invalid backup ID: %w", err)
	}

	doc, err := r.docRepo.FindByID(ctx, docUID)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}

	if err := r.authorizeForOperation(ctx, doc.OperationID, models.OperationRoleOperator); err != nil {
		return nil, err
	}

	backup, err := r.backupRepo.FindByID(ctx, backupUID)
	if err != nil {
		return nil, fmt.Errorf("backup not found: %w", err)
	}
	if backup.DocumentID != docUID {
		return nil, fmt.Errorf("backup does not belong to this document")
	}

	callerUID, err := uuid.Parse(auth.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid caller ID: %w", err)
	}

	// A copy of the row is saved before anything is overwritten, and the
	// restore is refused if it cannot be. The safety copy used to be built
	// only afterwards, from the sidecar's answer, and saved best-effort — so
	// a response that failed to decode, or a backup insert that failed, left
	// a restored page with no way back and an error saying nothing happened.
	guard, err := r.saveSafetyBackup(ctx, &doc, callerUID, "Pre-restore snapshot")
	if err != nil {
		return nil, fmt.Errorf("failed to save a pre-restore snapshot, so nothing was restored: %w", err)
	}

	if r.restorer != nil {
		// Through the live room, never over the row: a loaded room writes its
		// own state back on the next store, and a browser reconnecting with
		// newer state merges everything written since the backup back in.
		// See RestoreDrawing and RestoreDocument. A sidecar that cannot be
		// reached fails the restore rather than falling back to the row
		// write, which would report success for a restore that does not
		// stick.
		var before []byte
		var beforeContent string
		var beforeImages, beforeFiles []string
		if doc.Kind.IsDrawing() {
			restored, err := r.restorer.RestoreDrawing(ctx, documentID, backup.ContentState, callerUID.String())
			if err != nil {
				return nil, fmt.Errorf("failed to restore the drawing from backup: %w", err)
			}
			before, beforeContent = restored.PreviousState, restored.PreviousContent
			beforeImages, beforeFiles = restored.PreviousImageReferences, restored.PreviousFileReferences
		} else {
			restored, err := r.restorer.RestoreDocument(ctx, documentID, backup.ContentState, backup.Content, callerUID.String())
			if err != nil {
				return nil, fmt.Errorf("failed to restore the page from backup: %w", err)
			}
			before, beforeContent = restored.PreviousState, restored.PreviousContent
			beforeImages, beforeFiles = restored.PreviousImageReferences, restored.PreviousFileReferences
		}
		// The safety copy is the room as it stood just before the restore,
		// which the sidecar read inside the same transaction. The row would
		// do too, but it can be a debounce window behind the screen.
		snapshot := doc
		snapshot.ContentState = before
		snapshot.Content = beforeContent
		// The room's own answer, with the row's added: the room may hold an
		// image the row has not been told about yet, and keeping one the
		// snapshot does not use costs a blob, where missing one costs the
		// picture on a later restore.
		snapshot.ImageReferences = unionIDs(doc.ImageReferences, beforeImages)
		snapshot.FileReferences = unionIDs(doc.FileReferences, beforeFiles)
		// The room's copy supersedes the row's, which is dropped once the
		// room's is safely stored. If it cannot be stored, the row's stays.
		if _, err := r.saveSafetyBackup(ctx, &snapshot, callerUID, "Pre-restore snapshot"); err == nil {
			_ = r.backupRepo.Delete(ctx, guard)
		}
	} else {
		// Restore content from backup (writes both content and content_state)
		if err := r.docRepo.RestoreFromBackup(ctx, docUID, backup.Content, backup.ContentState); err != nil {
			return nil, fmt.Errorf("failed to restore from backup: %w", err)
		}
	}

	// Also restore the title and attribute the restore to the caller.
	titleUpdates := map[string]interface{}{
		"title":       backup.Title,
		"title_lower": strings.ToLower(backup.Title),
	}
	stampLastUpdated(titleUpdates, callerUID)
	_ = r.docRepo.Update(ctx, &doc, titleUpdates)

	restored, err := r.docRepo.FindByID(ctx, docUID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch restored document: %w", err)
	}

	r.eventBus.Publish(eventbus.NewWikiDocumentUpdatedEvent(
		eventActor(auth), r.wikiDocPayload(&restored),
	))

	return &restored, nil
}

func (r *wikiDocumentResolver) DeleteWikiDocumentBackup(ctx context.Context, id string) (bool, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return false, fmt.Errorf("invalid backup ID: %w", err)
	}

	backup, err := r.backupRepo.FindByID(ctx, uid)
	if err != nil {
		return false, fmt.Errorf("backup not found: %w", err)
	}

	if err := r.authorizeForOperation(ctx, backup.OperationID, models.OperationRoleAdmin); err != nil {
		return false, err
	}

	if err := r.backupRepo.Delete(ctx, &backup); err != nil {
		return false, fmt.Errorf("failed to delete backup: %w", err)
	}

	return true, nil
}

// --- Document queries ---

func (r *wikiDocumentResolver) WikiDocument(ctx context.Context, id string) (*models.WikiDocument, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid document ID: %w", err)
	}

	doc, err := r.docRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}

	if err := r.authorizeForOperation(ctx, doc.OperationID, models.OperationRoleViewer); err != nil {
		return nil, err
	}

	return &doc, nil
}

func (r *wikiDocumentResolver) WikiDocuments(ctx context.Context, operationID string, parentDocumentID *string, search *string, sort *model.WikiDocumentSortField, first *int, after *string, last *int, before *string) (*model.WikiDocumentConnection, error) {
	opUID, err := uuid.Parse(operationID)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}

	if err := r.authorizeForOperation(ctx, opUID, models.OperationRoleViewer); err != nil {
		return nil, err
	}

	args, err := pagination.ParseArgs(first, after, last, before)
	if err != nil {
		return nil, fmt.Errorf("invalid pagination args: %w", err)
	}

	filter := repository.WikiDocumentFilter{Trashed: false}
	if parentDocumentID != nil {
		pid, err := uuid.Parse(*parentDocumentID)
		if err != nil {
			return nil, fmt.Errorf("invalid parent document ID: %w", err)
		}
		filter.ParentDocumentID = &pid
	}
	if search != nil {
		trimmed, err := searchQuery(*search)
		if err != nil {
			return nil, err
		}
		filter.Search = trimmed
	}
	if sort != nil && *sort == model.WikiDocumentSortFieldUpdatedAt {
		filter.Sort = repository.SortByLastUpdatedAt
	}

	total, err := countIfSelected(ctx, func() (int64, error) { return r.docRepo.CountByOperationID(ctx, opUID, filter) })
	if err != nil {
		return nil, fmt.Errorf("failed to count documents: %w", err)
	}

	docs, err := r.docRepo.FindByOperationIDWithCursor(ctx, opUID, filter, args.Cursor, args.Limit+1, args.Forward)
	if err != nil {
		return nil, fmt.Errorf("failed to list documents: %w", err)
	}

	// Bulk-preload the per-page ancestor crumbs into the request-scoped loader
	// so the field resolver becomes a map walk over PathIDs instead of one
	// upward chain traversal per row. PathIDs is the materialized
	// root→immediate-parent chain on each doc; the union across the page is
	// the exact set of ancestor rows we need to fetch.
	if loader := WikiTreeLoaderFromContext(ctx); loader != nil && len(docs) > 0 {
		preloadAncestorEntries(ctx, loader, r.docRepo, docs, opUID)
	}

	edges, pageInfo := pagination.BuildEdges(docs, args,
		func(d *models.WikiDocument) string {
			// Cursor encodes the timestamp from the sort column so pagination
			// stays correct in both sort modes. The encoded shape is identical;
			// the resolver/repo agree on the field via filter.Sort.
			cursorTime := d.CreateAt
			if filter.Sort == repository.SortByLastUpdatedAt && d.LastUpdatedAt != nil {
				cursorTime = *d.LastUpdatedAt
			}
			return pagination.EncodeCursor(cursorTime, d.Id)
		},
		func(d *models.WikiDocument, cursor string) *model.WikiDocumentEdge {
			return &model.WikiDocumentEdge{Node: d, Cursor: cursor}
		})

	return &model.WikiDocumentConnection{
		Edges:      edges,
		PageInfo:   &pageInfo,
		TotalCount: int(total),
	}, nil
}

// WikiSearch runs a ranked text search over wiki documents within an operation.
// Short queries (<2 chars) use the title_lower prefix index for instant-feedback
// palette UX; longer queries hit the MongoDB text index with score-based ranking.
// Offset is clamped to MaxSearchOffset at the repository layer.
func (r *wikiDocumentResolver) WikiSearch(
	ctx context.Context,
	operationID string,
	scope *string,
	query string,
	offset *int,
	limit *int,
) (*model.WikiSearchConnection, error) {
	opUID, err := uuid.Parse(operationID)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}

	if err := r.authorizeForOperation(ctx, opUID, models.OperationRoleViewer); err != nil {
		return nil, err
	}

	trimmed, err := searchQuery(query)
	if err != nil {
		return nil, err
	}

	var scopeUID *uuid.UUID
	if scope != nil && *scope != "" {
		p, err := uuid.Parse(*scope)
		if err != nil {
			return nil, fmt.Errorf("invalid scope document ID: %w", err)
		}
		scopeUID = &p
	}

	var off, lim int64 = 0, 20
	if offset != nil && *offset > 0 {
		off = int64(*offset)
	}
	if limit != nil && *limit > 0 {
		if *limit > pagination.MaxPageSize {
			return nil, apierr.BadInput("limit is %d at most", pagination.MaxPageSize)
		}
		lim = int64(*limit)
	}

	hits, total, err := r.docRepo.SearchByOperationID(ctx, opUID, scopeUID, trimmed, off, lim)
	if err != nil {
		return nil, fmt.Errorf("failed to search wiki documents: %w", err)
	}

	out := make([]*model.WikiSearchHit, len(hits))
	for i := range hits {
		doc := hits[i].Doc
		ranges := make([]*model.WikiSearchMatchRange, len(hits[i].MatchRanges))
		for j, rg := range hits[i].MatchRanges {
			ranges[j] = &model.WikiSearchMatchRange{Start: rg[0], End: rg[1]}
		}
		out[i] = &model.WikiSearchHit{
			Document:    &doc,
			Snippet:     hits[i].Snippet,
			MatchRanges: ranges,
			Score:       hits[i].Score,
		}
	}

	// The cursor is the offset the next page starts at.
	next, from := "", ""
	if off+int64(len(hits)) < total {
		next = strconv.FormatInt(off+int64(len(hits)), 10)
	}
	if off > 0 {
		from = strconv.FormatInt(off, 10)
	}
	return &model.WikiSearchConnection{
		Nodes:      out,
		PageInfo:   forwardPage(next, from),
		TotalCount: int(total),
	}, nil
}

func (r *wikiDocumentResolver) WikiDocumentTags(ctx context.Context, operationID string) ([]*model.WikiTagCount, error) {
	opUID, err := uuid.Parse(operationID)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}
	if err := r.authorizeForOperation(ctx, opUID, models.OperationRoleViewer); err != nil {
		return nil, err
	}
	rows, err := r.docRepo.AggregateTagCounts(ctx, opUID)
	if err != nil {
		return nil, fmt.Errorf("failed to aggregate tags: %w", err)
	}
	out := make([]*model.WikiTagCount, len(rows))
	for i, row := range rows {
		out[i] = &model.WikiTagCount{Tag: row.Tag, Count: row.Count}
	}
	return out, nil
}

func (r *wikiDocumentResolver) WikiDocumentPageTypes(ctx context.Context, operationID string) ([]*model.WikiPageTypeCount, error) {
	opUID, err := uuid.Parse(operationID)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}
	if err := r.authorizeForOperation(ctx, opUID, models.OperationRoleViewer); err != nil {
		return nil, err
	}
	rows, err := r.docRepo.AggregatePageTypeCounts(ctx, opUID)
	if err != nil {
		return nil, fmt.Errorf("failed to aggregate page types: %w", err)
	}
	out := make([]*model.WikiPageTypeCount, len(rows))
	for i, row := range rows {
		out[i] = &model.WikiPageTypeCount{PageType: row.PageType, Count: row.Count}
	}
	return out, nil
}

func (r *wikiDocumentResolver) WikiDocumentTree(ctx context.Context, operationID string) ([]*models.WikiDocument, error) {
	opUID, err := uuid.Parse(operationID)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}

	if err := r.authorizeForOperation(ctx, opUID, models.OperationRoleViewer); err != nil {
		return nil, err
	}

	// The pages' bodies only when a field asks for one (content, excerpt,
	// hasContent); never the editor's state, which no field reads.
	var docs []models.WikiDocument
	if selectsAny(ctx, "content", "excerpt", "hasContent") {
		docs, err = r.docRepo.FindBodiesByOperationID(ctx, opUID)
	} else {
		docs, err = r.docRepo.FindSummariesByOperationID(ctx, opUID, false)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to fetch document tree: %w", err)
	}

	// Derive child counts from the flat list in memory — no extra round trips.
	// Stashed in the per-request loader so the WikiDocument.childCount field
	// resolver returns map lookups instead of N+1 Count() calls.
	counts := make(map[uuid.UUID]int, len(docs))
	for _, d := range docs {
		if d.ParentDocumentID != nil {
			counts[*d.ParentDocumentID]++
		}
	}
	WikiTreeLoaderFromContext(ctx).SetAllChildCounts(counts)

	ptrs := make([]*models.WikiDocument, len(docs))
	for i := range docs {
		ptrs[i] = &docs[i]
	}

	return ptrs, nil
}

// WikiTemplates returns the active documents flagged isTemplate in the
// operation, sorted by title. Backs the create-from-template picker: instead
// of fetching the whole document tree and filtering client-side, this returns
// just the templates via the {operation_id, is_template} partial index, so the
// cost scales with template count rather than total document count.
//
// childCount is not needed by the picker (templates render as flat rows), so
// unlike WikiDocumentTree this does not seed the child-count loader — the
// field resolver falls back to its own lookup for any consumer that reads it.
func (r *wikiDocumentResolver) WikiTemplates(ctx context.Context, operationID string) ([]*models.WikiDocument, error) {
	opUID, err := uuid.Parse(operationID)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}

	if err := r.authorizeForOperation(ctx, opUID, models.OperationRoleViewer); err != nil {
		return nil, err
	}

	docs, err := r.docRepo.FindTemplatesByOperationID(ctx, opUID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch templates: %w", err)
	}

	ptrs := make([]*models.WikiDocument, len(docs))
	for i := range docs {
		ptrs[i] = &docs[i]
	}
	return ptrs, nil
}

// WikiDocumentMarkdown renders one document's body as Markdown for export.
//
// Authorized at viewer level, the same as reading the page — this returns what
// the reader can already see, in a different shape.
func (r *wikiDocumentResolver) WikiDocumentMarkdown(ctx context.Context, id string) (string, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return "", fmt.Errorf("invalid document ID: %w", err)
	}

	doc, err := r.docRepo.FindByID(ctx, uid)
	if err != nil {
		return "", fmt.Errorf("document not found: %w", err)
	}
	if err := r.authorizeForOperation(ctx, doc.OperationID, models.OperationRoleViewer); err != nil {
		return "", err
	}

	// A drawing has no Markdown body. Rendering its CRDT state would walk an
	// empty ProseMirror fragment and hand back "", which reads as "this page
	// is blank" rather than "you asked the wrong question of this page" — so
	// say so instead. Callers that want a drawing export go through the canvas.
	if doc.Kind.IsDrawing() {
		return "", fmt.Errorf("%q is a drawing, not a Markdown page", doc.Title)
	}

	// A document that has never been opened in the editor has no CRDT state.
	// The search projection is the only body it has, and degraded text beats
	// an error for a page that genuinely has nothing else.
	if len(doc.ContentState) == 0 || r.renderer == nil {
		return doc.Content, nil
	}

	body, err := r.renderer.YjsToMarkdown(ctx, doc.ContentState)
	if err != nil {
		return "", fmt.Errorf("failed to render the document as Markdown: %w", err)
	}
	return r.lowerForExport(ctx, doc, body), nil
}

// lowerForExport turns the editor's markdown into markdown a reader outside
// Logos can use, exactly as the wiki export does: checklist containers
// become task list items, credential blocks become the credential written
// out, and reference chips stop being `logos://` URIs.
//
// The chips resolve differently here than in a zip. There is no archive to
// point into, so a page chip becomes a link to that page in the app — an
// absolute one once the browser has rewritten it (see wiki-absolute-urls.ts)
// — and a host or hash becomes its name or value as text.
//
// Credentials follow the requester's role, not the page's: an operator gets
// the values, as they would from an export, and anyone else gets the
// credential's name and kind. A viewer may read this page, and the chip on
// it already told them a credential belongs here; what they must not get is
// the secret itself, on a surface whose whole purpose is to put text on a
// clipboard.
func (r *wikiDocumentResolver) lowerForExport(ctx context.Context, doc models.WikiDocument, body string) string {
	detail := transfermd.CredentialNamesOnly
	if err := r.authorizeForOperation(ctx, doc.OperationID, models.OperationRoleOperator); err == nil {
		detail = transfermd.CredentialValues
	}

	body, _, _ = transfermd.LowerCredentialFences(ctx, body, doc.OperationID, r.credRepo, detail)
	body = transfermd.RewriteReferenceLinks(body, r.chipResolver(ctx, doc))
	return transfermd.LowerChecklists(body)
}

// chipResolver renders the chips of one page for a reader outside the
// editor. Anything the repositories cannot answer, or that belongs to
// another operation, keeps the serializer's generic label — the same rule
// the export follows, for the same reason: a title is not ours to print to
// someone who cannot open the page it names.
func (r *wikiDocumentResolver) chipResolver(ctx context.Context, doc models.WikiDocument) transfermd.ReferenceResolver {
	return func(kind string, id uuid.UUID) (transfermd.ReferenceTarget, bool) {
		switch kind {
		case "doc":
			linked, err := r.docRepo.FindByID(ctx, id)
			if err != nil || linked.DeletedAt != nil {
				return transfermd.ReferenceTarget{}, false
			}
			if linked.OperationID != doc.OperationID && !models.IsPublicOperation(linked.OperationID) {
				return transfermd.ReferenceTarget{}, false
			}
			title := strings.TrimSpace(linked.Title)
			if title == "" {
				title = "Untitled"
			}
			return transfermd.ReferenceTarget{Text: title, Href: "/wiki/" + id.String()}, true
		case "host":
			if r.hostRepo == nil {
				return transfermd.ReferenceTarget{}, false
			}
			h, err := r.hostRepo.FindByID(ctx, id)
			if err != nil || h.OperationID != doc.OperationID {
				return transfermd.ReferenceTarget{}, false
			}
			return transfermd.ReferenceTarget{Text: strings.TrimSpace(h.Hostname)}, true
		case "hash":
			if r.hashRepo == nil {
				return transfermd.ReferenceTarget{}, false
			}
			h, err := r.hashRepo.FindByID(ctx, id)
			if err != nil || h.OperationID != doc.OperationID {
				return transfermd.ReferenceTarget{}, false
			}
			return transfermd.ReferenceTarget{Text: strings.TrimSpace(h.Value)}, true
		}
		return transfermd.ReferenceTarget{}, false
	}
}

// WikiDrawingScene renders one drawing page as an Excalidraw file.
//
// The same renderer the wiki export uses, so the file somebody downloads
// from the editor is the file a tree export would have written. Images the
// scene places are embedded, because the point of this is that the diagram
// leaves: a file whose pictures are same-origin URLs draws holes the moment
// it is opened anywhere but here.
//
// Authorized at viewer level, the same as reading the page.
func (r *wikiDocumentResolver) WikiDrawingScene(ctx context.Context, id string) (string, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return "", fmt.Errorf("invalid document ID: %w", err)
	}

	doc, err := r.docRepo.FindByID(ctx, uid)
	if err != nil {
		return "", fmt.Errorf("document not found: %w", err)
	}
	if err := r.authorizeForOperation(ctx, doc.OperationID, models.OperationRoleViewer); err != nil {
		return "", err
	}
	if !doc.Kind.IsDrawing() {
		return "", fmt.Errorf("%q is a Markdown page, not a drawing", doc.Title)
	}
	if r.drawings == nil {
		return "", fmt.Errorf("drawing export is not configured")
	}

	// The live room, not the row: the row is what was last stored, up to a
	// debounce window behind the screen, so an Export right after drawing
	// missed the last strokes. The row is the fallback for a sidecar that
	// cannot be reached, which still beats no file.
	state := doc.ContentState
	if live, ok := r.restorer.(LiveDrawingReader); ok {
		if roomState, err := live.ReadDrawingState(ctx, id); err == nil && len(roomState) > 0 {
			state = roomState
		} else if err != nil {
			logger.From(ctx).Warn("drawing scene export fell back to the stored row",
				zap.String("document_id", id), zap.Error(err))
		}
	}

	file, result, err := r.drawings.File(ctx, doc, state, wiki.DrawingFileOptions{MaxImageBytes: drawingExportImageBudget})
	if err != nil {
		return "", fmt.Errorf("failed to render the drawing: %w", err)
	}
	// An image that could not be embedded is logged, not raised: the rest of
	// the diagram is worth handing over, and the caller asked for a file, not
	// for a report.
	for _, skip := range result.Skips {
		logger.From(ctx).Warn("drawing scene export skipped an image",
			zap.String("document_id", id), zap.String("image_id", skip.ImageID), zap.String("reason", skip.Reason))
	}

	out, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to encode the drawing: %w", err)
	}
	return string(out), nil
}

// WikiDocumentChildren returns the active direct children of a parent
// document (or root documents in the operation when parentDocumentID is
// nil/empty), sorted by sortOrder. childCount on each returned row is
// precomputed via aggregation so the sidebar can decide expand-arrow visibility
// without a per-row Count call.
func (r *wikiDocumentResolver) WikiDocumentChildren(ctx context.Context, operationID string, parentDocumentID *string) ([]*models.WikiDocument, error) {
	opUID, err := uuid.Parse(operationID)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}

	if err := r.authorizeForOperation(ctx, opUID, models.OperationRoleViewer); err != nil {
		return nil, err
	}

	var parentUID *uuid.UUID
	if parentDocumentID != nil && *parentDocumentID != "" {
		pid, err := uuid.Parse(*parentDocumentID)
		if err != nil {
			return nil, fmt.Errorf("invalid parent document ID: %w", err)
		}
		parentUID = &pid
	}

	docs, counts, err := r.docRepo.FindChildDocumentsWithCounts(ctx, opUID, parentUID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch children: %w", err)
	}
	WikiTreeLoaderFromContext(ctx).SetAllChildCounts(counts)

	ptrs := make([]*models.WikiDocument, len(docs))
	for i := range docs {
		ptrs[i] = &docs[i]
	}
	return ptrs, nil
}

// WikiDocumentTreeRevealPath returns every active document the sidebar needs
// to render a tree expanded down to `documentID`: ancestors plus the siblings
// of each ancestor, plus root documents. One reveal round trip instead of N
// per-level fetches when a user lands on a deeply nested doc via direct link.
//
// Returns an empty list (no error) when the doc doesn't exist or is in trash —
// the sidebar will just render the roots fetch and skip auto-expansion.
func (r *wikiDocumentResolver) WikiDocumentTreeRevealPath(ctx context.Context, documentID string) ([]*models.WikiDocument, error) {
	docUID, err := uuid.Parse(documentID)
	if err != nil {
		return nil, fmt.Errorf("invalid document ID: %w", err)
	}

	target, err := r.docRepo.FindByID(ctx, docUID)
	if err != nil {
		if repository.IsNotFound(err) {
			// The sidebar treats empty as "no reveal" and falls back to roots.
			return []*models.WikiDocument{}, nil
		}
		return nil, fmt.Errorf("failed to load document: %w", err)
	}
	if target.DeletedAt != nil {
		return []*models.WikiDocument{}, nil
	}
	if err := r.authorizeForOperation(ctx, target.OperationID, models.OperationRoleViewer); err != nil {
		return nil, err
	}

	// Collect the parent IDs we need siblings for: every ancestor of the
	// target. The target's own parent provides the row containing the target;
	// each grand-ancestor provides the row containing its child. Roots are
	// added by the repo regardless of the parent list.
	var ancestorIDs []uuid.UUID
	if target.ParentDocumentID != nil {
		chain, err := r.docRepo.FindAncestors(ctx, *target.ParentDocumentID)
		if err == nil {
			ancestorIDs = make([]uuid.UUID, 0, len(chain))
			for _, a := range chain {
				// Walks through trashed ancestors too; the reveal-path filter
				// already excludes trashed docs from the result set, so a
				// trashed ancestor just means its level shows no siblings.
				ancestorIDs = append(ancestorIDs, a.DocumentID)
			}
		}
	}

	docs, counts, err := r.docRepo.FindDocumentsForRevealPath(ctx, target.OperationID, ancestorIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch reveal path: %w", err)
	}
	WikiTreeLoaderFromContext(ctx).SetAllChildCounts(counts)

	ptrs := make([]*models.WikiDocument, len(docs))
	for i := range docs {
		ptrs[i] = &docs[i]
	}
	return ptrs, nil
}

// WikiDocumentDescendantIDs returns the IDs of every active descendant of the
// given document (excluding the document itself). Backs the move dialog's
// exclusion set — a document can't be moved under its own subtree — so the
// picker can hide invalid targets without pulling the whole wikiDocumentTree
// just to walk parent links in the client. Derived from the materialized
// path_ids chain via the {operation_id, path_ids} index, so cost scales with
// the subtree size. A missing or trashed document yields an empty set (mirrors
// WikiDocumentTreeRevealPath): the caller adds the target's own id to the
// exclusion set, and the reorder mutation still rejects an illegal move
// server-side.
func (r *wikiDocumentResolver) WikiDocumentDescendantIDs(ctx context.Context, documentID string) ([]string, error) {
	docUID, err := uuid.Parse(documentID)
	if err != nil {
		return nil, fmt.Errorf("invalid document ID: %w", err)
	}

	target, err := r.docRepo.FindByID(ctx, docUID)
	if repository.IsNotFound(err) {
		// Genuinely absent doc → empty exclusion set (the picker just won't
		// hide anything; the reorder mutation still rejects an illegal move).
		// Real infra errors fall through below so they surface instead of
		// masquerading as "no descendants".
		return []string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to fetch document: %w", err)
	}
	if target.DeletedAt != nil {
		return []string{}, nil
	}
	if err := r.authorizeForOperation(ctx, target.OperationID, models.OperationRoleViewer); err != nil {
		return nil, err
	}

	ids, err := r.docRepo.FindDescendantIDs(ctx, target.OperationID, docUID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch descendant IDs: %w", err)
	}

	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}
	return out, nil
}

// WikiDocumentTrashCount returns the number of soft-deleted documents in the
// operation. Used by the sidebar to render the trash badge without fetching
// the full paginated trash list.
func (r *wikiDocumentResolver) WikiDocumentTrashCount(ctx context.Context, operationID string) (int, error) {
	opUID, err := uuid.Parse(operationID)
	if err != nil {
		return 0, fmt.Errorf("invalid operation ID: %w", err)
	}
	if err := r.authorizeForOperation(ctx, opUID, models.OperationRoleViewer); err != nil {
		return 0, err
	}
	count, err := r.docRepo.CountByOperationID(ctx, opUID, repository.WikiDocumentFilter{Trashed: true})
	if err != nil {
		return 0, fmt.Errorf("failed to count trashed documents: %w", err)
	}
	return int(count), nil
}

func (r *wikiDocumentResolver) WikiDocumentTrash(ctx context.Context, operationID string, first *int, after *string, last *int, before *string) (*model.WikiDocumentConnection, error) {
	opUID, err := uuid.Parse(operationID)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}

	if err := r.authorizeForOperation(ctx, opUID, models.OperationRoleViewer); err != nil {
		return nil, err
	}

	args, err := pagination.ParseArgs(first, after, last, before)
	if err != nil {
		return nil, fmt.Errorf("invalid pagination args: %w", err)
	}

	filter := repository.WikiDocumentFilter{Trashed: true}

	total, err := countIfSelected(ctx, func() (int64, error) { return r.docRepo.CountByOperationID(ctx, opUID, filter) })
	if err != nil {
		return nil, fmt.Errorf("failed to count trashed documents: %w", err)
	}

	docs, err := r.docRepo.FindTrashedByOperationIDWithCursor(ctx, opUID, args.Cursor, args.Limit+1, args.Forward)
	if err != nil {
		return nil, fmt.Errorf("failed to list trashed documents: %w", err)
	}

	edges, pageInfo := pagination.BuildEdges(docs, args,
		func(d *models.WikiDocument) string {
			// Encode cursor on deleted_at (the trash sort key) instead of
			// createAt so seek-pagination matches the listing order. Falls back
			// to CreateAt only as a defensive guard against a corrupt row with
			// deleted_at=nil slipping through the filter — never happens in
			// practice.
			t := d.CreateAt
			if d.DeletedAt != nil {
				t = *d.DeletedAt
			}
			return pagination.EncodeCursor(t, d.Id)
		},
		func(d *models.WikiDocument, cursor string) *model.WikiDocumentEdge {
			return &model.WikiDocumentEdge{Node: d, Cursor: cursor}
		})

	return &model.WikiDocumentConnection{
		Edges:      edges,
		PageInfo:   &pageInfo,
		TotalCount: int(total),
	}, nil
}

// WikiDocumentTrashedDescendants powers the cascade-restore prompt: given a
// trashed (or live) document, lists every currently-trashed descendant so
// the UI can ask "restore X and N children?". The starting document itself
// is excluded from the result.
func (r *wikiDocumentResolver) WikiDocumentTrashedDescendants(ctx context.Context, documentID string) ([]*models.WikiDocument, error) {
	uid, err := uuid.Parse(documentID)
	if err != nil {
		return nil, fmt.Errorf("invalid document ID: %w", err)
	}

	doc, err := r.docRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}

	if err := r.authorizeForOperation(ctx, doc.OperationID, models.OperationRoleViewer); err != nil {
		return nil, err
	}

	descendants, err := r.docRepo.FindTrashedDescendants(ctx, doc.OperationID, uid)
	if err != nil {
		return nil, fmt.Errorf("failed to list trashed descendants: %w", err)
	}

	out := make([]*models.WikiDocument, len(descendants))
	for i := range descendants {
		out[i] = &descendants[i]
	}
	return out, nil
}

// WikiDocumentBacklinks returns the documents that cite documentID inline.
// Standalone query path — used by the editor footer's backlinks list and by
// invalidation flows that don't want to refetch the entire WikiDocument.
func (r *wikiDocumentResolver) WikiDocumentBacklinks(ctx context.Context, documentID string) ([]*models.WikiDocument, error) {
	uid, err := uuid.Parse(documentID)
	if err != nil {
		return nil, fmt.Errorf("invalid document ID: %w", err)
	}

	doc, err := r.docRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}

	if err := r.authorizeForOperation(ctx, doc.OperationID, models.OperationRoleViewer); err != nil {
		return nil, err
	}

	return r.fetchBacklinks(ctx, &doc)
}

// WikiDocumentsReferencingCredential returns the active wiki documents in the
// credential's operation that cite it via the inline /credential chip. The
// query is operation-scoped at the repo level so there's no cross-tenant
// leak path even if the same credential id existed in another op.
func (r *wikiDocumentResolver) WikiDocumentsReferencingCredential(ctx context.Context, credentialID string) ([]*models.WikiDocument, error) {
	cUID, err := uuid.Parse(credentialID)
	if err != nil {
		return nil, fmt.Errorf("invalid credential ID: %w", err)
	}

	cred, err := r.credRepo.FindByID(ctx, cUID)
	if err != nil {
		return nil, fmt.Errorf("credential not found: %w", err)
	}

	if err := r.authorizeForOperation(ctx, cred.OperationID, models.OperationRoleViewer); err != nil {
		return nil, err
	}

	return r.fetchCredentialBacklinks(ctx, cred.OperationID, cred.CredentialID)
}

// CredentialBacklinks is the field resolver body for Credential.backlinks.
// Auth happens upstream — gqlgen has already resolved the parent credential
// from an authorized query.
func (r *wikiDocumentResolver) CredentialBacklinks(ctx context.Context, cred *models.Credential) ([]*models.WikiDocument, error) {
	if cred == nil {
		return []*models.WikiDocument{}, nil
	}
	return r.fetchCredentialBacklinks(ctx, cred.OperationID, cred.CredentialID)
}

// CredentialBacklinkCount is the field resolver body for
// Credential.backlinkCount. Rows a list resolver registered with the
// request's BacklinkCounter are counted a page at a time; anything else
// (a single credential, a subscription payload) is counted alone.
func (r *wikiDocumentResolver) CredentialBacklinkCount(ctx context.Context, cred *models.Credential) (int, error) {
	if cred == nil {
		return 0, nil
	}
	return backlinkCount(ctx, cred.OperationID, cred.CredentialID, r.docRepo.CountCredentialReferrersBatch, "credential")
}

// backlinkCount counts id's referrers through its page's batch when a list
// resolver registered one, otherwise with a batch of one.
func backlinkCount(ctx context.Context, opID, id uuid.UUID, countBatch countReferrersFunc, what string) (int, error) {
	n, batched, err := BacklinkCounterFromContext(ctx).count(ctx, id, countBatch)
	if !batched {
		var counts map[uuid.UUID]int64
		counts, err = countBatch(ctx, opID, []uuid.UUID{id})
		n = counts[id]
	}
	if err != nil {
		return 0, fmt.Errorf("failed to count %s backlinks: %w", what, err)
	}
	return int(n), nil
}

// CleanupCredentialReferences pulls credentialID from credential_references
// across every active or trashed document in operationID. Best-effort: a
// failed cleanup leaves dangling pointers but never blocks the credential
// delete itself. Callers log on error.
func (r *wikiDocumentResolver) CleanupCredentialReferences(ctx context.Context, operationID, credentialID uuid.UUID) error {
	return r.docRepo.PullCredentialReference(ctx, operationID, credentialID)
}

// fetchCredentialBacklinks is the shared body of the standalone query and the
// Credential.backlinks field resolver. Capped at maxBacklinks for the same
// reason as the document → document path: past that, refining the source
// documents beats paginating the list.
func (r *wikiDocumentResolver) fetchCredentialBacklinks(ctx context.Context, opID, credentialID uuid.UUID) ([]*models.WikiDocument, error) {
	referrers, err := r.docRepo.FindCredentialReferrers(ctx, opID, credentialID, maxBacklinks)
	if err != nil {
		return nil, fmt.Errorf("failed to list credential backlinks: %w", err)
	}
	out := make([]*models.WikiDocument, len(referrers))
	for i := range referrers {
		out[i] = &referrers[i]
	}
	return out, nil
}

// WikiDocumentsReferencingHash returns the active wiki documents in the hash's
// operation that cite it via the inline /hash chip. Sibling of
// WikiDocumentsReferencingCredential — operation-scoped at the repo level so
// there's no cross-tenant leak path.
func (r *wikiDocumentResolver) WikiDocumentsReferencingHash(ctx context.Context, hashID string) ([]*models.WikiDocument, error) {
	hUID, err := uuid.Parse(hashID)
	if err != nil {
		return nil, fmt.Errorf("invalid hash ID: %w", err)
	}

	hash, err := r.hashRepo.FindByID(ctx, hUID)
	if err != nil {
		return nil, fmt.Errorf("hash not found: %w", err)
	}

	if err := r.authorizeForOperation(ctx, hash.OperationID, models.OperationRoleViewer); err != nil {
		return nil, err
	}

	return r.fetchHashBacklinks(ctx, hash.OperationID, hash.HashID)
}

// HashBacklinks is the field resolver body for Hash.backlinks. Auth happens
// upstream — gqlgen has already resolved the parent hash from an authorized
// query.
func (r *wikiDocumentResolver) HashBacklinks(ctx context.Context, hash *models.Hash) ([]*models.WikiDocument, error) {
	if hash == nil {
		return []*models.WikiDocument{}, nil
	}
	return r.fetchHashBacklinks(ctx, hash.OperationID, hash.HashID)
}

// HashBacklinkCount is the field resolver body for Hash.backlinkCount,
// batched the same way as CredentialBacklinkCount.
func (r *wikiDocumentResolver) HashBacklinkCount(ctx context.Context, hash *models.Hash) (int, error) {
	if hash == nil {
		return 0, nil
	}
	return backlinkCount(ctx, hash.OperationID, hash.HashID, r.docRepo.CountHashReferrersBatch, "hash")
}

// CleanupHashReferences pulls hashID from hash_references across every document
// in operationID. Best-effort — a failed cleanup leaves dangling pointers but
// never blocks the hash delete itself. Sibling of CleanupCredentialReferences.
func (r *wikiDocumentResolver) CleanupHashReferences(ctx context.Context, operationID, hashID uuid.UUID) error {
	return r.docRepo.PullHashReference(ctx, operationID, hashID)
}

// CleanupHostReferences pulls hostID from host_references across every document
// in operationID. Best-effort — a failed cleanup leaves dangling pointers but
// never blocks the host delete itself. Sibling of CleanupCredentialReferences.
func (r *wikiDocumentResolver) CleanupHostReferences(ctx context.Context, operationID, hostID uuid.UUID) error {
	return r.docRepo.PullHostReference(ctx, operationID, hostID)
}

// fetchHashBacklinks is the shared body of the standalone query and the
// Hash.backlinks field resolver. Capped at maxBacklinks. Sibling of
// fetchCredentialBacklinks.
func (r *wikiDocumentResolver) fetchHashBacklinks(ctx context.Context, opID, hashID uuid.UUID) ([]*models.WikiDocument, error) {
	referrers, err := r.docRepo.FindHashReferrers(ctx, opID, hashID, maxBacklinks)
	if err != nil {
		return nil, fmt.Errorf("failed to list hash backlinks: %w", err)
	}
	out := make([]*models.WikiDocument, len(referrers))
	for i := range referrers {
		out[i] = &referrers[i]
	}
	return out, nil
}

// fetchBacklinks is the shared body of the standalone query and the
// WikiDocument.backlinks field resolver. Pulled out so the field path can
// skip re-fetching and re-authorizing the document — gqlgen has already
// resolved obj from an authorized query.
func (r *wikiDocumentResolver) fetchBacklinks(ctx context.Context, doc *models.WikiDocument) ([]*models.WikiDocument, error) {
	referrers, err := r.docRepo.FindReferrers(ctx, doc.OperationID, doc.DocumentID, maxBacklinks)
	if err != nil {
		return nil, fmt.Errorf("failed to list backlinks: %w", err)
	}
	out := make([]*models.WikiDocument, len(referrers))
	for i := range referrers {
		out[i] = &referrers[i]
	}
	return out, nil
}

// --- Backup queries ---

func (r *wikiDocumentResolver) WikiDocumentBackups(ctx context.Context, documentID string, trigger *models.WikiDocumentBackupTrigger, first *int, after *string, last *int, before *string) (*model.WikiDocumentBackupConnection, error) {
	docUID, err := uuid.Parse(documentID)
	if err != nil {
		return nil, fmt.Errorf("invalid document ID: %w", err)
	}

	doc, err := r.docRepo.FindByID(ctx, docUID)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}

	if err := r.authorizeForOperation(ctx, doc.OperationID, models.OperationRoleViewer); err != nil {
		return nil, err
	}

	args, err := pagination.ParseArgs(first, after, last, before)
	if err != nil {
		return nil, fmt.Errorf("invalid pagination args: %w", err)
	}

	total, err := countIfSelected(ctx, func() (int64, error) { return r.backupRepo.CountByDocumentID(ctx, docUID, trigger) })
	if err != nil {
		return nil, fmt.Errorf("failed to count backups: %w", err)
	}

	backups, err := r.backupRepo.FindByDocumentIDWithCursor(ctx, docUID, trigger, args.Cursor, args.Limit+1, args.Forward)
	if err != nil {
		return nil, fmt.Errorf("failed to list backups: %w", err)
	}

	edges, pageInfo := pagination.BuildEdges(backups, args,
		func(b *models.WikiDocumentBackup) string { return pagination.EncodeCursor(b.CreateAt, b.Id) },
		func(b *models.WikiDocumentBackup, cursor string) *model.WikiDocumentBackupEdge {
			return &model.WikiDocumentBackupEdge{Node: b, Cursor: cursor}
		})

	return &model.WikiDocumentBackupConnection{
		Edges:      edges,
		PageInfo:   &pageInfo,
		TotalCount: int(total),
	}, nil
}

func (r *wikiDocumentResolver) WikiDocumentBackup(ctx context.Context, id string) (*models.WikiDocumentBackup, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid backup ID: %w", err)
	}

	backup, err := r.backupRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("backup not found: %w", err)
	}

	if err := r.authorizeForOperation(ctx, backup.OperationID, models.OperationRoleViewer); err != nil {
		return nil, err
	}

	return &backup, nil
}

// --- Presence query ---

func (r *wikiDocumentResolver) WikiDocumentPresence(ctx context.Context, documentID string) (*model.WikiDocumentPresence, error) {
	docUID, err := uuid.Parse(documentID)
	if err != nil {
		return nil, fmt.Errorf("invalid document ID: %w", err)
	}

	doc, err := r.docRepo.FindByID(ctx, docUID)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}

	if err := r.authorizeForOperation(ctx, doc.OperationID, models.OperationRoleViewer); err != nil {
		return nil, err
	}

	editors := r.presence.GetPresence(docUID)
	gqlEditors := make([]*model.WikiDocumentEditor, len(editors))
	for i, e := range editors {
		gqlEditors[i] = &model.WikiDocumentEditor{
			UserID:      e.UserID.String(),
			Username:    e.Username,
			ConnectedAt: e.ConnectedAt.Format(time.RFC3339),
		}
	}

	return &model.WikiDocumentPresence{
		DocumentID:    documentID,
		ActiveEditors: gqlEditors,
	}, nil
}

func (r *wikiDocumentResolver) WikiOperationPresence(ctx context.Context, operationID string) ([]*model.WikiDocumentPresence, error) {
	opUID, err := uuid.Parse(operationID)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}

	if err := r.authorizeForOperation(ctx, opUID, models.OperationRoleViewer); err != nil {
		return nil, err
	}

	byDoc := r.presence.GetPresenceByOperation(opUID)
	result := make([]*model.WikiDocumentPresence, 0, len(byDoc))
	for docID, editors := range byDoc {
		gqlEditors := make([]*model.WikiDocumentEditor, len(editors))
		for i, e := range editors {
			gqlEditors[i] = &model.WikiDocumentEditor{
				UserID:      e.UserID.String(),
				Username:    e.Username,
				ConnectedAt: e.ConnectedAt.Format(time.RFC3339),
			}
		}
		result = append(result, &model.WikiDocumentPresence{
			DocumentID:    docID.String(),
			ActiveEditors: gqlEditors,
		})
	}
	return result, nil
}

// --- WikiDocument field resolvers ---

func (r *wikiDocumentResolver) WikiDocumentID(ctx context.Context, obj *models.WikiDocument) (string, error) {
	return obj.DocumentID.String(), nil
}

func (r *wikiDocumentResolver) WikiDocumentOperationID(ctx context.Context, obj *models.WikiDocument) (string, error) {
	return obj.OperationID.String(), nil
}

func (r *wikiDocumentResolver) WikiDocumentParentDocument(ctx context.Context, obj *models.WikiDocument) (*models.WikiDocument, error) {
	if obj.ParentDocumentID == nil {
		return nil, nil
	}
	// FindByIDs, not FindByID: the parent goes straight to the API, which
	// never reads its CRDT state.
	parents, err := r.docRepo.FindByIDs(ctx, []uuid.UUID{*obj.ParentDocumentID})
	if err != nil {
		return nil, fmt.Errorf("failed to load parent document: %w", err)
	}
	if len(parents) == 0 {
		return nil, nil // parent may have been deleted
	}
	return &parents[0], nil
}

// WikiDocumentParentDocumentID exposes the parent's id as a scalar — preferred
// by tree-style queries where loading the full parent document just to read
// its id would cost a Mongo round trip per row. Nil for root documents.
func (r *wikiDocumentResolver) WikiDocumentParentDocumentID(ctx context.Context, obj *models.WikiDocument) (*string, error) {
	if obj.ParentDocumentID == nil {
		return nil, nil
	}
	s := obj.ParentDocumentID.String()
	return &s, nil
}

// WikiDocumentHasContent reports whether the document has a body at all.
// Computed from already-loaded fields (no extra I/O) so the
// create-from-template picker can hide empty "folder" documents without
// fetching every body.
//
// Kind-aware by necessity: a drawing's body lives entirely in the CRDT state
// and never reaches the Markdown Content field, so the prose test would report
// every finished diagram as empty — which would hide drawing templates from
// the picker and render "This page is empty" over a full canvas in the hover
// preview.
func (r *wikiDocumentResolver) WikiDocumentHasContent(ctx context.Context, obj *models.WikiDocument) (bool, error) {
	if obj.Kind.IsDrawing() {
		return obj.DrawingElementCount > 0, nil
	}
	return strings.TrimSpace(obj.Content) != "", nil
}

// WikiDocumentSourceTemplateID exposes the template-provenance pointer as a
// scalar — non-nil only on instances forked from a template via
// InstantiateTemplate. Mirrors WikiDocumentParentDocumentID's nil-safe
// *uuid.UUID → *string conversion.
func (r *wikiDocumentResolver) WikiDocumentSourceTemplateID(ctx context.Context, obj *models.WikiDocument) (*string, error) {
	if obj.SourceTemplateID == nil {
		return nil, nil
	}
	s := obj.SourceTemplateID.String()
	return &s, nil
}

// WikiDocumentAncestors returns the parent chain root→leaf (excluding obj
// itself) so the frontend can render a breadcrumb for any document — notably
// trashed ones, where the tree cache doesn't carry the path. Walks through
// trashed ancestors and marks each segment's isDeleted accordingly.
//
// Fast path: when a list resolver bulk-preloaded crumbs into the request
// loader and `obj.PathIDs` is populated, we assemble the chain entirely from
// the loader map — zero round trips. The legacy chain walk stays as the
// fallback for paths that don't precompute (subscription event payloads,
// callers that bypass the list resolver, missing entries).
func (r *wikiDocumentResolver) WikiDocumentAncestors(ctx context.Context, obj *models.WikiDocument) ([]*model.WikiDocumentAncestor, error) {
	if obj.ParentDocumentID == nil {
		return []*model.WikiDocumentAncestor{}, nil
	}

	if loader := WikiTreeLoaderFromContext(ctx); loader != nil && len(obj.PathIDs) > 0 {
		out := make([]*model.WikiDocumentAncestor, 0, len(obj.PathIDs))
		allPresent := true
		for _, id := range obj.PathIDs {
			entry, ok := loader.Ancestor(id)
			if !ok {
				allPresent = false
				break
			}
			out = append(out, entry)
		}
		if allPresent {
			return out, nil
		}
		// Partial loader population (e.g. preload encountered an error for a
		// subset of ids) — fall through to the live walk rather than
		// returning a partial breadcrumb.
	}

	chain, err := r.docRepo.FindAncestors(ctx, *obj.ParentDocumentID)
	if err != nil {
		if repository.IsNotFound(err) {
			// Degrade silently — the rest of the row is still useful.
			return []*model.WikiDocumentAncestor{}, nil
		}
		return nil, fmt.Errorf("failed to load ancestors: %w", err)
	}
	out := make([]*model.WikiDocumentAncestor, 0, len(chain))
	for _, a := range chain {
		// Defensive op-boundary check — parent chains must stay inside the
		// owning operation; if something slips, stop rather than leak.
		if a.OperationID != obj.OperationID {
			break
		}
		out = append(out, &model.WikiDocumentAncestor{
			ID:        a.DocumentID.String(),
			Title:     a.Title,
			Emoji:     a.Emoji,
			Icon:      a.Icon,
			Color:     a.Color,
			Kind:      a.Kind.Or(),
			IsDeleted: a.DeletedAt != nil,
		})
	}
	return out, nil
}

// preloadAncestorEntries collects the union of PathIDs across the given
// page, fetches them in one Mongo round trip, and seeds the request loader
// so the per-row Ancestors resolver can assemble each chain from the map.
// Entries belonging to a different operation are skipped — the same
// op-boundary defense the live walk applies.
func preloadAncestorEntries(
	ctx context.Context,
	loader *WikiTreeLoader,
	docRepo repository.IWikiDocumentRepository,
	docs []models.WikiDocument,
	opID uuid.UUID,
) {
	wantSet := make(map[uuid.UUID]struct{})
	for i := range docs {
		for _, id := range docs[i].PathIDs {
			wantSet[id] = struct{}{}
		}
	}
	if len(wantSet) == 0 {
		return
	}
	want := make([]uuid.UUID, 0, len(wantSet))
	for id := range wantSet {
		want = append(want, id)
	}

	ancestors, err := docRepo.FindSummariesByIDs(ctx, want)
	if err != nil {
		// Don't fail the page — the field resolver falls back to the live
		// walk on a partial preload.
		return
	}
	entries := make(map[uuid.UUID]*model.WikiDocumentAncestor, len(ancestors))
	for i := range ancestors {
		a := &ancestors[i]
		if a.OperationID != opID {
			continue
		}
		entries[a.DocumentID] = &model.WikiDocumentAncestor{
			ID:        a.DocumentID.String(),
			Title:     a.Title,
			Emoji:     a.Emoji,
			Icon:      a.Icon,
			Color:     a.Color,
			Kind:      a.Kind.Or(),
			IsDeleted: a.DeletedAt != nil,
		}
	}
	loader.SetAncestorEntries(entries)
}

func (r *wikiDocumentResolver) WikiDocumentChildDocuments(ctx context.Context, obj *models.WikiDocument) ([]*models.WikiDocument, error) {
	children, err := r.docRepo.FindChildDocuments(ctx, obj.OperationID, obj.DocumentID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch child documents: %w", err)
	}
	ptrs := make([]*models.WikiDocument, len(children))
	for i := range children {
		ptrs[i] = &children[i]
	}
	return ptrs, nil
}

func (r *wikiDocumentResolver) WikiDocumentChildCount(ctx context.Context, obj *models.WikiDocument) (int, error) {
	// Tree-shaped queries pre-populate the loader with bulk counts; honor
	// that so this resolver doesn't issue one Mongo Count per visible row.
	// Map miss falls back to a live count — covers non-tree callers and
	// rows that weren't included in the bulk precompute (defensive).
	if c, ok := WikiTreeLoaderFromContext(ctx).ChildCount(obj.DocumentID); ok {
		return c, nil
	}
	count, err := r.docRepo.CountChildDocuments(ctx, obj.OperationID, obj.DocumentID)
	if err != nil {
		return 0, fmt.Errorf("failed to count children: %w", err)
	}
	return int(count), nil
}

// WikiDocumentBacklinksField is the field resolver for WikiDocument.backlinks.
// Auth already happened on the parent query — skip the re-authorize that the
// standalone WikiDocumentBacklinks path performs.
func (r *wikiDocumentResolver) WikiDocumentBacklinksField(ctx context.Context, obj *models.WikiDocument) ([]*models.WikiDocument, error) {
	return r.fetchBacklinks(ctx, obj)
}

func (r *wikiDocumentResolver) WikiDocumentCreatedBy(ctx context.Context, obj *models.WikiDocument) (*models.User, error) {
	return loadNullableUser(ctx, r.userRepo, obj.CreatedByID, "document creator")
}

func (r *wikiDocumentResolver) WikiDocumentLastUpdatedBy(ctx context.Context, obj *models.WikiDocument) (*models.User, error) {
	if obj.LastUpdatedByID == nil {
		return nil, nil
	}
	return loadNullableUser(ctx, r.userRepo, *obj.LastUpdatedByID, "document editor")
}

func (r *wikiDocumentResolver) WikiDocumentLastUpdatedAt(ctx context.Context, obj *models.WikiDocument) (*string, error) {
	if obj.LastUpdatedAt == nil {
		return nil, nil
	}
	s := obj.LastUpdatedAt.Format(time.RFC3339)
	return &s, nil
}

func (r *wikiDocumentResolver) WikiDocumentDeletedBy(ctx context.Context, obj *models.WikiDocument) (*models.User, error) {
	if obj.DeletedByID == nil {
		return nil, nil
	}
	return loadNullableUser(ctx, r.userRepo, *obj.DeletedByID, "document deleter")
}

func (r *wikiDocumentResolver) WikiDocumentLastBackupAt(ctx context.Context, obj *models.WikiDocument) (*string, error) {
	if obj.LastBackupAt == nil {
		return nil, nil
	}
	s := obj.LastBackupAt.Format(time.RFC3339)
	return &s, nil
}

func (r *wikiDocumentResolver) WikiDocumentDeletedAt(ctx context.Context, obj *models.WikiDocument) (*string, error) {
	if obj.DeletedAt == nil {
		return nil, nil
	}
	s := obj.DeletedAt.Format(time.RFC3339)
	return &s, nil
}

func (r *wikiDocumentResolver) WikiDocumentCreatedAt(ctx context.Context, obj *models.WikiDocument) (string, error) {
	return obj.CreateAt.Format(time.RFC3339), nil
}

func (r *wikiDocumentResolver) WikiDocumentUpdatedAt(ctx context.Context, obj *models.WikiDocument) (string, error) {
	return obj.UpdateAt.Format(time.RFC3339), nil
}

// --- WikiDocumentBackup field resolvers ---

func (r *wikiDocumentResolver) WikiDocumentBackupID(ctx context.Context, obj *models.WikiDocumentBackup) (string, error) {
	return obj.BackupID.String(), nil
}

func (r *wikiDocumentResolver) WikiDocumentBackupDocumentID(ctx context.Context, obj *models.WikiDocumentBackup) (string, error) {
	return obj.DocumentID.String(), nil
}

// WikiDocumentBackupContentLength sizes a snapshot for the backup list.
//
// A drawing's Markdown is always empty, so measuring Content would report
// every scene — however elaborate — as 0 bytes. Fall back to the CRDT state,
// which is where a drawing's body actually lives.
func (r *wikiDocumentResolver) WikiDocumentBackupContentLength(ctx context.Context, obj *models.WikiDocumentBackup) (int, error) {
	if obj.Kind.IsDrawing() {
		return len(obj.ContentState), nil
	}
	return len(obj.Content), nil
}

func (r *wikiDocumentResolver) WikiDocumentBackupCreatedBy(ctx context.Context, obj *models.WikiDocumentBackup) (*models.User, error) {
	return loadNullableUser(ctx, r.userRepo, obj.CreatedByID, "backup creator")
}

func (r *wikiDocumentResolver) WikiDocumentBackupCreatedAt(ctx context.Context, obj *models.WikiDocumentBackup) (string, error) {
	return obj.CreateAt.Format(time.RFC3339), nil
}

// --- Internal helpers ---

// createSafetyBackup creates an automatic safety backup before destructive operations.
func (r *wikiDocumentResolver) createSafetyBackup(ctx context.Context, doc *models.WikiDocument, createdByID uuid.UUID, description string) {
	// Best-effort — don't fail the parent operation if backup creation fails
	_, _ = r.saveSafetyBackup(ctx, doc, createdByID, description)
}

// saveSafetyBackup is createSafetyBackup for a caller that must know whether
// the copy was stored.
func (r *wikiDocumentResolver) saveSafetyBackup(ctx context.Context, doc *models.WikiDocument, createdByID uuid.UUID, description string) (*models.WikiDocumentBackup, error) {
	backup := &models.WikiDocumentBackup{
		BackupID:     uuid.New(),
		DocumentID:   doc.DocumentID,
		OperationID:  doc.OperationID,
		Title:        doc.Title,
		Kind:         doc.Kind,
		Content:      doc.Content,
		ContentState: doc.ContentState,
		Trigger:      models.WikiDocumentBackupTriggerAuto,
		Description:  description,
		CreatedByID:  createdByID,
	}
	backup.IndexReferences(doc.ImageReferences, doc.FileReferences)
	if err := r.backupRepo.Create(ctx, backup); err != nil {
		return nil, err
	}
	return backup, nil
}

// unionIDs merges reference ids, dropping any that do not parse — the
// sidecar's are strings, and one malformed id must not lose the rest.
func unionIDs(have []uuid.UUID, more []string) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{}, len(have)+len(more))
	out := make([]uuid.UUID, 0, len(have)+len(more))
	add := func(id uuid.UUID) {
		if _, ok := seen[id]; ok {
			return
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	for _, id := range have {
		add(id)
	}
	for _, raw := range more {
		if id, err := uuid.Parse(raw); err == nil {
			add(id)
		}
	}
	return out
}
