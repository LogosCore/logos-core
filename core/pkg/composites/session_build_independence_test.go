package composites

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

type goneBuilds struct{}

func (goneBuilds) FindByBuildID(context.Context, uuid.UUID) (*models.Build, error) {
	return nil, repository.ErrNotFound
}

func TestCompositeReadSurvivesBuildDeletion(t *testing.T) {
	r := newRig(t)
	r.session.ModuleName = r.build.ModuleName
	r.session.Target = r.build.Target
	r.session.CopyBuild(r.build)
	r.svc.builds = goneBuilds{}

	task := &models.MinionTask{
		TaskID:    uuid.New(),
		SessionID: r.session.SessionID,
		Command:   "bundle",
	}
	lk, gone, err := r.svc.read(context.Background(), task)
	if err != nil || gone != "" || lk == nil {
		t.Fatalf("read after build deletion: lk=%v gone=%q err=%v", lk, gone, err)
	}
	if lk.build.ModuleName != r.build.ModuleName || len(lk.build.Commands) != len(r.build.Commands) {
		t.Fatalf("unexpected synthetic build: %+v", lk.build)
	}
}
