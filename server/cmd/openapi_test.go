package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestOpenAPICommandNeedsNoConfig(t *testing.T) {
	for _, name := range []string{"POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_HOST", "POSTGRES_PORT", "POSTGRES_DB", "AREA_ENCRYPTION_KEY"} {
		t.Setenv(name, "")
	}
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{"openapi"})
	t.Cleanup(func() { rootCmd.SetOut(nil); rootCmd.SetArgs(nil) })

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("area openapi with no configuration: %v", err)
	}
	if s := out.String(); !strings.Contains(s, "\nopenapi: 3.1") || !strings.Contains(s, "securitySchemes:") {
		t.Fatalf("output is not the description:\n%s", s)
	}
}
