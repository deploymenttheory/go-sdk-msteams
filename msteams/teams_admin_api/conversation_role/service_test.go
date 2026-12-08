package conversationrole_test

import (
	"testing"

	roles "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/conversation_role"
)

func permissionsFixture(t *testing.T) *roles.Permissions {
	t.Helper()
	permissions, err := roles.NewPermissions(roles.NewChatPermissions(roles.ChatPermissionsValues{AddParticipants: new(false), SendMessage: new(true)}), roles.NewCallingPermissions(roles.CallingPermissionsValues{AddParticipants: new(true), SendAudio: new(false)}))
	if err != nil {
		t.Fatal(err)
	}
	return permissions
}
