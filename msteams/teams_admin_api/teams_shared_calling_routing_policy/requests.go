package teamssharedcallingroutingpolicy

import (
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

// ScalarSettings distinguishes omission, explicit null and bound zero values.
type ScalarSettings struct {
	Description     policy.Field[string] `json:"Description,omitzero"`
	ResourceAccount policy.Field[string] `json:"ResourceAccount,omitzero"`
}

// Settings sends a complete replacement array when EmergencyNumbers is nonnil.
type Settings struct {
	ScalarSettings
	EmergencyNumbers *policy.StringList `json:"EmergencyNumbers,omitempty"`
}
type UpdateRequest struct {
	Settings
	policy.Controls
}

// CreateRequest contains the settings sent in one POST.
type CreateRequest UpdateRequest
