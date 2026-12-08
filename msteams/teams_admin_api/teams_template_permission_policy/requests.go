package teamstemplatepermissionpolicy

import (
	"encoding/json"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

// ScalarSettings preserves omitted, null and opaque string values.
type ScalarSettings struct {
	Description policy.Field[string] `json:"Description,omitzero"`
}

// Settings is a sparse native write. A bound nil slice clears the array.
type Settings struct {
	ScalarSettings
	HiddenTemplates policy.Field[[]*HiddenTemplate]
}
type UpdateRequest struct {
	Settings
	policy.Controls
}

type CreateRequest UpdateRequest

func fields(input Settings) (map[string]json.RawMessage, error) {
	body, err := policyrp.Fields(input.ScalarSettings)
	if err != nil {
		return nil, err
	}
	if input.HiddenTemplates.IsSet() {
		if input.HiddenTemplates.IsNull() {
			return nil, ErrInput
		}
		items, _ := input.HiddenTemplates.Value()
		raw, err := json.Marshal(templateDTO(items))
		if err != nil {
			return nil, ErrInput
		}
		body["HiddenTemplates"] = raw
	}
	return body, nil
}
