package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/qiniu/qmgo/field"
)

// Build recipes (contracts/build-recipes.md): global, reusable DAG templates of
// minion build, external input, and bundle steps orchestrated by core.

const (
	RecipeNodeKindMinion = "minion"
	RecipeNodeKindInput  = "input"
	RecipeNodeKindBundle = "bundle"

	MaxRecipeNodes             = 32
	MaxRecipeEdges             = 64
	MaxRecipeNameLength        = 120
	MaxRecipeDescriptionLength = 1000
	MaxRecipeNodeLabelLength   = 120
)

// BuildRecipe is a saved, globally visible build-and-bundle recipe.
type BuildRecipe struct {
	field.DefaultField `bson:",inline"`

	RecipeID      uuid.UUID         `bson:"recipe_id" json:"recipe_id"`
	Name          string            `bson:"name" json:"name"`
	Description   string            `bson:"description,omitempty" json:"description,omitempty"`
	Nodes         []BuildRecipeNode `bson:"nodes" json:"nodes"`
	Edges         []BuildRecipeEdge `bson:"edges" json:"edges"`
	OwnerUserID   uuid.UUID         `bson:"owner_user_id" json:"owner_user_id"`
	OwnerUsername string            `bson:"owner_username" json:"owner_username"`
	CreatedAt     time.Time         `bson:"created_at" json:"created_at"`
	UpdatedAt     time.Time         `bson:"updated_at" json:"updated_at"`
}

// BuildRecipeNode is one node in a recipe DAG.
type BuildRecipeNode struct {
	ID        string  `bson:"id" json:"id"`
	Kind      string  `bson:"kind" json:"kind"`
	Label     string  `bson:"label,omitempty" json:"label,omitempty"`
	PositionX float64 `bson:"position_x" json:"position_x"`
	PositionY float64 `bson:"position_y" json:"position_y"`

	// For minion and bundle nodes:
	ModuleName    string   `bson:"module_name,omitempty" json:"module_name,omitempty"`
	Target        string   `bson:"target,omitempty" json:"target,omitempty"`
	SchemaVersion int      `bson:"schema_version,omitempty" json:"schema_version,omitempty"`
	Platform      string   `bson:"platform,omitempty" json:"platform,omitempty"`
	Values        JSONMap  `bson:"values,omitempty" json:"values,omitempty"`
	AskFields     []string `bson:"ask_fields,omitempty" json:"ask_fields,omitempty"`

	// For minion nodes (Commands uses bson:"commands" without omitempty so an
	// explicit empty []string{} — meaning required commands only — is preserved
	// separately from nil, which selects the target's default commands):
	Commands         []string       `bson:"commands" json:"commands,omitempty"`
	AskCommands      bool           `bson:"ask_commands,omitempty" json:"ask_commands,omitempty"`
	CommandLoader    *bool          `bson:"command_loader,omitempty" json:"command_loader,omitempty"`
	Compression      *bool          `bson:"compression,omitempty" json:"compression,omitempty"`
	UniqueErrorCodes *bool          `bson:"unique_error_codes,omitempty" json:"unique_error_codes,omitempty"`
	MaxTasks         *int           `bson:"max_tasks,omitempty" json:"max_tasks,omitempty"`
	Failover         *BuildFailover `bson:"failover,omitempty" json:"failover,omitempty"`

	// For input root nodes:
	AllowFiles bool                   `bson:"allow_files,omitempty" json:"allow_files,omitempty"`
	Accepts    *RecipeArtifactAccepts `bson:"accepts,omitempty" json:"accepts,omitempty"`
}

// RecipeArtifactAccepts stores protocol.ArtifactAccepts JSON-faithfully in BSON
// (preserving snake_case keys such as exclude_traits).
type RecipeArtifactAccepts protocol.ArtifactAccepts

func NewRecipeArtifactAccepts(a *protocol.ArtifactAccepts) *RecipeArtifactAccepts {
	if a == nil {
		return nil
	}
	cp := RecipeArtifactAccepts(*a)
	return &cp
}

func (a *RecipeArtifactAccepts) Protocol() *protocol.ArtifactAccepts {
	if a == nil {
		return nil
	}
	cp := protocol.ArtifactAccepts(*a)
	return &cp
}

func (a RecipeArtifactAccepts) MarshalBSON() ([]byte, error) {
	return jsonToBSONDoc(protocol.ArtifactAccepts(a))
}

func (a *RecipeArtifactAccepts) UnmarshalBSON(data []byte) error {
	var p protocol.ArtifactAccepts
	if err := bsonDocToJSON(data, &p); err != nil {
		return err
	}
	*a = RecipeArtifactAccepts(p)
	return nil
}

// BuildRecipeEdge connects a source node's output artifact to a target node's
// declared input slot.
type BuildRecipeEdge struct {
	ID           string `bson:"id" json:"id"`
	SourceNodeID string `bson:"source_node_id" json:"source_node_id"`
	TargetNodeID string `bson:"target_node_id" json:"target_node_id"`
	TargetSlot   string `bson:"target_slot" json:"target_slot"`
	Position     int    `bson:"position" json:"position"`
	FileName     string `bson:"file_name,omitempty" json:"file_name,omitempty"`
	AskFileName  bool   `bson:"ask_file_name,omitempty" json:"ask_file_name,omitempty"`
}

// BuildRecipeSnapshot is stored on the sink bundle Build produced by a recipe
// run so Build again and overview metadata survive edits or deletion of the
// saved recipe.
type BuildRecipeSnapshot struct {
	RecipeID   *uuid.UUID        `bson:"recipe_id,omitempty" json:"recipe_id,omitempty"`
	RecipeName string            `bson:"recipe_name,omitempty" json:"recipe_name,omitempty"`
	Nodes      []BuildRecipeNode `bson:"nodes" json:"nodes"`
	Edges      []BuildRecipeEdge `bson:"edges" json:"edges"`
}
