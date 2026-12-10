package mcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/resolver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/zap"
)

type findCredentialsArgs struct {
	OperationID  string   `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
	Search       string   `json:"search,omitempty"       jsonschema:"Free-text match against the name, the one-line fields (username, realm, password, hash, hex, service, algorithm) and property values."`
	Type         string   `json:"type,omitempty"         jsonschema:"Only credentials of this type."`
	Tags         []string `json:"tags,omitempty"         jsonschema:"Only credentials carrying all of these tags."`
	Validity     []string `json:"validity,omitempty"     jsonschema:"Only these states: UNKNOWN, VALID, INVALID. Omit for all."`
	UpdatedSince string   `json:"updated_since,omitempty" jsonschema:"Only those made or changed at or after this time, RFC 3339: what is new since you last looked."`
	Limit        int      `json:"limit,omitempty"        jsonschema:"Page size, max 50."`
	Cursor       string   `json:"cursor,omitempty"       jsonschema:"nextCursor from the previous page."`
}

// credentialKeyArg is one of an OTHER credential's named keys.
type credentialKeyArg struct {
	Name    string `json:"name"    jsonschema:"e.g. id_rsa"`
	Content string `json:"content" jsonschema:"Key material."`
}

// The typed fields' descriptions say what each holds; which types take which
// is the table in the create tool's description, built from the one in
// models (credentialTypesDoc).
type createCredentialArgs struct {
	IdempotencyKey
	OperationID string `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
	CredentialFields
}

// CredentialFields are one credential as create_credential and
// create_credentials take it.
type CredentialFields struct {
	Name        string             `json:"name"                   jsonschema:"e.g. 'web-01 local admin'"`
	Type        string             `json:"type"                   jsonschema:"PLAINTEXT, KEY, CERTIFICATE, TICKET, HASH, HEX or OTHER."`
	Username    string             `json:"username,omitempty"     jsonschema:"Account name."`
	Realm       string             `json:"realm,omitempty"        jsonschema:"Its domain or realm, e.g. CORP."`
	Password    string             `json:"password,omitempty"     jsonschema:"A password in the clear; for a CERTIFICATE, its PFX's."`
	Key         string             `json:"key,omitempty"          jsonschema:"A private key, such as an SSH key."`
	Passphrase  string             `json:"passphrase,omitempty"   jsonschema:"The key's passphrase."`
	Certificate string             `json:"certificate,omitempty"  jsonschema:"PEM, or a PFX as base64."`
	PrivateKey  string             `json:"private_key,omitempty"  jsonschema:"The certificate's private key, PEM."`
	Ticket      string             `json:"ticket,omitempty"       jsonschema:"A Kerberos ticket, kirbi or ccache as base64."`
	Service     string             `json:"service,omitempty"      jsonschema:"The ticket's service (SPN), e.g. cifs/dc01.corp.local."`
	ExpiresAt   string             `json:"expires_at,omitempty"   jsonschema:"When the ticket expires, RFC 3339."`
	Hash        string             `json:"hash,omitempty"         jsonschema:"A hash to pass, not to crack (those are hash findings)."`
	Hex         string             `json:"hex,omitempty"          jsonschema:"Key material in hex, e.g. an AES key."`
	Algorithm   string             `json:"algorithm,omitempty"    jsonschema:"The hash's or the hex key's, e.g. NTLM, aes256-cts-hmac-sha1-96."`
	Keys        []credentialKeyArg `json:"keys,omitempty"         jsonschema:"Named key material, for OTHER."`
	Properties  []struct {
		Name  string `json:"name"  jsonschema:"e.g. domain, port"`
		Value string `json:"value"`
	} `json:"properties,omitempty" jsonschema:"Extra fields."`
	Tags     []string `json:"tags,omitempty"     jsonschema:"Tags, e.g. the host it belongs to."`
	Validity string   `json:"validity,omitempty" jsonschema:"VALID, INVALID or omit for UNKNOWN."`
}

type getCredentialArgs struct {
	CredentialID string `json:"credential_id" jsonschema:"Credential id."`
}

// updateCredentialArgs is a partial update: every field is a pointer or a
// slice so that "not mentioned" and "set to empty" stay distinguishable.
// Omitting a field leaves it untouched, which is what makes it safe to fix
// one thing about a credential without knowing the rest of it.
type updateCredentialArgs struct {
	IdempotencyKey
	CredentialID string             `json:"credential_id"         jsonschema:"Credential id."`
	Name         *string            `json:"name,omitempty"        jsonschema:"New name; omit to leave it."`
	Type         *string            `json:"type,omitempty"        jsonschema:"A new type: PLAINTEXT, KEY, CERTIFICATE, TICKET, HASH, HEX or OTHER."`
	Username     *string            `json:"username,omitempty"    jsonschema:"Account name."`
	Realm        *string            `json:"realm,omitempty"       jsonschema:"Its domain or realm."`
	Password     *string            `json:"password,omitempty"    jsonschema:"A password in the clear; for a CERTIFICATE, its PFX's."`
	Key          *string            `json:"key,omitempty"         jsonschema:"A private key."`
	Passphrase   *string            `json:"passphrase,omitempty"  jsonschema:"The key's passphrase."`
	Certificate  *string            `json:"certificate,omitempty" jsonschema:"PEM, or a PFX as base64."`
	PrivateKey   *string            `json:"private_key,omitempty" jsonschema:"The certificate's private key, PEM."`
	Ticket       *string            `json:"ticket,omitempty"      jsonschema:"A Kerberos ticket, kirbi or ccache as base64."`
	Service      *string            `json:"service,omitempty"     jsonschema:"The ticket's service (SPN)."`
	ExpiresAt    *string            `json:"expires_at,omitempty"  jsonschema:"When the ticket expires, RFC 3339; \"\" clears it."`
	Hash         *string            `json:"hash,omitempty"        jsonschema:"A hash to pass."`
	Hex          *string            `json:"hex,omitempty"         jsonschema:"Key material in hex."`
	Algorithm    *string            `json:"algorithm,omitempty"   jsonschema:"The hash's or the hex key's."`
	Keys         []credentialKeyArg `json:"keys,omitempty"        jsonschema:"Replaces every key (OTHER). Omit to leave them; send [] to clear them."`
	Properties   []struct {
		Name  string `json:"name"  jsonschema:"e.g. domain, port"`
		Value string `json:"value"`
	} `json:"properties,omitempty" jsonschema:"Replaces every property. Omit to leave them; send [] to clear them."`
	Tags     []string `json:"tags,omitempty"     jsonschema:"Replaces every tag. Omit to leave them; send [] to clear them."`
	Validity *string  `json:"validity,omitempty" jsonschema:"VALID, INVALID or UNKNOWN."`
}

type addCredentialCommentArgs struct {
	IdempotencyKey
	CredentialID string `json:"credential_id" jsonschema:"Credential id."`
	Text         string `json:"text"          jsonschema:"Comment text."`
}

func registerCredentialTools(s *Server) {
	register(s, &mcp.Tool{
		Name:        "find_credentials",
		Description: "Search recorded credentials. Secret material is included.",
	}, readTool, handleFindCredentials)

	register(s, &mcp.Tool{
		Name: "create_credential",
		Description: "Record a credential. Each type takes only its own fields (* required): " +
			credentialTypesDoc() + ". Any type also takes properties, tags and validity.",
	}, writeTool, handleCreateCredential)

	register(s, &mcp.Tool{
		Name: "update_credential",
		Description: "Update a credential. Send only fields that change; omitted fields are kept, \"\" empties one. " +
			"A new type takes the new type's required fields, and values its fields have no room for must be sent empty: " +
			"the refusal names them.",
	}, writeTool, handleUpdateCredential)

	register(s, &mcp.Tool{
		Name: "create_credentials",
		Description: "Record many credentials in one call (a dump: secretsdump, a browser store), each as create_credential " +
			"takes one, 200 at most. Reports each one made, and each refused by its index.",
	}, writeTool, handleCreateCredentials)

	register(s, &mcp.Tool{
		Name: "get_credential",
		Description: "One credential in full: keys, properties, comments, and where it is used " +
			"(targets and endpoints naming it, each login's result), the hash it was cracked from, tasks and pages linking it.",
	}, readTool, handleGetCredential)

	register(s, &mcp.Tool{
		Name:        "list_credential_tags",
		Description: "Tags in use on the operation's credentials. Check before inventing new tags.",
	}, readTool, handleListCredentialTags)

	register(s, &mcp.Tool{
		Name:        "add_credential_comment",
		Description: "Append a comment to a credential: where found, what it opens, if it works.",
	}, writeTool, handleAddCredentialComment)
}

func handleFindCredentials(ctx context.Context, s *Server, args findCredentialsArgs) (toolResult, error) {
	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}

	limit := clampPageSize(args.Limit)
	validity, err := parseCredentialValidities(args.Validity)
	if err != nil {
		return toolResult{}, err
	}
	var credType *models.CredentialType
	if args.Type != "" {
		t, err := parseCredentialType(args.Type)
		if err != nil {
			return toolResult{}, err
		}
		credType = &t
	}

	if ctx, err = resolver.WithUpdatedSince(ctx, optionalString(args.UpdatedSince)); err != nil {
		return toolResult{}, refuse("updated_since is not an RFC 3339 time, e.g. 2026-12-09T14:30:00Z")
	}
	conn, err := s.deps.Credentials.Credentials(ctx, opID.String(), optionalString(args.Search),
		nil, credType, nil, args.Tags, validity, nil, nil, &limit, optionalString(args.Cursor), nil, nil)
	if err != nil {
		return toolResult{}, fmt.Errorf("failed to search credentials: %w", err)
	}

	views := make([]credentialView, 0, len(conn.Edges))
	cursors := make([]string, 0, len(conn.Edges))
	for _, edge := range conn.Edges {
		views = append(views, toCredentialView(edge.Node))
		cursors = append(cursors, edge.Cursor)
	}

	result, err := connectionPage(views, cursors, endCursor(conn.PageInfo), totalNote(conn.TotalCount, len(views))...)
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{
		Payload:     result,
		OperationID: &opID,
		Summary:     fmt.Sprintf("searched credentials (%d shown of %d)", result.Returned, conn.TotalCount),
	}, nil
}

// input is the credential as the resolver takes it.
func (f CredentialFields) input() (model.CreateCredentialInput, error) {
	credType, err := parseCredentialType(f.Type)
	if err != nil {
		return model.CreateCredentialInput{}, err
	}

	input := model.CreateCredentialInput{
		Name:        f.Name,
		Type:        credType,
		Username:    optionalString(f.Username),
		Realm:       optionalString(f.Realm),
		Password:    optionalString(f.Password),
		Key:         optionalString(f.Key),
		Passphrase:  optionalString(f.Passphrase),
		Certificate: optionalString(f.Certificate),
		PrivateKey:  optionalString(f.PrivateKey),
		Ticket:      optionalString(f.Ticket),
		Service:     optionalString(f.Service),
		ExpiresAt:   optionalString(f.ExpiresAt),
		Hash:        optionalString(f.Hash),
		Hex:         optionalString(f.Hex),
		Algorithm:   optionalString(f.Algorithm),
		Tags:        f.Tags,
	}
	if f.Validity != "" {
		validity, err := parseCredentialValidity(f.Validity)
		if err != nil {
			return model.CreateCredentialInput{}, err
		}
		input.Validity = &validity
	}
	for _, k := range f.Keys {
		input.Keys = append(input.Keys, &model.CredentialKeyInput{Name: k.Name, Content: k.Content})
	}
	for _, prop := range f.Properties {
		input.Properties = append(input.Properties, &model.CredentialPropertyInput{Name: prop.Name, Value: prop.Value})
	}
	return input, nil
}

func handleCreateCredential(ctx context.Context, s *Server, args createCredentialArgs) (toolResult, error) {
	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	input, err := args.CredentialFields.input()
	if err != nil {
		return toolResult{}, err
	}

	cred, err := s.deps.Credentials.CreateCredential(ctx, opID.String(), input)
	if err != nil {
		return toolResult{}, fmt.Errorf("failed to create credential: %w", err)
	}

	return toolResult{
		Payload:     toCredentialView(cred),
		OperationID: &opID,
		Summary:     fmt.Sprintf("recorded credential %s", cred.Name),
	}, nil
}

// buildUpdateCredentialInput turns a partial set of arguments into the
// resolver's input without touching anything the caller did not mention.
//
// The distinction is three-way and only survives if the arguments keep
// pointers and nil slices: a field can be left alone, set to a value, or
// emptied. Collapsing "not mentioned" into "empty" would let an agent
// correcting a password silently delete every key on the credential.
func buildUpdateCredentialInput(args updateCredentialArgs) (model.UpdateCredentialInput, error) {
	input := model.UpdateCredentialInput{
		Name:        args.Name,
		Username:    args.Username,
		Realm:       args.Realm,
		Password:    args.Password,
		Key:         args.Key,
		Passphrase:  args.Passphrase,
		Certificate: args.Certificate,
		PrivateKey:  args.PrivateKey,
		Ticket:      args.Ticket,
		Service:     args.Service,
		ExpiresAt:   args.ExpiresAt,
		Hash:        args.Hash,
		Hex:         args.Hex,
		Algorithm:   args.Algorithm,
		Tags:        args.Tags,
	}
	if args.Validity != nil {
		validity, err := parseCredentialValidity(*args.Validity)
		if err != nil {
			return input, err
		}
		input.Validity = &validity
	}
	if args.Type != nil {
		credType, err := parseCredentialType(*args.Type)
		if err != nil {
			return input, err
		}
		input.Type = &credType
	}
	// Non-nil and empty are different answers: one replaces the list, the
	// other clears it. Both differ from omitting the field.
	if args.Keys != nil {
		input.Keys = make([]*model.CredentialKeyInput, 0, len(args.Keys))
		for _, k := range args.Keys {
			input.Keys = append(input.Keys, &model.CredentialKeyInput{Name: k.Name, Content: k.Content})
		}
	}
	if args.Properties != nil {
		input.Properties = make([]*model.CredentialPropertyInput, 0, len(args.Properties))
		for _, prop := range args.Properties {
			input.Properties = append(input.Properties, &model.CredentialPropertyInput{Name: prop.Name, Value: prop.Value})
		}
	}
	return input, nil
}

// upperTrim normalises an enum the agent typed.
func upperTrim(v string) string { return strings.ToUpper(strings.TrimSpace(v)) }

// renamedCredentialTypes says where the old types with an obvious successor
// went, for an agent still using them.
var renamedCredentialTypes = map[string]models.CredentialType{
	"PASSWORD": models.CredentialTypePlaintext,
	"SSH_KEY":  models.CredentialTypeKey,
}

// parseCredentialType accepts a type in whatever case the agent typed, and
// refuses the rest by name, the old types with where they went.
func parseCredentialType(v string) (models.CredentialType, error) {
	t := models.CredentialType(upperTrim(v))
	if t.IsValid() {
		return t, nil
	}
	if now, ok := renamedCredentialTypes[string(t)]; ok {
		return "", refuse("type %q is not one of %s: it is %s now", v, models.CredentialTypeNames(), now)
	}
	return "", refuse("type %q is not one of %s (OTHER for what fits none)", v, models.CredentialTypeNames())
}

// credentialTypesDoc is the type table for a tool description: "PLAINTEXT
// (username, realm, password*), KEY (...)".
func credentialTypesDoc() string {
	parts := make([]string, 0, len(models.CredentialTypeSpecs()))
	for _, spec := range models.CredentialTypeSpecs() {
		fields := make([]string, len(spec.Fields))
		for i, f := range spec.Fields {
			fields[i] = string(f.Field)
			if f.Required {
				fields[i] += "*"
			}
		}
		parts = append(parts, fmt.Sprintf("%s (%s)", spec.Type, strings.Join(fields, ", ")))
	}
	return strings.Join(parts, ", ")
}

// parseCredentialValidity accepts the enum in whatever case the agent typed
// and refuses anything else by name, rather than quietly picking a state on
// its behalf — validity is a claim about the target, so a guess is worse than
// a refusal.
func parseCredentialValidity(v string) (models.CredentialValidity, error) {
	validity := models.CredentialValidity(upperTrim(v))
	if !validity.IsValid() {
		return "", refuse("validity %q is not one of UNKNOWN, VALID, INVALID", v)
	}
	return validity, nil
}

func parseCredentialValidities(vs []string) ([]models.CredentialValidity, error) {
	out := make([]models.CredentialValidity, 0, len(vs))
	for _, v := range vs {
		validity, err := parseCredentialValidity(v)
		if err != nil {
			return nil, err
		}
		out = append(out, validity)
	}
	return out, nil
}

// handleUpdateCredential applies a partial change to an existing credential.
//
// The common case is settling validity. A credential is recorded before
// anyone has tried it and stays UNKNOWN until somebody does; this is how an
// agent says which way it went once it has.
func handleUpdateCredential(ctx context.Context, s *Server, args updateCredentialArgs) (toolResult, error) {
	cred, err := s.loadCredential(ctx, args.CredentialID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}

	input, err := buildUpdateCredentialInput(args)
	if err != nil {
		return toolResult{}, err
	}

	updated, err := s.deps.Credentials.UpdateCredential(ctx, cred.CredentialID.String(), input)
	if err != nil {
		return toolResult{}, fmt.Errorf("failed to update credential: %w", err)
	}

	return toolResult{
		Payload:     toCredentialView(updated),
		OperationID: &cred.OperationID,
		Summary:     summarizeCredentialUpdate(cred, updated, args),
	}, nil
}

// summarizeCredentialUpdate is the line the operator sees in the activity
// rail. Validity leads when it changed, because that is the fact other people
// act on; then a change of type.
func summarizeCredentialUpdate(before, cred *models.Credential, args updateCredentialArgs) string {
	if args.Validity == nil && before.Type != cred.Type {
		return fmt.Sprintf("converted the credential %q from %s to %s", cred.Name, before.Type, cred.Type)
	}
	if args.Validity != nil {
		switch cred.Validity {
		case models.CredentialValidityValid:
			return fmt.Sprintf("marked the credential %q as working", cred.Name)
		case models.CredentialValidityInvalid:
			return fmt.Sprintf("marked the credential %q as not working", cred.Name)
		default:
			return fmt.Sprintf("marked the credential %q as untested", cred.Name)
		}
	}
	return fmt.Sprintf("updated the credential %q", cred.Name)
}

func handleGetCredential(ctx context.Context, s *Server, args getCredentialArgs) (toolResult, error) {
	cred, err := s.loadCredential(ctx, args.CredentialID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}

	view := struct {
		credentialView
		Key         string                   `json:"key,omitempty"`
		Certificate string                   `json:"certificate,omitempty"`
		PrivateKey  string                   `json:"private_key,omitempty"`
		Ticket      string                   `json:"ticket,omitempty"`
		Keys        []credentialKeyView      `json:"keys,omitempty"`
		Properties  []credentialPropertyView `json:"properties,omitempty"`
		Comments    []credentialCommentView  `json:"comments,omitempty"`
		Usage       *credentialUsageView     `json:"usage,omitempty"`
		// CrackedFrom are the hashes whose plaintext it is.
		CrackedFrom []hashView `json:"crackedFrom,omitempty"`
		Tasks       []linkView `json:"tasks,omitempty"`
		WikiPages   []linkView `json:"wikiPages,omitempty"`
		// Notes say what could not be read, the rest returned all the same.
		Notes []string `json:"notes,omitempty"`
	}{
		credentialView: toCredentialView(cred),
		Key:            credentialFieldShown(cred, models.CredentialFieldKey),
		Certificate:    credentialFieldShown(cred, models.CredentialFieldCertificate),
		PrivateKey:     credentialFieldShown(cred, models.CredentialFieldPrivateKey),
		Ticket:         credentialFieldShown(cred, models.CredentialFieldTicket),
	}

	for _, k := range cred.Keys {
		view.Keys = append(view.Keys, credentialKeyView{Name: k.Name, Content: k.Content})
	}
	for _, prop := range cred.Properties {
		view.Properties = append(view.Properties, credentialPropertyView{Name: prop.Name, Value: prop.Value})
	}
	// The comments' authors in one read, not one each.
	authors := map[uuid.UUID]string{}
	if s.deps.UserRepo != nil && len(cred.Comments) > 0 {
		ids := make([]uuid.UUID, 0, len(cred.Comments))
		for _, c := range cred.Comments {
			if _, seen := authors[c.AuthorID]; !seen {
				authors[c.AuthorID] = ""
				ids = append(ids, c.AuthorID)
			}
		}
		if users, err := s.deps.UserRepo.FindByIDs(ctx, ids); err == nil {
			for _, u := range users {
				authors[u.UserID] = u.Username
			}
		}
	}
	for _, c := range cred.Comments {
		view.Comments = append(view.Comments, credentialCommentView{
			Text: c.Text, Author: authors[c.AuthorID], CreatedAt: formatTime(c.CreatedAt),
		})
	}

	// Where it is used, and what points at it: each best-effort.
	if u, err := s.deps.Credentials.Usage(ctx, cred); err != nil {
		view.Notes = append(view.Notes, "where it is used could not be read")
	} else if u != nil {
		view.Usage = toCredentialUsageView(u)
	}
	if hashes, err := s.deps.Hashes.SourceHashesForCredential(ctx, cred); err != nil {
		view.Notes = append(view.Notes, "the hashes it was cracked from could not be read")
	} else {
		for _, h := range hashes {
			view.CrackedFrom = append(view.CrackedFrom, toHashListView(h))
		}
	}
	if tasks, err := s.deps.Tasks.TaskBacklinksForCredential(ctx, cred); err != nil {
		view.Notes = append(view.Notes, "the tasks linking it could not be read")
	} else {
		// The tasks an agent may see at all (task_scope.go): a colleague's
		// task is no more readable through a credential it links than on
		// the board.
		owner, err := agentOwnerID(ctx)
		if err != nil {
			return toolResult{}, err
		}
		withheld := 0
		for _, t := range tasks {
			if !taskInAgentScope(t, owner) {
				withheld++
				continue
			}
			view.Tasks = append(view.Tasks, linkView{ID: t.TaskID.String(), Name: t.Name, Stage: string(t.Stage)})
		}
		if withheld > 0 {
			view.Notes = append(view.Notes, fmt.Sprintf(
				"%d task(s) linking it are assigned to other operators and are not shown.", withheld))
		}
	}
	if docs, err := s.deps.WikiDocs.CredentialBacklinks(ctx, cred); err != nil {
		view.Notes = append(view.Notes, "the wiki pages mentioning it could not be read")
	} else {
		for _, d := range docs {
			view.WikiPages = append(view.WikiPages, linkView{ID: d.DocumentID.String(), Name: d.Title})
		}
	}

	// The secret material is never cut; the lists around it are, the least
	// needed first, when a long history makes the record outgrow the budget.
	lists := []listCut{cut("comments", &view.Comments), cut("wikiPages", &view.WikiPages), cut("tasks", &view.Tasks),
		cut("crackedFrom", &view.CrackedFrom)}
	if view.Usage != nil {
		lists = append(lists, cut("usage.endpoints", &view.Usage.Endpoints), cut("usage.targets", &view.Usage.Targets))
	}
	lists = append(lists, cut("properties", &view.Properties))
	cutNotes, err := fitView(&view, lists...)
	if err != nil {
		return toolResult{}, err
	}
	view.Notes = append(view.Notes, cutNotes...)
	return toolResult{
		Payload:     view,
		OperationID: &cred.OperationID,
		Summary:     fmt.Sprintf("read credential %s", cred.Name),
	}, nil
}

func handleAddCredentialComment(ctx context.Context, s *Server, args addCredentialCommentArgs) (toolResult, error) {
	cred, err := s.loadCredential(ctx, args.CredentialID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}

	updated, err := s.deps.Credentials.AddCredentialComment(ctx, args.CredentialID, args.Text)
	if err != nil {
		return toolResult{}, fmt.Errorf("failed to add comment: %w", err)
	}
	return toolResult{
		Payload:     toCredentialView(updated),
		OperationID: &cred.OperationID,
		Summary:     fmt.Sprintf("commented on credential %s", cred.Name),
	}, nil
}

// maxBulkCredentials is the most create_credentials takes in one call.
const maxBulkCredentials = 200

type createCredentialsArgs struct {
	IdempotencyKey
	OperationID string             `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
	Credentials []CredentialFields `json:"credentials"            jsonschema:"The credentials, 200 at most, each with create_credential's fields."`
}

type bulkCredentialMade struct {
	Index int    `json:"index"`
	ID    string `json:"id"`
	Name  string `json:"name"`
}

type bulkCredentialRefused struct {
	Index int    `json:"index"`
	Error string `json:"error"`
}

// handleCreateCredentials makes each credential as create_credential would,
// in order, past those refused: one call, one write against the rate limit.
func handleCreateCredentials(ctx context.Context, s *Server, args createCredentialsArgs) (toolResult, error) {
	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleOperator)
	if err != nil {
		return toolResult{}, err
	}
	switch n := len(args.Credentials); {
	case n == 0:
		return toolResult{}, refuse("credentials is empty: give the credentials to record.")
	case n > maxBulkCredentials:
		return toolResult{}, refuse("%d credentials is more than %d a call: send them in parts.", n, maxBulkCredentials)
	}
	out := struct {
		Made    []bulkCredentialMade    `json:"made"`
		Refused []bulkCredentialRefused `json:"refused,omitempty"`
	}{Made: []bulkCredentialMade{}}
	for i, f := range args.Credentials {
		input, err := f.input()
		var cred *models.Credential
		if err == nil {
			cred, err = s.deps.Credentials.CreateCredential(ctx, opID.String(), input)
		}
		if err != nil {
			_, msg, internal := apierr.Classify(err)
			if internal {
				s.deps.Logger.Warn("mcp: a credential of a bulk create failed", zap.Int("index", i), zap.Error(err))
				msg = "it could not be saved"
			}
			if isRefusal(err) {
				msg = err.Error()
			}
			out.Refused = append(out.Refused, bulkCredentialRefused{Index: i, Error: msg})
			continue
		}
		out.Made = append(out.Made, bulkCredentialMade{Index: i, ID: cred.CredentialID.String(), Name: cred.Name})
	}
	return toolResult{
		Payload:     out,
		OperationID: &opID,
		Summary:     fmt.Sprintf("recorded %d of %d credentials", len(out.Made), len(args.Credentials)),
	}, nil
}

type listCredentialTagsArgs struct {
	OperationID string `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
}

func handleListCredentialTags(ctx context.Context, s *Server, args listCredentialTagsArgs) (toolResult, error) {
	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}
	tags, err := s.deps.Credentials.CredentialTags(ctx, opID.String())
	if err != nil {
		return toolResult{}, fmt.Errorf("failed to list credential tags: %w", err)
	}
	if tags == nil {
		tags = []string{}
	}
	return toolResult{
		Payload: struct {
			Tags []string `json:"tags"`
		}{tags},
		OperationID: &opID,
		Summary:     fmt.Sprintf("listed %d credential tags", len(tags)),
	}, nil
}

// toCredentialUsageView is a credential's usage as an agent reads it.
func toCredentialUsageView(u *model.CredentialUsage) *credentialUsageView {
	out := &credentialUsageView{Builds: u.Builds, Tasks: u.Tasks}
	for _, t := range u.Targets {
		v := credentialTargetUseView{ID: t.ID, Name: t.Name, Module: t.ModuleName, Kind: t.Kind}
		if t.Login != nil {
			v.Login = &credentialLoginView{Accepted: t.Login.Accepted, At: t.Login.At}
		}
		out.Targets = append(out.Targets, v)
	}
	for _, e := range u.Endpoints {
		out.Endpoints = append(out.Endpoints, credentialEndpointUseView{ID: e.ID, Name: e.Name, Module: e.ModuleName, Kind: e.Kind})
	}
	return out
}
