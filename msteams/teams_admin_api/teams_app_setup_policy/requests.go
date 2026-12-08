package teamsappsetuppolicy

import (
	"encoding/json"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

// Settings uses full arrays for sparse native writes. Nil slices encode []; an
// explicit null array field is not a source DTO shape.
type Settings struct {
	Description                 policy.Field[string] `json:"Description,omitzero"`
	AllowSideLoading            policy.Field[bool]   `json:"AllowSideLoading,omitzero"`
	AllowUserPinning            policy.Field[bool]   `json:"AllowUserPinning,omitzero"`
	AppPresetList               policy.Field[[]*App]
	PinnedAppBarApps            policy.Field[[]*PinnedApp]
	PinnedMessageBarApps        policy.Field[[]*PinnedApp]
	AppPresetMeetingList        policy.Field[[]*App]
	AdditionalCustomizationApps policy.Field[[]*CustomizationApp]
	PinnedCallingBarApps        policy.Field[[]*App]
}

// UpdateRequest selects settings for one sparse PATCH.
type UpdateRequest struct {
	Settings
	policy.Controls
}

// CreateRequest supplies the initial settings for one POST.
type CreateRequest struct {
	Settings
	policy.Controls
}

func appDTO(v []*App) []map[string]any {
	out := make([]map[string]any, len(v))
	for i, x := range v {
		if x != nil {
			out[i] = map[string]any{"Identity": x.Identity, "Id": x.ID}
		}
	}
	return out
}
func pinDTO(v []*PinnedApp) []map[string]any {
	out := make([]map[string]any, len(v))
	for i, x := range v {
		if x != nil {
			out[i] = map[string]any{"Identity": x.Identity, "Id": x.ID, "Order": x.Order}
		}
	}
	return out
}
func customizationDTO(v []*CustomizationApp) []map[string]any {
	out := make([]map[string]any, len(v))
	for i, x := range v {
		if x != nil {
			out[i] = map[string]any{"Identity": x.Identity, "Id": x.ID, "AdditionalCustomizationId": x.AdditionalCustomizationID}
		}
	}
	return out
}
func arrayField[T any](body map[string]json.RawMessage, key string, value policy.Field[[]*T], project func([]*T) []map[string]any) error {
	if !value.IsSet() {
		return nil
	}
	if value.IsNull() {
		return ErrInput
	}
	items, _ := value.Value()
	raw, e := json.Marshal(project(items))
	if e != nil {
		return ErrInput
	}
	body[key] = raw
	return nil
}
func fields(v Settings) (map[string]json.RawMessage, error) {
	body, e := policyrp.Fields(struct {
		Description      policy.Field[string] `json:"Description,omitzero"`
		AllowSideLoading policy.Field[bool]   `json:"AllowSideLoading,omitzero"`
		AllowUserPinning policy.Field[bool]   `json:"AllowUserPinning,omitzero"`
	}{v.Description, v.AllowSideLoading, v.AllowUserPinning})
	if e != nil {
		return nil, e
	}
	if e := arrayField(body, "AppPresetList", v.AppPresetList, appDTO); e != nil {
		return nil, e
	}
	if e := arrayField(body, "PinnedAppBarApps", v.PinnedAppBarApps, pinDTO); e != nil {
		return nil, e
	}
	if e := arrayField(body, "PinnedMessageBarApps", v.PinnedMessageBarApps, pinDTO); e != nil {
		return nil, e
	}
	if e := arrayField(body, "AppPresetMeetingList", v.AppPresetMeetingList, appDTO); e != nil {
		return nil, e
	}
	if e := arrayField(body, "AdditionalCustomizationApps", v.AdditionalCustomizationApps, customizationDTO); e != nil {
		return nil, e
	}
	if e := arrayField(body, "PinnedCallingBarApps", v.PinnedCallingBarApps, appDTO); e != nil {
		return nil, e
	}
	return body, nil
}
