package teamscallparkpolicyacc

import (
	"os"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

// RecoveryHandlers returns journal recovery handlers for the owned
// teams_call_park_policy resources these acceptance tests create.
func RecoveryHandlers(sdk *msteams.Client) map[string]lab.Handler {
	return map[string]lab.Handler{
		"call-park-policy": callParkPolicyCleanup{sdk.TeamsAdminAPI.TeamsCallParkPolicies},
	}
}

// FixtureRecoveryHandlers binds interrupted Call Park assignments to the private
// empty group and guards policy deletion until assignment absence is proven.
func FixtureRecoveryHandlers(t *testing.T, sdk *msteams.Client, binding string) map[string]lab.Handler {
	t.Helper()
	handlers := map[string]lab.Handler{}
	if os.Getenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE") != "" {
		fixture, err := labkit.ReadEmptyPolicyGroup(os.Getenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE"), binding)
		if err != nil {
			t.Fatal("assignment group ownership or tenant binding differs")
		}
		handler, err := labkit.NewGroupAssignmentRecovery(sdk.TeamsAdminAPI.PolicyAssignments, fixture.GroupID, "TeamsCallParkPolicy", "group-call-park")
		if err != nil {
			t.Fatal("group recovery binding is invalid")
		}
		handlers["call-park-group-assignment"] = handler
		handlers["group-call-park-policy"] = handler.GuardPolicyCleanup(callParkPolicyCleanup{sdk.TeamsAdminAPI.TeamsCallParkPolicies})
	}
	return handlers
}
