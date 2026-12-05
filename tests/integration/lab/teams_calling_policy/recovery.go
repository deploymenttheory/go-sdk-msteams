package teamscallingpolicyacc

import (
	"os"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

// RecoveryHandlers returns journal recovery handlers for the owned
// teams_calling_policy resources these acceptance tests create.
func RecoveryHandlers(sdk *msteams.Client) map[string]lab.Handler {
	return map[string]lab.Handler{
		"calling-policy": callingPolicyCleanup{sdk.TeamsAdminAPI.TeamsCallingPolicies},
	}
}

// FixtureRecoveryHandlers binds interrupted calling assignments to the explicit
// private user/group fixtures, independently of unassigned policy cleanup.
func FixtureRecoveryHandlers(t *testing.T, sdk *msteams.Client, binding string) map[string]lab.Handler {
	t.Helper()
	handlers := map[string]lab.Handler{}
	if os.Getenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE") != "" {
		fixture, err := labkit.ReadEmptyPolicyGroup(os.Getenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE"), binding)
		if err != nil {
			t.Fatal("assignment group ownership or tenant binding differs")
		}
		handler, err := labkit.NewGroupAssignmentRecovery(sdk.TeamsAdminAPI.PolicyAssignments, fixture.GroupID, "TeamsCallingPolicy", "group-calling")
		if err != nil {
			t.Fatal("group recovery binding is invalid")
		}
		handlers["calling-group-assignment"] = handler
		handlers["group-calling-policy"] = handler.GuardPolicyCleanup(callingPolicyCleanup{sdk.TeamsAdminAPI.TeamsCallingPolicies})
	}
	if os.Getenv("MSTEAMS_LAB_USER_FIXTURE_FILE") != "" {
		raw, err := labkit.PrivateFile(os.Getenv("MSTEAMS_LAB_USER_FIXTURE_FILE"))
		if err != nil {
			t.Fatal("explicit private calling user fixture is required")
		}
		defer clear(raw)
		fixture, err := decodeCallingUserFixture(raw, binding)
		if err != nil {
			t.Fatal("calling user fixture ownership or tenant binding differs")
		}
		handler := callingUserAssignmentCleanup{sdk, fixture.UserID}
		handlers["calling-user-assignment"] = handler
		handlers["user-calling-policy"] = callingUserOwnedPolicyCleanup{callingPolicyCleanup{sdk.TeamsAdminAPI.TeamsCallingPolicies}, handler}
		handlers["calling-owned-user-restore"] = callingOwnedUserCleanup{handler}
		handlers["owned-user-calling-policy"] = callingOwnedUserPolicyCleanup{callingUserOwnedPolicyCleanup{callingPolicyCleanup{sdk.TeamsAdminAPI.TeamsCallingPolicies}, handler}}
	}
	return handlers
}
