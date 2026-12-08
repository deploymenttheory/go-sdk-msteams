package msteams_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
)

func TestUnitLoadAuthConfigFromFile(t *testing.T) {
	t.Setenv("MSTEAMS_CLIENT_SECRET", "environment-must-not-override-file")
	path := filepath.Join(t.TempDir(), "config.json")
	contents := `{"auth_method":"client-secret","tenant_id":"tenant.example","client_id":"app-id","client_secret":"synthetic-secret","cloud":"commercial"}`
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := msteams.LoadAuthConfigFromFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Method != auth.ClientSecret || cfg.TenantID != "tenant.example" || cfg.ClientID != "app-id" || cfg.ClientSecret != "synthetic-secret" || cfg.Cloud != "commercial" {
		t.Fatal("file configuration was not preserved")
	}
	// Loading and constructing must remain local, even with unusable credentials.
	sdk, err := msteams.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := sdk.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestUnitLoadAuthConfigFromFileFailures(t *testing.T) {
	for _, tc := range []struct {
		name, contents string
	}{
		{"malformed", `{"client_secret":"secret-canary",`},
		{"wrong_type", `{"auth_method":"client-secret","client_secret":{"secret-canary":true}}`},
		{"missing_secret", `{"auth_method":"client-secret","tenant_id":"tenant","client_id":"app"}`},
		{"missing_tenant", `{"auth_method":"client-secret","client_id":"app","client_secret":"secret-canary"}`},
		{"missing_client", `{"auth_method":"client-secret","tenant_id":"tenant","client_secret":"secret-canary"}`},
		{"invalid_cloud", `{"auth_method":"client-secret","tenant_id":"tenant","client_id":"app","client_secret":"secret-canary","cloud":"secret-canary"}`},
		{"missing_method", `{"tenant_id":"tenant","client_id":"app","client_secret":"secret-canary"}`},
		{"other_method", `{"auth_method":"device-code","client_secret":"secret-canary"}`},
		{"null", `null`},
		{"trailing_json", `{} {"client_secret":"secret-canary"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(path, []byte(tc.contents), 0600); err != nil {
				t.Fatal(err)
			}
			cfg, err := msteams.LoadAuthConfigFromFile(path)
			if err == nil || cfg != nil {
				t.Fatal("invalid file accepted")
			}
			if strings.Contains(err.Error(), "secret-canary") {
				t.Fatal("error disclosed file contents")
			}
		})
	}
	_, err := msteams.LoadAuthConfigFromFile(filepath.Join(t.TempDir(), "missing.json"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing file error = %v", err)
	}
}
