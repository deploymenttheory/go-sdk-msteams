package teamschannelspolicyacc

import (
	"os"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

// RecoveryHandlers returns journal recovery handlers for the owned
// teams_channels_policy resources these acceptance tests create.
func RecoveryHandlers(sdk *msteams.Client) map[string]lab.Handler {
	return map[string]lab.Handler{
		"channels-policy": channelsPolicyCleanup{sdk.TeamsAdminAPI.TeamsChannelsPolicies},
	}
}

// FixtureRecoveryHandlers binds interrupted assignments and grant barriers to
// the strict dedicated empty group; uncertain native submissions retain parents.
func FixtureRecoveryHandlers(t *testing.T, sdk *msteams.Client, binding string) map[string]lab.Handler {
	t.Helper()
	handlers := map[string]lab.Handler{}
	if os.Getenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE") == "" {
		return handlers
	}
	fixture, err := labkit.ReadEmptyPolicyGroup(os.Getenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE"), binding)
	if err != nil {
		t.Fatal("channels group recovery binding differs")
	}
	handler, err := labkit.NewGroupAssignmentRecovery(sdk.TeamsAdminAPI.PolicyAssignments, fixture.GroupID, "TeamsChannelsPolicy", "group-channels")
	if err != nil {
		t.Fatal("channels group recovery unavailable")
	}
	handlers["channels-group-assignment"] = handler
	handlers["group-channels-policy"] = handler.GuardPolicyCleanup(channelsPolicyCleanup{sdk.TeamsAdminAPI.TeamsChannelsPolicies})
	handlers[channelsGrantBarrierKind] = newChannelsGrantBarrier(sdk, fixture.GroupID, handler)
	return handlers
}
