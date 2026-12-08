package teamsfirstpartymeetingtemplateconfiguration

import (
	"encoding/json"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

// ScalarSettings distinguishes an omitted, explicit null and bound Description.
type ScalarSettings struct {
	Description policy.Field[string] `json:"Description,omitzero"`
}

// Settings is a sparse native write. A bound template slice is sent as a complete
// replacement array; a bound nil slice sends `[]`.
type Settings struct {
	ScalarSettings
	TeamsMeetingTemplates policy.Field[[]*Template]
}
type UpdateRequest struct {
	Settings
	policy.Controls
}

func fields(input Settings) (map[string]json.RawMessage, error) {
	body, err := policyrp.Fields(input.ScalarSettings)
	if err != nil {
		return nil, err
	}
	if input.TeamsMeetingTemplates.IsSet() {
		if input.TeamsMeetingTemplates.IsNull() {
			return nil, ErrInput
		}
		items, _ := input.TeamsMeetingTemplates.Value()
		raw, err := json.Marshal(templatesDTO(items))
		if err != nil {
			return nil, ErrInput
		}
		body["TeamsMeetingTemplates"] = raw
	}
	return body, nil
}
