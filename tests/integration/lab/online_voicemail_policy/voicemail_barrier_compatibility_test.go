package onlinevoicemailpolicyacc

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

func TestUnitVoicemailBarrierRetainsSerializedKindAndFixtureCompatibility(t *testing.T) {
	t.Parallel()
	// Literal pre-extraction wire names deliberately avoid the adapter constant.
	var entry lab.Entry
	if json.Unmarshal([]byte(`{"kind":"voicemail-grant-barrier","action":"delete","fixture":"msteams-sdk-aaaaaaaaaaaaaaaaaaaaaaaaaa-group-voicemail-barrier","resource_id":"00000000-0000-4000-8000-000000000020","state":"applied"}`), &entry) != nil {
		t.Fatal("invalid retained entry fixture")
	}
	discovery, err := os.ReadFile(labkit.Root + "/msteams/teams_admin_api/internal/configapi/testdata/service_discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	base := "/Skype.Policy/groupPolicyAssignments/00000000-0000-4000-8000-000000000020/policyTypes"
	result, err := testutil.Run(t.Context(), testutil.Case{Name: "retained-voicemail-grant-barrier", Steps: []testutil.Exchange{labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)), labkit.CleanupExchange("GET", base+"/OnlineVoicemailPolicy", 404, ""), labkit.CleanupExchange("GET", base+"/OnlineVoicemailPolicy", 404, ""), labkit.CleanupExchange("GET", base, 200, `[]`)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		shared, err := labkit.NewGroupAssignmentRecovery(sdk.TeamsAdminAPI.PolicyAssignments, entry.ResourceID, "OnlineVoicemailPolicy", "group-voicemail")
		if err != nil {
			t.Fatal(err)
		}
		return testutil.Observation{Err: newVoicemailGrantBarrier(sdk, entry.ResourceID, shared).Delete(ctx, entry)}
	}})
	if err != nil || !result.Passed() {
		t.Fatalf("retained VM barrier compatibility differs: %v %+v", err, result.Differences())
	}
}
