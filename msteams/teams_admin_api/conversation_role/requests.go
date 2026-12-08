package conversationrole

import (
	"encoding/json"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

// PermissionSettings sends the selected nested permission values directly.
type PermissionSettings struct {
	Identity *string                   `json:"Identity,omitempty"`
	Chat     *ChatPermissionsValues    `json:"Chat,omitempty"`
	Calling  *CallingPermissionsValues `json:"Calling,omitempty"`
}

// Settings selects fields for a sparse role write. Dates and permissions may be omitted.
type Settings struct {
	ID           policy.Field[string]              `json:"Id,omitzero"`
	Name         policy.Field[string]              `json:"Name,omitzero"`
	IsAssignable policy.Field[bool]                `json:"IsAssignable,omitzero"`
	Permissions  policy.Field[*PermissionSettings] `json:"Permissions,omitzero"`
	CreatedAt    *DateTime                         `json:"CreatedAt,omitempty"`
	UpdatedAt    *DateTime                         `json:"UpdatedAt,omitempty"`
}
type CreateRequest struct {
	Settings
	policy.Controls
}
type UpdateRequest struct {
	Settings
	policy.Controls
}

func (v CreateRequest) complete() bool { p, ok := v.Permissions.Value(); return ok && p != nil }
func fields(v Settings) (map[string]json.RawMessage, error) {
	if id, ok := v.ID.Value(); ok && !validModelID(id) {
		return nil, ErrInput
	}
	if v.Permissions.IsSet() {
		p, ok := v.Permissions.Value()
		if !ok || p == nil {
			return nil, ErrInput
		}
	}
	return policyrp.Fields(v)
}

// RoleDefinition is a complete caller-supplied entry in a conversation-role list.
type RoleDefinition struct {
	Identity *string `json:"Identity,omitempty"`
	Settings
}

// Validate checks the same selected field constraints as a direct role write.
func (v RoleDefinition) Validate() error { _, err := fields(v.Settings); return err }
