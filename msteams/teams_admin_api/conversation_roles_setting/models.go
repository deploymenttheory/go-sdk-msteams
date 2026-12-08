// Package conversationrolessetting manages the conditional conversation-role list.
package conversationrolessetting

import (
	"encoding/json"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	roles "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/conversation_role"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

var ErrInput = policy.ErrInput

// Configuration preserves the complete response. Its CLR collection defaults
// to empty for both an omitted and null property; RawFields retains that wire
// distinction, while typed ConversationRoles follows the pinned projection.
type Configuration struct {
	Identity          *string                    `json:"Identity"`
	ConversationRoles []*roles.Role              `json:"ConversationRoles"`
	RawFields         map[string]json.RawMessage `json:"-"`
	RawJSON           json.RawMessage            `json:"-"`
}

func (v *Configuration) UnmarshalJSON(raw []byte) error {
	type snapshot Configuration
	var next snapshot
	if json.Unmarshal(raw, &next) != nil || json.Unmarshal(raw, &next.RawFields) != nil || next.RawFields == nil {
		return client.ErrDecode
	}
	if next.ConversationRoles == nil {
		next.ConversationRoles = make([]*roles.Role, 0)
	}
	next.RawJSON = append(json.RawMessage(nil), raw...)
	*v = Configuration(next)
	return nil
}
func (v Configuration) MarshalJSON() ([]byte, error) {
	if v.RawJSON != nil {
		return append([]byte(nil), v.RawJSON...), nil
	}
	type snapshot Configuration
	return json.Marshal(snapshot(v))
}
func (Configuration) String() string     { return "conversation role settings (redacted)" }
func (v Configuration) GoString() string { return v.String() }
