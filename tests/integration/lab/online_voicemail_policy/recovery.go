package onlinevoicemailpolicyacc

import (
	"os"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

// RecoveryHandlers returns journal recovery handlers for the owned
// online_voicemail_policy resources these acceptance tests create.
func RecoveryHandlers(sdk *msteams.Client) map[string]lab.Handler {
	return map[string]lab.Handler{
		"voicemail-policy": voicemailPolicyCleanup{sdk.TeamsAdminAPI.OnlineVoicemailPolicies},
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
		t.Fatal("voicemail group recovery binding differs")
	}
	handler, err := labkit.NewGroupAssignmentRecovery(sdk.TeamsAdminAPI.PolicyAssignments, fixture.GroupID, "OnlineVoicemailPolicy", "group-voicemail")
	if err != nil {
		t.Fatal("voicemail group recovery unavailable")
	}
	handlers["voicemail-group-assignment"] = handler
	handlers["group-voicemail-policy"] = handler.GuardPolicyCleanup(voicemailPolicyCleanup{sdk.TeamsAdminAPI.OnlineVoicemailPolicies})
	handlers[voicemailGrantBarrierKind] = newVoicemailGrantBarrier(sdk, fixture.GroupID, handler)
	return handlers
}
