package teamscustombannertext

import (
	"encoding/json"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

// Settings preserves omitted, explicit null and empty values. Text cannot bind null.
type Settings struct {
	Text        policy.Field[string] `json:"Text,omitzero"`
	Description policy.Field[string] `json:"Description,omitzero"`
}

// CreateRequest requires nonempty Text as the compiled New binder does.
type CreateRequest struct {
	Text        string
	Description policy.Field[string]
	policy.Controls
}

// UpdateRequest contains the caller-supplied changes.
type UpdateRequest struct {
	Settings
	policy.Controls
}

func fields(input Settings) (map[string]json.RawMessage, error) {
	if input.Text.IsNull() {
		return nil, ErrInput
	}
	return policyrp.Fields(input)
}
func put(body map[string]json.RawMessage, key string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return ErrInput
	}
	body[key] = raw
	return nil
}
func force(body map[string]json.RawMessage, controls policy.Controls) error {
	if controls.Force == nil {
		return nil
	}
	value := "False"
	if *controls.Force {
		value = "True"
	}
	return put(body, "Force", value)
}
