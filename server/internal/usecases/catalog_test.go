package usecases

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/services/discord"
	"github.com/lyzer-px/AREA/server/internal/services/timeblock"
)

type fakeStates map[string]models.ServiceState

func (f fakeStates) States(context.Context) (map[string]models.ServiceState, error) { return f, nil }

type fakeSubs map[string]models.Subscription

func (f fakeSubs) ByUser(context.Context, uuid.UUID) (map[string]models.Subscription, error) {
	return f, nil
}

func TestCatalogEnabled(t *testing.T) {
	reason := "maintenance"
	tests := []struct {
		name                       string
		discordID                  string
		states                     fakeStates
		wantTimeblock, wantDiscord bool
	}{
		{"both enabled", "id", fakeStates{"timeblock": {ID: "timeblock", Enabled: true}, "discord": {ID: "discord", Enabled: true}}, true, true},
		// Case 3: Discord's variables empty.
		{"Discord variables empty", "", fakeStates{"timeblock": {ID: "timeblock", Enabled: true}, "discord": {ID: "discord", Enabled: true}}, true, false},
		{"disabled by an admin", "id", fakeStates{"timeblock": {ID: "timeblock", DisabledReason: &reason}, "discord": {ID: "discord", Enabled: true}}, false, true},
		{"no row yet", "id", fakeStates{}, false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			secret := ""
			if tc.discordID != "" {
				secret = "secret"
			}
			reg, err := catalog.NewRegistry(timeblock.New(), discord.New(tc.discordID, secret, discord.BaseURL))
			if err != nil {
				t.Fatal(err)
			}
			views, err := NewCatalog(reg, tc.states, fakeSubs{}).List(context.Background(), uuid.New())
			if err != nil {
				t.Fatal(err)
			}
			if len(views) != 2 || views[0].ID() != "timeblock" || views[1].ID() != "discord" {
				t.Fatalf("views = %v, want timeblock then discord", views)
			}
			if views[0].Enabled != tc.wantTimeblock || views[1].Enabled != tc.wantDiscord {
				t.Errorf("enabled = %v, %v, want %v, %v", views[0].Enabled, views[1].Enabled, tc.wantTimeblock, tc.wantDiscord)
			}
		})
	}
}

func TestCatalogGetUnknown(t *testing.T) {
	reg, _ := catalog.NewRegistry(timeblock.New())
	_, err := NewCatalog(reg, fakeStates{}, fakeSubs{}).Get(context.Background(), uuid.New(), "nope")
	var e *Error
	if !errors.As(err, &e) || e.Kind != KindNotFound {
		t.Fatalf("error = %v, want not found", err)
	}
}
