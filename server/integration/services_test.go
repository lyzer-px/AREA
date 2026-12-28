package integration

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/repositories"
	"github.com/lyzer-px/AREA/server/internal/services/discord"
	"github.com/lyzer-px/AREA/server/internal/services/timeblock"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// Case 1: SyncStates adds a row for a new service, and never changes a row an admin set.
func TestSyncStates(t *testing.T) {
	db := newDB(t)
	ctx := context.Background()
	repo := repositories.NewServices(db)
	reason := "maintenance"
	if err := db.Create(&models.ServiceState{ID: "discord", Enabled: false, DisabledReason: &reason}).Error; err != nil {
		t.Fatal(err)
	}
	reg, err := catalog.NewRegistry(timeblock.New(), discord.New("id", "secret", discord.BaseURL))
	if err != nil {
		t.Fatal(err)
	}
	for range 2 { // every start syncs: the second one changes nothing
		if err := reg.SyncStates(ctx, repo); err != nil {
			t.Fatal(err)
		}
	}
	states, err := repo.States(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if s := states["timeblock"]; !s.Enabled || s.DisabledReason != nil || s.UpdatedAt.IsZero() {
		t.Errorf("timeblock = %+v, want a new enabled row", s)
	}
	if s := states["discord"]; s.Enabled || s.DisabledReason == nil || *s.DisabledReason != reason {
		t.Errorf("discord = %+v, want disabled for %q", s, reason)
	}

	views, err := usecases.NewCatalog(reg, repo, repositories.NewSubscriptions(db)).List(ctx, uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	if !views[0].Enabled || views[1].Enabled {
		t.Errorf("catalogue: timeblock %v, discord %v, want true, false", views[0].Enabled, views[1].Enabled)
	}
}

// A reason exactly while disabled: the table refuses the other two combinations.
func TestServiceStateCheck(t *testing.T) {
	db := newDB(t)
	reason := "x"
	for _, s := range []models.ServiceState{{ID: "a", Enabled: true, DisabledReason: &reason}, {ID: "b", Enabled: false}} {
		if err := db.Select("id", "enabled", "disabled_reason").Create(&s).Error; err == nil {
			t.Errorf("%+v stored, want refused", s)
		}
	}
}
