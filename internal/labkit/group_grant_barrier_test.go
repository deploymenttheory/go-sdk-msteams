package labkit

import (
	"context"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
)

func TestUnitGroupGrantBarrierRejectsMismatchedFamilyConfigurationBeforeHTTP(t *testing.T) {
	t.Parallel()
	const group = "00000000-0000-4000-8000-000000000020"
	const fixture = "msteams-sdk-aaaaaaaaaaaaaaaaaaaaaaaaaa-group-voicemail-barrier"
	for _, tc := range []struct{ kind, policy, label string }{
		{"channels-grant-barrier", "OnlineVoicemailPolicy", "group-voicemail"},
		{"voicemail-grant-barrier", "TeamsChannelsPolicy", "group-voicemail"},
		{"voicemail-grant-barrier", "OnlineVoicemailPolicy", "group-channels"},
		{"invalid_kind", "OnlineVoicemailPolicy", "group-voicemail"},
	} {
		result, err := testutil.Run(t.Context(), testutil.Case{Name: "mismatched-barrier-family", Want: testutil.Expected{Error: lab.ErrUnresolved}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			shared, err := NewGroupAssignmentRecovery(sdk.TeamsAdminAPI.PolicyAssignments, group, "OnlineVoicemailPolicy", "group-voicemail")
			if err != nil {
				t.Fatal(err)
			}
			barrier := NewGroupGrantBarrier(sdk.TeamsAdminAPI.PolicyAssignments, group, tc.policy, tc.label, tc.kind, shared)
			return testutil.Observation{Err: barrier.Delete(ctx, lab.Entry{Kind: "voicemail-grant-barrier", Action: "delete", Fixture: fixture, ResourceID: group})}
		}})
		if err != nil || !result.Passed() {
			t.Fatal("mismatched barrier performed HTTP or accepted a foreign family")
		}
	}
}
