package applicationmeetingconfigurationacc

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

func TestUnitApplicationMeetingRecoveryOnlyClearsOwnedAppFromEmptyBaseline(t *testing.T) {
	t.Parallel()
	const appID = "00000000-0000-4000-8000-000000000001"
	const other = "00000000-0000-4000-8000-000000000002"
	const path = "/Skype.Policy/configurations/ApplicationMeetingConfiguration/configuration/Global"
	discovery, err := os.ReadFile(labkit.Root + "/msteams/teams_admin_api/internal/configapi/testdata/service_discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	get := func(ids string) testutil.Exchange {
		return labkit.CleanupExchange("GET", path, 200, `{"Identity":"Global","AllowRemoveParticipantAppIds":`+ids+`}`)
	}
	put := labkit.CleanupExchange("PUT", path, 204, "")
	put.Request.JSON = json.RawMessage(`{"Identity":"Global","AllowRemoveParticipantAppIds":[]}`)
	put.Request.Headers = http.Header{"Content-Type": {"application/json"}}
	deniedPut := put
	deniedPut.Reply.Status = 403
	for _, tc := range []struct {
		name     string
		snapshot json.RawMessage
		target   string
		steps    []testutil.Exchange
		want     error
	}{
		{name: "owned-app", steps: []testutil.Exchange{get(`["` + appID + `"]`), put, get(`[]`)}},
		{name: "already-empty", steps: []testutil.Exchange{get(`[]`)}},
		{name: "foreign-app", steps: []testutil.Exchange{get(`["` + other + `"]`)}, want: lab.ErrUnresolved},
		{name: "foreign-addition", steps: []testutil.Exchange{get(`["` + appID + `","` + other + `"]`)}, want: lab.ErrUnresolved},
		{name: "null-current", steps: []testutil.Exchange{get(`null`)}, want: lab.ErrUnresolved},
		{name: "legacy-object-current", steps: []testutil.Exchange{get(`[{"Id":"` + appID + `"}]`)}, want: lab.ErrUnresolved},
		{name: "denied-read", steps: []testutil.Exchange{labkit.CleanupExchange("GET", path, 403, "")}, want: auth.ErrForbidden},
		{name: "denied-write", steps: []testutil.Exchange{get(`["` + appID + `"]`), deniedPut}, want: auth.ErrForbidden},
		{name: "foreign-target", target: "Other", want: lab.ErrUnresolved},
		{name: "foreign-snapshot", snapshot: json.RawMessage(`{"app_id":"` + other + `","empty_original":true}`), want: lab.ErrUnresolved},
		{name: "nonempty-baseline", snapshot: json.RawMessage(`{"app_id":"` + appID + `","empty_original":false}`), want: lab.ErrUnresolved},
		{name: "null-baseline", snapshot: json.RawMessage(`{"app_id":"` + appID + `","empty_original":null}`), want: lab.ErrUnresolved},
		{name: "extra-snapshot", snapshot: json.RawMessage(`{"app_id":"` + appID + `","empty_original":true,"extra":true}`), want: lab.ErrUnresolved},
		{name: "trailing-snapshot", snapshot: json.RawMessage(`{"app_id":"` + appID + `","empty_original":true} {}`), want: lab.ErrUnresolved},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snapshot := tc.snapshot
			if snapshot == nil {
				snapshot = json.RawMessage(`{"app_id":"` + appID + `","empty_original":true}`)
			}
			target := tc.target
			if target == "" {
				target = "Global"
			}
			steps := tc.steps
			if len(steps) > 0 {
				steps = append([]testutil.Exchange{labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery))}, steps...)
			}
			result, err := testutil.Run(t.Context(), testutil.Case{Name: tc.name, Steps: steps, Want: testutil.Expected{Error: tc.want}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				return testutil.Observation{Err: (applicationMeetingCleanup{sdk.TeamsAdminAPI.ApplicationMeetingConfigurations, appID}).Restore(ctx, lab.Entry{ResourceID: target, Snapshot: snapshot})}
			}})
			if err != nil || !result.Passed() {
				t.Fatalf("unowned application permission restoration: %v %+v", err, result.Differences())
			}
		})
	}
}
