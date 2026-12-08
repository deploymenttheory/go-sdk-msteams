package teamsapppermissionpolicy

import (
	"encoding/json"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

// Settings is a sparse native write with full replacement arrays. Nil slices
// become []; explicit null array fields are not emitted by the source DTO.
type Settings struct {
	Description            policy.Field[string] `json:"Description,omitzero"`
	DefaultCatalogAppsType policy.Field[string] `json:"DefaultCatalogAppsType,omitzero"`
	GlobalCatalogAppsType  policy.Field[string] `json:"GlobalCatalogAppsType,omitzero"`
	PrivateCatalogAppsType policy.Field[string] `json:"PrivateCatalogAppsType,omitzero"`
	DefaultCatalogApps     policy.Field[[]*CatalogApp]
	GlobalCatalogApps      policy.Field[[]*CatalogApp]
	PrivateCatalogApps     policy.Field[[]*CatalogApp]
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

func fields(input Settings) (map[string]json.RawMessage, error) {
	body, e := policyrp.Fields(struct {
		Description            policy.Field[string] `json:"Description,omitzero"`
		DefaultCatalogAppsType policy.Field[string] `json:"DefaultCatalogAppsType,omitzero"`
		GlobalCatalogAppsType  policy.Field[string] `json:"GlobalCatalogAppsType,omitzero"`
		PrivateCatalogAppsType policy.Field[string] `json:"PrivateCatalogAppsType,omitzero"`
	}{input.Description, input.DefaultCatalogAppsType, input.GlobalCatalogAppsType, input.PrivateCatalogAppsType})
	if e != nil {
		return nil, e
	}
	for _, c := range []struct {
		name  string
		value policy.Field[[]*CatalogApp]
	}{{"DefaultCatalogApps", input.DefaultCatalogApps}, {"GlobalCatalogApps", input.GlobalCatalogApps}, {"PrivateCatalogApps", input.PrivateCatalogApps}} {
		if !c.value.IsSet() {
			continue
		}
		if c.value.IsNull() {
			return nil, ErrInput
		}
		items, _ := c.value.Value()
		raw, e := json.Marshal(appDTO(items))
		if e != nil {
			return nil, ErrInput
		}
		body[c.name] = raw
	}
	return body, nil
}
