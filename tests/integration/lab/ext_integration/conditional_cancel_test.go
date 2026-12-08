package extintegration

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	appconfig "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_app_policy_configuration"
	tenantconfig "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/tenant_configuration"
)

type cancelTransport func(*http.Request) (*http.Response, error)

func (f cancelTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestUnitConditionalSettingsCancellationDoesNotReplay(t *testing.T) {
	t.Parallel()
	for _, family := range []string{"tenant", "app"} {
		t.Run(family, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			reads, writes := 0, 0
			transport := cancelTransport(func(request *http.Request) (*http.Response, error) {
				switch request.Method {
				case http.MethodGet:
					reads++
					body := `{"Identity":"Global","MaxAllowedDomains":1,"MaxBlockedDomains":null}`
					return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: request}, nil
				case http.MethodPatch:
					writes++
					cancel()
					return nil, context.Canceled
				default:
					t.Fatal("conditional setting used an unexpected HTTP method")
					return nil, context.Canceled
				}
			})
			sdk, err := msteams.NewClient(&auth.Config{Method: auth.SuppliedTokens, TenantID: "fixture-tenant", IdentityID: "fixture-identity", TokenMode: auth.Application, AccessTokens: map[string]auth.Token{auth.TeamsAdminAudience: {AccessToken: "synthetic-offline-token", ExpiresAt: time.Now().Add(time.Hour)}}}, msteams.WithHTTPClient(&http.Client{Transport: transport}))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := sdk.Close(); err != nil {
					t.Error(err)
				}
			})
			var result any
			if family == "tenant" {
				value, _, callErr := sdk.TeamsAdminAPI.TenantConfigurations.UpdateById(ctx, "Global", tenantconfig.UpdateRequest{Settings: tenantconfig.Settings{MaxAllowedDomains: policy.Null[uint32]()}})
				err = callErr
				if value != nil {
					result = value
				}
			} else {
				value, _, callErr := sdk.TeamsAdminAPI.TeamsAppPolicyConfigurations.UpdateById(ctx, "Global", appconfig.UpdateRequest{Settings: appconfig.Settings{AppCatalogURI: policy.Null[string]()}})
				err = callErr
				if value != nil {
					result = value
				}
			}
			if result != nil || !errors.Is(err, context.Canceled) || reads != 0 || writes != 1 {
				t.Fatal("cancelled configuration update read state, replayed or invented a resource")
			}
		})
	}
}
