package unifiedapps_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	ua "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/unified_apps"
)

func TestUnitDirectReviewUsesCallerETagWithoutReads(t *testing.T) {
	t.Parallel()
	run(t, testutil.Case{Name: "direct-review", Steps: []testutil.Exchange{wire("PUT", admin+"/stagedApps/review", "Update-M365UnifiedCustomPendingApp", json.RawMessage(`{"Id":"`+pending+`","ReviewStatus":"Published","StagedAppDefinitionEtag":"caller-etag"}`), 204, nil)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		response, err := sdk.TeamsAdminAPI.UnifiedApps.ReviewCustomPendingById(ctx, pending, ua.ReviewRequest{Status: ua.ReviewPublished, StagedAppDefinitionEtag: "caller-etag"})
		return testutil.Observation{Response: response, Err: err}
	}, Want: testutil.Expected{Status: 204}})
}

func TestUnitPendingDetailsPreserveRawResponse(t *testing.T) {
	t.Parallel()
	for _, malformed := range []bool{false, true} {
		body := []byte(`{"stagedAppEntitlement":{"id":"` + pending + `","iteration":"etag"},"future":null}`)
		var want error
		if malformed {
			body = []byte("{")
			want = client.ErrDecode
		}
		run(t, testutil.Case{Name: "pending-details", Steps: []testutil.Exchange{wire("GET", "/AdminAppCatalog/v2/admin/unifiedApps/stagedApps/"+pending+"/details", "Update-M365UnifiedCustomPendingApp", nil, 200, body)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			value, response, err := sdk.TeamsAdminAPI.UnifiedApps.GetCustomPendingById(ctx, pending)
			if err == nil && (value == nil || value.StagedAppEntitlement == nil || value.StagedAppEntitlement.Iteration == nil || *value.StagedAppEntitlement.Iteration != "etag" || string(value.RawFields["future"]) != "null") {
				t.Fatal("pending resource fields lost")
			}
			return testutil.Observation{Response: response, Err: err}
		}, Want: testutil.Expected{Status: 200, Error: want}})
	}
}
