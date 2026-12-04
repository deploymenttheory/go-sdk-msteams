package teamscallingpolicyacc

import (
	"os"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
)

// RecoveryHandlers returns journal recovery handlers for the owned
// teams_calling_policy resources these acceptance tests create.
func RecoveryHandlers(sdk *msteams.Client) map[string]lab.Handler {
	return map[string]lab.Handler{
		"calling-policy": callingPolicyCleanup{sdk.TeamsAdminAPI.TeamsCallingPolicies},
	}
}

// FixtureRecoveryHandlers binds interrupted calling assignments to the explicit
// private empty-group fixture, independently of unassigned policy cleanup.
func FixtureRecoveryHandlers(t *testing.T, sdk *msteams.Client, binding string) map[string]lab.Handler {
	t.Helper()
	handlers := map[string]lab.Handler{}
	if os.Getenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE") != "" {
		fixture := loadAssignmentGroupFixture(t, binding)
		handler := groupAssignmentCleanup{sdk, fixture.GroupID}
		handlers["calling-group-assignment"] = handler
		handlers["group-calling-policy"] = groupOwnedPolicyCleanup{callingPolicyCleanup{sdk.TeamsAdminAPI.TeamsCallingPolicies}, handler}
	}
	return handlers
}
