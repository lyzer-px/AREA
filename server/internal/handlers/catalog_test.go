package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/google/uuid"
	"github.com/lyzer-px/AREA/server/config"
	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/services/discord"
	"github.com/lyzer-px/AREA/server/internal/services/timeblock"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

type allEnabled struct{}

func (allEnabled) ByUser(context.Context, uuid.UUID) (map[string]models.Subscription, error) {
	return nil, nil
}

func (allEnabled) States(context.Context) (map[string]models.ServiceState, error) {
	return map[string]models.ServiceState{"timeblock": {Enabled: true}, "discord": {Enabled: true}}, nil
}

// catalogRouter has the real catalogue, with Discord's variables empty.
func catalogRouter(t *testing.T) http.Handler {
	t.Helper()
	reg, err := catalog.NewRegistry(timeblock.New(), discord.New("", "", discord.BaseURL))
	if err != nil {
		t.Fatal(err)
	}
	return NewRouter(Deps{Config: &config.Config{Version: testVersion}, Log: slog.New(slog.DiscardHandler),
		SignIn: &tokenSignIn{}, Catalog: usecases.NewCatalog(reg, allEnabled{}, allEnabled{})})
}

func signedGet(h http.Handler, target string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, target, nil)
	req.Header.Set("Authorization", "Bearer user-token")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// Cases 2 and 3: the list, with Discord disabled while its variables are empty.
func TestListServices(t *testing.T) {
	rec := signedGet(catalogRouter(t), "/services")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var body struct {
		Services []map[string]any `json:"services"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Services) != 2 {
		t.Fatalf("services = %v", body.Services)
	}
	tb, dc := body.Services[0], body.Services[1]
	if tb["id"] != "timeblock" || tb["enabled"] != true || dc["id"] != "discord" || dc["enabled"] != false {
		t.Errorf("services = %v", body.Services)
	}
	wantAction := map[string]any{"id": "every", "name": "Every", "description": "Every N minutes, hours, days, months or years, in a time zone"}
	if a := tb["actions"].([]any); len(a) != 1 || !reflect.DeepEqual(a[0], wantAction) {
		t.Errorf("timeblock actions = %v: a summary has only id, name and description", a)
	}
	if r := dc["reactions"].([]any); len(r) != 1 || r[0].(map[string]any)["id"] != "send_message" {
		t.Errorf("discord reactions = %v", r)
	}
}

// Case 2: one service, with its detection, fields and published keys.
func TestGetService(t *testing.T) {
	rec := signedGet(catalogRouter(t), "/services/timeblock")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var body serviceDetail
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	a := body.Actions[0]
	if body.ID != "timeblock" || len(body.Reactions) != 0 || a.Detection != "clock" {
		t.Errorf("service = %+v", body)
	}
	wantFields := []fieldOutput{
		{Name: "value", Type: "integer", Required: true},
		{Name: "unit", Type: "string", Required: true, Options: []string{"minutes", "hours", "days", "months", "years"}},
		{Name: "time_zone", Type: "string"},
	}
	if !reflect.DeepEqual(a.Fields, wantFields) {
		t.Errorf("fields = %+v", a.Fields)
	}
	wantKeys := []keyOutput{{"time", "string"}, {"date", "string"}, {"weekday", "string"}}
	if !reflect.DeepEqual(a.Publishes, wantKeys) {
		t.Errorf("publishes = %+v", a.Publishes)
	}
}

func TestGetServiceErrors(t *testing.T) {
	h := catalogRouter(t)
	checkProblem(t, signedGet(h, "/services/nope"), http.StatusNotFound, "not_found")
	checkProblem(t, send(h, http.MethodGet, "/services", ""), http.StatusUnauthorized, "not_signed_in")
	checkProblem(t, send(h, http.MethodGet, "/services/timeblock", ""), http.StatusUnauthorized, "not_signed_in")
}
