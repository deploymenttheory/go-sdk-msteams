package privatechannelmigrationacc

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
)

const migrationProbeURL = "https://teams.microsoft.com/fabric/templates/api/channels/privateChannelMigrationStatus"

type audienceProbe struct {
	Method     string `json:"method"`
	Variant    string `json:"variant"`
	Acquired   bool   `json:"acquired"`
	Status     int    `json:"status"`
	Category   string `json:"category"`
	AADSTSCode int    `json:"aadsts_code"`
	IDXCode    int    `json:"idx_code"`
}

func TestUnitAudienceProbeBoundResourcesRouteAndPrivacy(t *testing.T) {
	steps := []testutil.Exchange{}
	for _, audience := range []string{"https://templates.teams.microsoft.com", skypeAdminResourceApp} {
		steps = append(steps, testutil.Exchange{Request: testutil.WireRequest{Method: http.MethodGet, URL: migrationProbeURL, Audience: audience, Headers: http.Header{"Accept": {"application/json"}, "X-MS-CmdletName": {"Get-TenantPrivateChannelMigrationStatus"}}}, Reply: testutil.Reply{Status: 302, Headers: http.Header{"Location": {"https://untrusted.example/private"}}, Body: []byte(`{"error":"private token private-identity"}`)}})
	}
	result, err := testutil.Run(t.Context(), testutil.Case{Name: "audience comparison", Steps: steps, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		session := sdk.TeamsAdminAPI.Scope().Session()
		httpClient, err := session.HTTPClient()
		if err != nil {
			t.Fatal("synthetic session unavailable")
		}
		values := collectAudienceProbes(ctx, session.AcquireToken, httpClient)
		if len(values) != 2 {
			t.Fatal("expected exactly two fixed probes")
		}
		for _, value := range values {
			raw, err := json.Marshal(value)
			if err != nil || !value.Acquired || value.Status != 302 || value.Category != "token" || strings.Contains(string(raw), "private") {
				t.Error("probe result or privacy invariant failed")
			}
		}
		return testutil.Observation{}
	}})
	if err != nil || !result.Passed() {
		t.Fatalf("fixed probe requests failed: %v %v", err, result.Differences())
	}
	values := collectAudienceProbes(t.Context(), func(context.Context, string) (auth.Token, error) { return auth.Token{}, auth.ErrInvalidRequest }, http.Client{})
	for _, value := range values {
		if value.Acquired || value.Status != 0 || value.Category != "not-read" {
			t.Error("failed acquisition must be unavailable")
		}
	}
}

// This temporary debug-only A/B comparison uses the same session credentials and
// exact fixed commercial GET for both resources. No destination comes from the
// caller, a response, or configuration; redirects never receive either bearer.
func collectAudienceProbes(ctx context.Context, acquire func(context.Context, string) (auth.Token, error), httpClient http.Client) []audienceProbe {
	httpClient.Jar = nil
	httpClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	httpClient.Timeout = 15 * time.Second
	values := []audienceProbe{}
	for _, variant := range []struct{ name, audience string }{{"templates", "https://templates.teams.microsoft.com"}, {"skype-admin", skypeAdminResourceApp}} {
		value := audienceProbe{Variant: variant.name, Category: "not-read"}
		token, err := acquire(ctx, variant.audience)
		if err != nil || token.AccessToken == "" {
			values = append(values, value)
			continue
		}
		value.Acquired = true
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, migrationProbeURL, nil)
		if err != nil {
			values = append(values, value)
			continue
		}
		request.Header.Set("Accept", "application/json")
		request.Header.Set("X-MS-CmdletName", "Get-TenantPrivateChannelMigrationStatus")
		request.Header.Set("Authorization", "Bearer "+token.AccessToken)
		token.AccessToken = ""
		response, err := httpClient.Do(request)
		request.Header.Del("Authorization")
		if response != nil {
			value.Status = response.StatusCode
			body, readErr := io.ReadAll(io.LimitReader(response.Body, (128<<10)+1))
			_ = response.Body.Close()
			if err == nil && readErr == nil {
				backend := migrationBackendCategory(body)
				value.Category, value.AADSTSCode, value.IDXCode = backend.Category, backend.AADSTSCode, backend.IDXCode
			}
			clear(body)
		}
		values = append(values, value)
	}
	return values
}

func logAudienceProbes(parent context.Context, t *testing.T, sdk *msteams.Client) {
	t.Helper()
	ctx, cancel := context.WithTimeout(parent, 35*time.Second)
	defer cancel()
	session := sdk.TeamsAdminAPI.Scope().Session()
	httpClient, err := session.HTTPClient()
	if err != nil {
		return
	}
	for _, value := range collectAudienceProbes(ctx, session.AcquireToken, httpClient) {
		value.Method = os.Getenv("MSTEAMS_LAB_AUTH_METHOD")
		if value.Method == "" {
			value.Method = "certificate"
		}
		if raw, err := json.Marshal(value); err == nil {
			t.Logf("[DEBUG-migration366-audience] %s", raw)
		}
	}
}
