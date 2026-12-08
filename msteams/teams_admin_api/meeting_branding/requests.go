package meetingbranding

import (
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

// Fields distinguishes unbound, explicit null, false and empty scalar values.
type Fields struct {
	DefaultTheme                                 policy.Field[string] `json:"DefaultTheme,omitzero"`
	EnableMeetingOptionsThemeOverride            policy.Field[bool]   `json:"EnableMeetingOptionsThemeOverride,omitzero"`
	EnableMeetingOptionsBrandedReactionsOverride policy.Field[bool]   `json:"EnableMeetingOptionsBrandedReactionsOverride,omitzero"`
	EnableNdiAssuranceSlate                      policy.Field[bool]   `json:"EnableNdiAssuranceSlate,omitzero"`
	EnableMeetingBackgroundImages                policy.Field[bool]   `json:"EnableMeetingBackgroundImages,omitzero"`
	RequireBackgroundEffect                      policy.Field[bool]   `json:"RequireBackgroundEffect,omitzero"`
}

// Settings sends full object arrays. A nil list omits the property; Assets[T]()
// sends []. Nested elements use known public properties, including explicit nulls.
type Settings struct {
	Fields
	NDIAssuranceSlateImages *AssetList[AssuranceSlate]  `json:"NdiAssuranceSlateImages,omitempty"`
	MeetingBackgroundImages *AssetList[BackgroundImage] `json:"MeetingBackgroundImages,omitempty"`
	MeetingBrandingThemes   *AssetList[BrandingTheme]   `json:"MeetingBrandingThemes,omitempty"`
}

// UpdateRequest sends caller-supplied settings in one PATCH.
type UpdateRequest struct {
	Settings
	policy.Controls
}
type CreateRequest struct {
	Identity string
	Settings
	policy.Controls
}
