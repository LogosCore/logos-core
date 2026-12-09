package channelendpoints

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/qiniu/qmgo"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// fakeRegistry maps a channel kind to its latest schema.
type fakeRegistry map[string]protocol.ConnectionSchema

func (f fakeRegistry) LatestConnectionSchemas(context.Context) (map[string]*models.ModuleConnectionSchema, error) {
	out := map[string]*models.ModuleConnectionSchema{}
	for k, s := range f {
		out[k] = &models.ModuleConnectionSchema{ConnectionSchema: s}
	}
	return out, nil
}

// LatestIcons gives every channel kind icons naming it.
func (f fakeRegistry) LatestIcons(_ context.Context, moduleType string) (map[string]models.ModuleIcon, error) {
	out := map[string]models.ModuleIcon{}
	if moduleType == protocol.ServiceChannel {
		for k := range f {
			out[k] = models.ModuleIcon{Icon: "<svg " + k + "/>", IconLight: "<svg " + k + " light/>"}
		}
	}
	return out, nil
}

func (f fakeRegistry) LatestConnectionSchema(_ context.Context, moduleName string) (*models.ModuleConnectionSchema, error) {
	s, ok := f[moduleName]
	if !ok {
		return nil, nil
	}
	return &models.ModuleConnectionSchema{ConnectionSchema: s}, nil
}

type fakeRepo struct {
	rows map[uuid.UUID]*models.ChannelEndpoint
}

func (r *fakeRepo) FindByCredentialID(_ context.Context, id uuid.UUID, _ int64) ([]models.ChannelEndpoint, error) {
	var out []models.ChannelEndpoint
	for _, ep := range r.rows {
		for _, c := range ep.CredentialIDs {
			if c == id {
				out = append(out, *ep)
			}
		}
	}
	return out, nil
}

// FindByOperationIDWithCursor applies the kind filter; paging and search are
// the repository's, tested against Mongo.
func (f *fakeRepo) FindByOperationIDWithCursor(_ context.Context, operationID uuid.UUID, filter repository.ChannelEndpointFilter, _ *pagination.Cursor, _ int64, _ bool) ([]models.ChannelEndpoint, error) {
	var out []models.ChannelEndpoint
	for _, ep := range f.rows {
		if ep.OperationID == operationID && (len(filter.ModuleNames) == 0 || slices.Contains(filter.ModuleNames, ep.ModuleName)) {
			out = append(out, *ep)
		}
	}
	return out, nil
}

func (f *fakeRepo) CountByOperationID(ctx context.Context, operationID uuid.UUID, filter repository.ChannelEndpointFilter) (int64, error) {
	eps, err := f.FindByOperationIDWithCursor(ctx, operationID, filter, nil, 0, true)
	return int64(len(eps)), err
}

func (f *fakeRepo) SlugTaken(_ context.Context, operationID uuid.UUID, slug string) (bool, error) {
	for _, ep := range f.rows {
		if ep.OperationID == operationID && ep.Slug == slug {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeRepo) BackfillSearchText(context.Context) (int64, error) { return 0, nil }

func (f *fakeRepo) BackfillSlugs(context.Context) (int64, error) { return 0, nil }

func (f *fakeRepo) FindByEndpointID(_ context.Context, id uuid.UUID) (*models.ChannelEndpoint, error) {
	ep, ok := f.rows[id]
	if !ok {
		return nil, qmgo.ErrNoSuchDocuments
	}
	cp := *ep
	return &cp, nil
}

func (f *fakeRepo) Insert(_ context.Context, ep *models.ChannelEndpoint) error {
	for _, r := range f.rows {
		if r.OperationID == ep.OperationID && r.Slug == ep.Slug {
			return repository.ErrChannelEndpointSlugTaken
		}
	}
	if ep.EndpointID == uuid.Nil {
		ep.EndpointID = uuid.New()
	}
	ep.Id, ep.Revision = primitive.NewObjectID(), 1
	cp := *ep
	f.rows[ep.EndpointID] = &cp
	return nil
}

func (f *fakeRepo) Update(_ context.Context, ep *models.ChannelEndpoint) error {
	r, ok := f.rows[ep.EndpointID]
	if !ok || r.Revision != ep.Revision {
		return repository.ErrChannelEndpointConflict
	}
	for id, o := range f.rows {
		if id != ep.EndpointID && o.OperationID == ep.OperationID && o.Slug == ep.Slug {
			return repository.ErrChannelEndpointSlugTaken
		}
	}
	ep.Revision++
	cp := *ep
	f.rows[ep.EndpointID] = &cp
	return nil
}

func (f *fakeRepo) DeleteByOperationID(_ context.Context, operationID uuid.UUID) error {
	for id, ep := range f.rows {
		if ep.OperationID == operationID {
			delete(f.rows, id)
		}
	}
	return nil
}

func (f *fakeRepo) Delete(_ context.Context, id uuid.UUID) (bool, error) {
	_, ok := f.rows[id]
	delete(f.rows, id)
	return ok, nil
}

func (f *fakeRepo) BackfillEndpointIDs(context.Context) (int64, error) { return 0, nil }

var opA, opB = uuid.New(), uuid.New()

const rc, rp = protocol.KindReverseCall, protocol.KindReversePersistent

var callFields = []protocol.FieldSpec{
	{Key: "base_url", Type: protocol.FieldURL, Required: true, Pattern: `^https?://[^/?#\s]+$`},
	{Key: "tls_verify", Type: protocol.FieldBool, Default: false},
	{Key: "token", Type: protocol.FieldSecret},
	{Key: "user_agent", Type: protocol.FieldString},
}

var schema = protocol.ConnectionSchema{
	SchemaVersion: protocol.ConnectionSchemaV2,
	Version:       1,
	Kinds: map[string]protocol.ConnectionKind{
		rc: {Fields: callFields},
		rp: {Fields: []protocol.FieldSpec{
			{Key: "base_url", Type: protocol.FieldURL, Required: true},
			{Key: "backoff", Type: protocol.FieldDuration, Default: "1m"},
		}},
	},
}

func newService() (*Service, *fakeRepo, fakeRegistry) {
	repo := &fakeRepo{rows: map[uuid.UUID]*models.ChannelEndpoint{}}
	reg := fakeRegistry{"http": schema}
	return NewService(repo, reg), repo, reg
}

func TestCreateValidatesAndNormalizes(t *testing.T) {
	svc, _, _ := newService()
	ctx := context.Background()
	v, err := svc.Create(ctx, opA, "http", Input{Kind: rc, Name: "edge-eu", Values: map[string]any{
		"base_url": "https://edge.example.com", "user_agent": "", "token": "s3cret",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := v.Values["user_agent"]; ok {
		t.Error("empty string stored")
	}
	if v.SchemaVersion != 1 || v.ModuleName != "http" || len(v.Problems) != 0 {
		t.Errorf("view = %+v", v)
	}

	var ve *ValidationError
	_, err = svc.Create(ctx, opA, "http", Input{Kind: rc, Name: "bad", Values: map[string]any{"base_url": "https://x.example.com/path"}})
	if !errors.As(err, &ve) || ve.Problems["base_url"] == "" {
		t.Errorf("path in base_url: %v", err)
	}
	if _, err = svc.Create(ctx, opA, "http", Input{Kind: rc, Name: "edge-eu", Slug: "edge-eu", Values: map[string]any{"base_url": "https://b.example.com"}}); !errors.As(err, &ve) {
		t.Errorf("duplicate slug: %v", err)
	}
	if _, err = svc.Create(ctx, opA, "http", Input{Kind: rc, Name: "Edge", Slug: "Edge EU", Values: map[string]any{"base_url": "https://b.example.com"}}); !errors.As(err, &ve) {
		t.Errorf("bad slug: %v", err)
	}
	for _, name := range []string{"", "  ", "two\nlines", strings.Repeat("é", MaxNameLength+1)} {
		if _, err = svc.Create(ctx, opA, "http", Input{Kind: rc, Name: name, Values: map[string]any{"base_url": "https://b.example.com"}}); !errors.As(err, &ve) {
			t.Errorf("name %q: %v", name, err)
		}
	}
	if _, err = svc.Create(ctx, opA, "telegram", Input{Kind: rc, Name: "tg", Values: map[string]any{}}); !errors.As(err, &ve) {
		t.Errorf("kind without schema: %v", err)
	}
}

func TestDescriptionLengthCountsCharacters(t *testing.T) {
	svc, _, _ := newService()
	ctx := context.Background()
	// Two bytes each: a byte count would refuse the first.
	fits := strings.Repeat("é", MaxDescriptionLength)
	if _, err := svc.Create(ctx, opA, "http", Input{Kind: rc, Name: "fits", Description: fits, Values: map[string]any{"base_url": "https://a.example.com"}}); err != nil {
		t.Errorf("a description of %d characters: %v", MaxDescriptionLength, err)
	}
	var ve *ValidationError
	if _, err := svc.Create(ctx, opA, "http", Input{Kind: rc, Name: "over", Description: fits + "é", Values: map[string]any{"base_url": "https://a.example.com"}}); !errors.As(err, &ve) {
		t.Errorf("a description of %d characters: %v", MaxDescriptionLength+1, err)
	}
}

func TestUpdateReplacesValuesAndChecksRevision(t *testing.T) {
	svc, _, _ := newService()
	ctx := context.Background()
	v, err := svc.Create(ctx, opA, "http", Input{Kind: rc, Name: "edge", Values: map[string]any{"base_url": "https://a.example.com", "token": "s3cret"}})
	if err != nil {
		t.Fatal(err)
	}
	id := v.EndpointID.String()
	v, err = svc.Update(ctx, id, 1, Input{Kind: rc, Name: "edge", Values: map[string]any{"base_url": "https://b.example.com"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := v.Values["token"]; ok || v.Values["base_url"] != "https://b.example.com" || v.Revision != 2 {
		t.Errorf("after update = %+v", v.ChannelEndpoint)
	}
	var conflict *ConflictError
	if _, err = svc.Update(ctx, id, 1, Input{Kind: rc, Name: "edge", Values: map[string]any{"base_url": "https://c.example.com"}}); !errors.As(err, &conflict) {
		t.Errorf("stale revision: %v", err)
	}
}

// Names are any text and may repeat; slugs are made from them, unique in an
// operation, and made again when the name changes.
func TestNamesAndSlugs(t *testing.T) {
	svc, _, _ := newService()
	ctx := context.Background()
	in := Input{Kind: rc, Name: "localhost:8090 (dev)", Values: map[string]any{"base_url": "https://a.example.com"}}
	first, err := svc.Create(ctx, opA, "http", in)
	if err != nil || first.Name != "localhost:8090 (dev)" || first.Slug != "localhost-8090-dev" {
		t.Fatalf("first: %+v %v", first.ChannelEndpoint, err)
	}
	second, err := svc.Create(ctx, opA, "http", in)
	if err != nil || second.Name != first.Name || second.Slug != "localhost-8090-dev-2" {
		t.Fatalf("same name again: %+v %v", second.ChannelEndpoint, err)
	}
	if other, err := svc.Create(ctx, opB, "http", in); err != nil || other.Slug != first.Slug {
		t.Errorf("another operation: %+v %v", other.ChannelEndpoint, err)
	}
	var ve *ValidationError
	if _, err := svc.Create(ctx, opA, "http", Input{Kind: rc, Name: "x", Slug: first.Slug, Values: in.Values}); !errors.As(err, &ve) {
		t.Errorf("a taken slug given: %v", err)
	}
	same, err := svc.Update(ctx, first.EndpointID.String(), first.Revision, Input{Kind: rc, Name: "LOCALHOST 8090 dev", Values: in.Values})
	if err != nil || same.Slug != first.Slug {
		t.Errorf("a name making the same slug keeps it: %+v %v", same.ChannelEndpoint, err)
	}
	renamed, err := svc.Update(ctx, first.EndpointID.String(), same.Revision, Input{Kind: rc, Name: "Dev box", Values: in.Values})
	if err != nil || renamed.Name != "Dev box" || renamed.Slug != "dev-box" {
		t.Errorf("a rename makes a new slug: %+v %v", renamed.ChannelEndpoint, err)
	}
	reslugged, err := svc.Update(ctx, first.EndpointID.String(), renamed.Revision, Input{Kind: rc, Name: "Dev box", Slug: "box", Values: in.Values})
	if err != nil || reslugged.Slug != "box" {
		t.Errorf("a new slug: %+v %v", reslugged.ChannelEndpoint, err)
	}
	if _, err := svc.Update(ctx, first.EndpointID.String(), reslugged.Revision, Input{Kind: rc, Name: "Dev box", Slug: second.Slug, Values: in.Values}); !errors.As(err, &ve) {
		t.Errorf("another endpoint's slug: %v", err)
	}
	if list, _ := svc.List(ctx, opB, repository.ChannelEndpointFilter{}, nil, 20, true); len(list) != 1 {
		t.Errorf("operation B lists %d endpoints", len(list))
	}
	kinds, err := svc.Kinds(ctx)
	if err != nil || len(kinds) != 1 || kinds[0].ModuleName != "http" || kinds[0].Icon != "<svg http/>" ||
		kinds[0].IconLight != "<svg http light/>" {
		t.Errorf("kinds = %+v (%v)", kinds, err)
	}
}

func TestSlugify(t *testing.T) {
	for in, want := range map[string]string{
		"edge-eu":               "edge-eu",
		"Edge EU (CDN)":         "edge-eu-cdn",
		"localhost:8090":        "localhost-8090",
		"  --Mixed__Case.v2--":  "mixed__case.v2",
		"..dots first":          "dots-first",
		"привет":                "endpoint",
		"":                      "endpoint",
		strings.Repeat("a", 70): strings.Repeat("a", 63),
	} {
		if got := Slugify(in); got != want || !slugPattern.MatchString(got) {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestExportAndProblems(t *testing.T) {
	svc, _, reg := newService()
	ctx := context.Background()
	v, err := svc.Create(ctx, opA, "http", Input{Kind: rc, Name: "edge", Values: map[string]any{"base_url": "https://a.example.com", "token": "s3cret"}})
	if err != nil {
		t.Fatal(err)
	}
	doc, err := svc.Export(ctx, v.EndpointID.String())
	if err != nil {
		t.Fatal(err)
	}
	params := doc.Params
	if doc.Format != protocol.ChannelEndpointExportV2 || doc.Name != v.Slug || doc.Kind != rc || doc.Channel.SchemaVersion != 1 ||
		params["base_url"] != "https://a.example.com" || params["tls_verify"] != false || params["token"] != "s3cret" {
		t.Errorf("export = %+v", doc)
	}

	// The channel declares a new schema version whose reverse-call requires
	// another field.
	next := schema
	next.Version = 2
	next.Kinds = map[string]protocol.ConnectionKind{
		rc: {Fields: append([]protocol.FieldSpec{{Key: "region", Type: protocol.FieldString, Required: true}}, callFields...)},
	}
	reg["http"] = next

	got, err := svc.Get(ctx, v.EndpointID.String())
	if err != nil {
		t.Fatal(err)
	}
	if !got.SchemaChanged() || got.Problems["region"] == "" {
		t.Errorf("after schema change: changed=%v problems=%v", got.SchemaChanged(), got.Problems)
	}
	var ve *ValidationError
	if _, err := svc.Export(ctx, v.EndpointID.String()); !errors.As(err, &ve) {
		t.Errorf("export with problems: %v", err)
	}

	delete(reg, "http")
	list, err := svc.List(ctx, opA, repository.ChannelEndpointFilter{ModuleNames: []string{"http"}}, nil, 20, true)
	if err != nil || len(list) != 1 || list[0].Problems[""] == "" {
		t.Errorf("no schema left: %v %+v", err, list)
	}
	if err := svc.Delete(ctx, v.EndpointID.String()); err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(ctx, v.EndpointID.String()); !errors.Is(err, ErrNotFound) {
		t.Errorf("second delete: %v", err)
	}
}

// TestFreeSlug pins the slugs the forms suggest: slug+tag, then -2, -3…
// past the taken ones, the base shortened so the whole fits a slug.
func TestFreeSlug(t *testing.T) {
	svc, repo, _ := newService()
	ctx := context.Background()
	for _, slug := range []string{"edge", "edge-dup", "edge-dup-2", strings.Repeat("a", 63)} {
		repo.rows[uuid.New()] = &models.ChannelEndpoint{OperationID: opA, Slug: slug}
	}
	for _, c := range []struct{ text, tag, want string }{
		{"fresh", "", "fresh"},
		{"Edge", "", "edge-2"},
		{"edge", "-dup", "edge-dup-3"},
		{"edge", "-x", "edge-x"},
		{strings.Repeat("a", 70), "", strings.Repeat("a", 61) + "-2"},
		{strings.Repeat("b", 70), "-dup", strings.Repeat("b", 59) + "-dup"},
	} {
		got, err := svc.FreeSlug(ctx, opA, c.text, c.tag)
		if err != nil || got != c.want {
			t.Errorf("FreeSlug(%q, %q) = %q %v, want %q", c.text, c.tag, got, err, c.want)
		}
	}
	if got, _ := svc.FreeSlug(ctx, opB, "edge", ""); got != "edge" {
		t.Errorf("another operation's slugs count: %q", got)
	}
}

// Each connection kind has its own fields: an endpoint is checked, stored and
// exported by its kind's, and a kind the channel does not carry is refused.
func TestKinds(t *testing.T) {
	svc, _, _ := newService()
	ctx := context.Background()
	v, err := svc.Create(ctx, opA, "http", Input{Kind: rp, Name: "ws", Values: map[string]any{"base_url": "https://a.example.com"}})
	if err != nil || v.Kind != rp || len(v.Problems) != 0 {
		t.Fatalf("reverse-persistent: %v %+v", err, v)
	}
	doc, err := svc.Export(ctx, v.EndpointID.String())
	if err != nil || doc.Kind != rp || doc.Params["backoff"] != "1m" {
		t.Fatalf("export %+v: %v", doc, err)
	}
	var ve *ValidationError
	if _, err := svc.Update(ctx, v.EndpointID.String(), v.Revision, Input{Kind: rc, Name: "ws", Values: map[string]any{
		"base_url": "https://a.example.com", "backoff": "2m",
	}}); !errors.As(err, &ve) || ve.Problems["backoff"] == "" {
		t.Errorf("reverse-call took the persistent kind's field: %v", err)
	}
	for _, kind := range []string{"", protocol.KindBindCall, "carrier-pigeon"} {
		if _, err := svc.Create(ctx, opA, "http", Input{Kind: kind, Name: "x", Values: map[string]any{"base_url": "https://a.example.com"}}); !errors.As(err, &ve) || ve.Problems["kind"] == "" {
			t.Errorf("kind %q: %v", kind, err)
		}
	}
	moved, err := svc.Update(ctx, v.EndpointID.String(), v.Revision, Input{Kind: rc, Name: "ws", Values: map[string]any{"base_url": "https://a.example.com"}})
	if err != nil || moved.Kind != rc {
		t.Errorf("kind change: %v %+v", err, moved)
	}
}

func (*fakeRepo) FindByCredentialIDs(context.Context, []uuid.UUID) ([]models.ChannelEndpoint, error) {
	return nil, nil
}
