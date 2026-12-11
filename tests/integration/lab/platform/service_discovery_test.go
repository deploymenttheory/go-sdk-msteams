package platformacc

import (
	"context"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

func TestAccTeamsServiceDiscovery(t *testing.T) {
	cfg := labkit.ReadOnlyEnabled(t)
	sdk, _, _ := labkit.SDKClient(t)
	ctx, cancel := context.WithTimeout(t.Context(), cfg.Timeout)
	defer cancel()
	var result struct {
		Endpoints struct {
			Admin string `json:"AdminServiceEndpoint"`
		} `json:"Endpoints"`
	}
	response, err := (sdk.TeamsAdminAPI.Scope()).NewRequest(ctx).SetPathSegments([]string{"Teams.Tenant", "serviceDiscovery"}...).SetResult(&result).Execute("GET", "")
	if err != nil || response == nil || response.StatusCode() != 200 || result.Endpoints.Admin == "" {
		t.Fatal("Teams service discovery did not return an administration endpoint")
	}
	labkit.WriteResponseFixture(t, "internal/configapi", "service_discovery", response, nil)
}
