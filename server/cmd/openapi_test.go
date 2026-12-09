package cmd

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"

	"github.com/lyzer-px/AREA/server/config"
	"github.com/lyzer-px/AREA/server/internal/handlers"
)

// runOpenAPI runs `area openapi --format format` with an empty environment and returns what it printed.
func runOpenAPI(t *testing.T, format string) []byte {
	t.Helper()
	for _, name := range []string{"POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_HOST", "POSTGRES_PORT", "POSTGRES_DB", "AREA_ENCRYPTION_KEY"} {
		t.Setenv(name, "")
	}
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{"openapi", "--format", format})
	t.Cleanup(func() { rootCmd.SetOut(nil); rootCmd.SetArgs(nil) })
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("area openapi --format %s with no configuration: %v", format, err)
	}
	return out.Bytes()
}

type description struct {
	OpenAPI    string         `json:"openapi"`
	Paths      map[string]any `json:"paths"`
	Components map[string]any `json:"components"`
}

// Case 1: Huma sorts the keys, so the YAML starts with components, not openapi.
func TestOpenAPIYAMLNeedsNoConfig(t *testing.T) {
	var d description
	if err := yaml.Unmarshal(runOpenAPI(t, "yaml"), &d); err != nil || !strings.HasPrefix(d.OpenAPI, "3.1") {
		t.Fatalf("openapi %q, err %v: want 3.1 YAML", d.OpenAPI, err)
	}
}

// Cases 2 and 3.
func TestOpenAPIJSONAndStable(t *testing.T) {
	var y, j description
	if err := yaml.Unmarshal(runOpenAPI(t, "yaml"), &y); err != nil {
		t.Fatal(err)
	}
	out := runOpenAPI(t, "json")
	if err := json.Unmarshal(out, &j); err != nil {
		t.Fatalf("--format json is not JSON: %v", err)
	}
	if len(j.Paths) == 0 || !reflect.DeepEqual(keys(j.Paths), keys(y.Paths)) {
		t.Errorf("JSON paths %v, YAML paths %v: want the same, not empty", keys(j.Paths), keys(y.Paths))
	}
	if again := runOpenAPI(t, "json"); !bytes.Equal(out, again) {
		t.Error("two runs printed different descriptions")
	}
	if a, b := runOpenAPI(t, "yaml"), runOpenAPI(t, "yaml"); !bytes.Equal(a, b) {
		t.Error("two YAML runs printed different descriptions")
	}
}

// Case 4.
func TestOpenAPIMatchesServed(t *testing.T) {
	var printed, served description
	if err := json.Unmarshal(runOpenAPI(t, "json"), &printed); err != nil {
		t.Fatal(err)
	}
	h := handlers.NewRouter(handlers.Deps{Config: &config.Config{Version: "1.2.3"}, Log: slog.New(slog.DiscardHandler)})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/openapi.json", nil))
	if err := json.Unmarshal(rec.Body.Bytes(), &served); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(printed.Paths, served.Paths) || !reflect.DeepEqual(printed.Components, served.Components) {
		t.Fatal("area openapi and /openapi.json describe different paths or components")
	}
}

func keys(m map[string]any) map[string]bool {
	k := make(map[string]bool, len(m))
	for name := range m {
		k[name] = true
	}
	return k
}
