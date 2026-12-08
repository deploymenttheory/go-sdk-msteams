package recordingmessages

import (
	"encoding/json"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

// Settings is a sparse native write. A bound localization slice is a full array;
// nil slices become [], while an explicit null field fails the model's list rule.
type Settings struct {
	Description   policy.Field[string]
	Localizations policy.Field[[]*Localization]
}

// UpdateRequest contains the caller-supplied changes.
type UpdateRequest struct {
	Settings
	policy.Controls
}

// CreateRequest sends complete caller-supplied localization arrays.
type CreateRequest struct {
	Settings
	policy.Controls
}

func fields(input Settings) (map[string]json.RawMessage, error) {
	body := map[string]json.RawMessage{}
	if input.Description.IsSet() {
		raw, err := json.Marshal(input.Description)
		if err != nil {
			return nil, ErrInput
		}
		body["Description"] = raw
	}
	if input.Localizations.IsSet() {
		if input.Localizations.IsNull() {
			return nil, ErrInput
		}
		list, _ := input.Localizations.Value()
		raw, err := json.Marshal(localizationDTO(list))
		if err != nil {
			return nil, ErrInput
		}
		body["RecordingAndTranscriptionLocalizationCustomMessage"] = raw
	}
	return body, nil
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
