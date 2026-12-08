package conversationrolessetting

import (
	"encoding/json"

	roles "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/conversation_role"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

// Settings supplies a complete replacement list; a selected nil slice sends [].
type Settings struct {
	ConversationRoles policy.Field[[]*roles.RoleDefinition]
}
type UpdateRequest struct {
	Settings
	policy.Controls
}

func fields(v Settings) (map[string]json.RawMessage, error) {
	body := map[string]json.RawMessage{}
	if !v.ConversationRoles.IsSet() {
		return body, nil
	}
	if v.ConversationRoles.IsNull() {
		return nil, ErrInput
	}
	values, _ := v.ConversationRoles.Value()
	for _, value := range values {
		if value != nil {
			if err := value.Validate(); err != nil {
				return nil, err
			}
		}
	}
	if values == nil {
		values = []*roles.RoleDefinition{}
	}
	raw, err := json.Marshal(values)
	if err != nil {
		return nil, ErrInput
	}
	body["ConversationRoles"] = raw
	return body, nil
}
