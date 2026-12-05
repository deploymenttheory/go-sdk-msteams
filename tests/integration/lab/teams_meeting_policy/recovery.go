package teamsmeetingpolicyacc

import (
	"os"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

// RecoveryHandlers returns journal recovery handlers for the owned
// teams_meeting_policy resources these acceptance tests create.
func RecoveryHandlers(sdk *msteams.Client) map[string]lab.Handler {
	return map[string]lab.Handler{
		"meeting-policy": meetingPolicyCleanup{sdk.TeamsAdminAPI.TeamsMeetingPolicies},
	}
}

// FixtureRecoveryHandlers binds interrupted meeting assignments to the private
// owned empty group and guards policy deletion until assignment absence is proven.
func FixtureRecoveryHandlers(t *testing.T, sdk *msteams.Client, binding string) map[string]lab.Handler {
	t.Helper()
	handlers := map[string]lab.Handler{}
	if os.Getenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE") != "" {
		fixture, err := labkit.ReadEmptyPolicyGroup(os.Getenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE"), binding)
		if err != nil {
			t.Fatal("assignment group ownership or tenant binding differs")
		}
		handler, err := labkit.NewGroupAssignmentRecovery(sdk.TeamsAdminAPI.PolicyAssignments, fixture.GroupID, "TeamsMeetingPolicy", "group-meeting")
		if err != nil {
			t.Fatal("group recovery binding is invalid")
		}
		handlers["meeting-group-assignment"] = handler
		handlers["group-meeting-policy"] = handler.GuardPolicyCleanup(meetingPolicyCleanup{sdk.TeamsAdminAPI.TeamsMeetingPolicies})
	}
	return handlers
}
