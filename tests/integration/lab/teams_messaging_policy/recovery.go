package teamsmessagingpolicyacc

import (
	"os"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

// RecoveryHandlers returns journal recovery handlers for the owned
// teams_messaging_policy resources these acceptance tests create.
func RecoveryHandlers(sdk *msteams.Client) map[string]lab.Handler {
	return map[string]lab.Handler{
		"messaging-policy": messagingPolicyCleanup{sdk.TeamsAdminAPI.TeamsMessagingPolicies},
	}
}

// FixtureRecoveryHandlers binds interrupted messaging assignments to the explicit
// private empty-group fixture, independently of normal unassigned policy cleanup.
func FixtureRecoveryHandlers(t *testing.T, sdk *msteams.Client, binding string) map[string]lab.Handler {
	t.Helper()
	handlers := map[string]lab.Handler{}
	if os.Getenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE") != "" {
		fixture, err := labkit.ReadEmptyPolicyGroup(os.Getenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE"), binding)
		if err != nil {
			t.Fatal("assignment group ownership or tenant binding differs")
		}
		handler, err := labkit.NewGroupAssignmentRecovery(sdk.TeamsAdminAPI.PolicyAssignments, fixture.GroupID, "TeamsMessagingPolicy", "group-messaging")
		if err != nil {
			t.Fatal("group recovery binding is invalid")
		}
		handlers["messaging-group-assignment"] = handler
		handlers["group-messaging-policy"] = handler.GuardPolicyCleanup(messagingPolicyCleanup{sdk.TeamsAdminAPI.TeamsMessagingPolicies})
	}
	return handlers
}
