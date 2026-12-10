package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/gin-gonic/gin"

	"github.com/lyzer-px/AREA/server/config"
)

const testVersion = "1.2.3"

type secretOutput struct {
	Body struct {
		Name string `json:"name"`
	}
}

// newDocAPI is a separate API with one throwaway signed-in operation, GET /secret: never on the real router.
func newDocAPI() (http.Handler, huma.API) {
	engine := gin.New()
	api := NewAPI(engine, testVersion)
	huma.Register(api, huma.Operation{OperationID: "get-secret", Method: http.MethodGet, Path: "/secret", Security: SignedIn},
		func(context.Context, *struct{}) (*secretOutput, error) {
			out := &secretOutput{}
			out.Body.Name = "a"
			return out, nil
		})
	return engine, api
}

// responseSchema resolves the schema of one response of GET /secret.
func responseSchema(t *testing.T, api huma.API, status, contentType string) *huma.Schema {
	t.Helper()
	res := api.OpenAPI().Paths["/secret"].Get.Responses[status]
	if res == nil || res.Content[contentType] == nil {
		t.Fatalf("GET /secret has no %s response in %s", status, contentType)
	}
	s := api.OpenAPI().Components.Schemas.SchemaFromRef(res.Content[contentType].Schema.Ref)
	if s == nil {
		t.Fatalf("the %s response schema %q is not in the components", status, res.Content[contentType].Schema.Ref)
	}
	return s
}

// Cases 1 to 4, on the real router with no session.
func TestOpenAPIServed(t *testing.T) {
	h := NewRouter(Deps{Config: &config.Config{Version: testVersion}, Log: slog.New(slog.DiscardHandler)})
	for path, contentType := range map[string]string{"/openapi.json": "json", "/openapi.yaml": "yaml", "/docs": "text/html"} {
		rec := send(h, http.MethodGet, path, "")
		if ct := rec.Header().Get("Content-Type"); rec.Code != http.StatusOK || !strings.Contains(ct, contentType) {
			t.Errorf("GET %s with no session: %d %q, want 200 and %s", path, rec.Code, ct, contentType)
		}
	}

	var doc struct {
		OpenAPI    string                          `json:"openapi"`
		Info       struct{ Title, Version string } `json:"info"`
		Components struct {
			SecuritySchemes map[string]map[string]string `json:"securitySchemes"`
		} `json:"components"`
	}
	if err := json.Unmarshal(send(h, http.MethodGet, "/openapi.json", "").Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(doc.OpenAPI, "3.1") || doc.Info.Title != "AREA" || doc.Info.Version != testVersion {
		t.Errorf("openapi %q, info %+v: want 3.1, AREA and %s", doc.OpenAPI, doc.Info, testVersion)
	}
	want := map[string]map[string]string{
		"session": {"type": "apiKey", "in": "cookie", "name": "area_session"},
		"bearer":  {"type": "http", "scheme": "bearer"},
	}
	if !reflect.DeepEqual(doc.Components.SecuritySchemes, want) {
		t.Errorf("securitySchemes = %v, want %v", doc.Components.SecuritySchemes, want)
	}
}

// Case 5.
func TestSignedInSecurity(t *testing.T) {
	_, api := newDocAPI()
	if got := api.OpenAPI().Paths["/secret"].Get.Security; !reflect.DeepEqual(got, SignedIn) {
		t.Fatalf("security = %v, want session or bearer", got)
	}
}

// Case 6: neither the description nor the answer has $schema, and there is no Link header.
func TestNoSchemaField(t *testing.T) {
	h, api := newDocAPI()
	if _, ok := responseSchema(t, api, "200", "application/json").Properties["$schema"]; ok {
		t.Error("the 200 response schema has a $schema property")
	}

	rec := send(h, http.MethodGet, "/secret", "")
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
	if _, ok := body["$schema"]; ok || rec.Header().Get("Link") != "" {
		t.Fatalf("body %v, Link %q: want no $schema and no Link", body, rec.Header().Get("Link"))
	}
}

// Case 7.
func TestErrorSchemaHasCode(t *testing.T) {
	_, api := newDocAPI()
	if _, ok := responseSchema(t, api, "default", "application/problem+json").Properties["code"]; !ok {
		t.Fatal("the error schema has no code property")
	}
}

// The fields of embedded view structs are in the schema, so the generated clients can read them (AREA-312).
func TestOpenAPIEmbeddedFields(t *testing.T) {
	h := NewRouter(Deps{Config: &config.Config{Version: testVersion}, Log: slog.New(slog.DiscardHandler)})
	var doc struct {
		Components struct {
			Schemas map[string]struct {
				Properties map[string]json.RawMessage `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(send(h, http.MethodGet, "/openapi.json", "").Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	for schema, fields := range map[string][]string{
		"ServiceSummary":  {"connection", "account_name"},
		"ServiceDetail":   {"connection", "account_name"},
		"WorkflowDetail":  {"id", "name", "status", "enabled", "missing", "errors", "updated_at", "definition"},
		"WorkflowSummary": {"missing"},
	} {
		for _, f := range fields {
			if _, ok := doc.Components.Schemas[schema].Properties[f]; !ok {
				t.Errorf("%s has no %s", schema, f)
			}
		}
	}
}
