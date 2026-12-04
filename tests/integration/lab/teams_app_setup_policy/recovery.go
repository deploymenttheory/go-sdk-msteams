package teamsappsetuppolicyacc

import (
	"os"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

// RecoveryHandlers returns journal recovery handlers for the owned
// teams_app_setup_policy resources these acceptance tests create.
func RecoveryHandlers(sdk *msteams.Client) map[string]lab.Handler {
	return map[string]lab.Handler{
		"app-setup-policy": appSetupPolicyCleanup{sdk.TeamsAdminAPI.TeamsAppSetupPolicies},
	}
}

// FixtureRecoveryHandlers binds interrupted app setup assignments to the private
// owned empty group and guards policy deletion until assignment absence is proven.
func FixtureRecoveryHandlers(t *testing.T, sdk *msteams.Client, binding string) map[string]lab.Handler {
	t.Helper()
	handlers := map[string]lab.Handler{}
	if os.Getenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE") != "" {
		fixture, err := labkit.ReadEmptyPolicyGroup(os.Getenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE"), binding)
		if err != nil {
			t.Fatal("assignment group ownership or tenant binding differs")
		}
		handler, err := labkit.NewGroupAssignmentRecovery(sdk.TeamsAdminAPI.PolicyAssignments, fixture.GroupID, "TeamsAppSetupPolicy", "group-app-setup")
		if err != nil {
			t.Fatal("group recovery binding is invalid")
		}
		handlers["app-setup-group-assignment"] = handler
		handlers["group-app-setup-policy"] = handler.GuardPolicyCleanup(appSetupPolicyCleanup{sdk.TeamsAdminAPI.TeamsAppSetupPolicies})
	}
	return handlers
}
