package teamsmeetingconfiguration

import (
	"encoding/json"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

// ScalarSettings distinguishes omission, explicit null and bound false, zero
// or empty values for the 20 scalar Set parameters. The six port/range DTO
// setters require positive UInt32 values; no 65535 cap, URL or enum is invented.
type ScalarSettings struct {
	LogoURL                                policy.Field[string] `json:"LogoURL,omitzero"`
	LegalURL                               policy.Field[string] `json:"LegalURL,omitzero"`
	HelpURL                                policy.Field[string] `json:"HelpURL,omitzero"`
	CustomFooterText                       policy.Field[string] `json:"CustomFooterText,omitzero"`
	DisableAnonymousJoin                   policy.Field[bool]   `json:"DisableAnonymousJoin,omitzero"`
	DisableAppInteractionForAnonymousUsers policy.Field[bool]   `json:"DisableAppInteractionForAnonymousUsers,omitzero"`
	EnableQoS                              policy.Field[bool]   `json:"EnableQoS,omitzero"`
	EnableAttributedTranscripts            policy.Field[bool]   `json:"EnableAttributedTranscripts,omitzero"`
	EnableGraphTranscriptAccess            policy.Field[bool]   `json:"EnableGraphTranscriptAccess,omitzero"`
	EnableWorkIQTranscriptAccess           policy.Field[bool]   `json:"EnableWorkIQTranscriptAccess,omitzero"`
	ClientAudioPort                        policy.Field[uint32] `json:"ClientAudioPort,omitzero"`
	ClientAudioPortRange                   policy.Field[uint32] `json:"ClientAudioPortRange,omitzero"`
	ClientVideoPort                        policy.Field[uint32] `json:"ClientVideoPort,omitzero"`
	ClientVideoPortRange                   policy.Field[uint32] `json:"ClientVideoPortRange,omitzero"`
	ClientAppSharingPort                   policy.Field[uint32] `json:"ClientAppSharingPort,omitzero"`
	ClientAppSharingPortRange              policy.Field[uint32] `json:"ClientAppSharingPortRange,omitzero"`
	ClientMediaPortRangeEnabled            policy.Field[bool]   `json:"ClientMediaPortRangeEnabled,omitzero"`
	LimitPresenterRolePermissions          policy.Field[bool]   `json:"LimitPresenterRolePermissions,omitzero"`
	FeedbackSurveyForAnonymousUsers        policy.Field[string] `json:"FeedbackSurveyForAnonymousUsers,omitzero"`
	ReportMeeting                          policy.Field[string] `json:"ReportMeeting,omitzero"`
}

func (ScalarSettings) String() string     { return "meeting configuration settings (redacted)" }
func (v ScalarSettings) GoString() string { return v.String() }

// Settings is one PATCH body. A bound PublishedEntraAuthenticationContexts is
// caller's complete replacement list. Bound null or a nil replacement normalizes
// to []; the SDK does not read or merge the existing list.
type Settings struct {
	ScalarSettings
	PublishedEntraAuthenticationContexts policy.Field[[]*PublishedEntraAuthenticationContext] `json:"PublishedEntraAuthenticationContexts,omitzero"`
}

func (Settings) String() string     { return "meeting configuration settings (redacted)" }
func (v Settings) GoString() string { return v.String() }

// UpdateRequest sends the selected settings in one PATCH. Lists are complete replacements.
type UpdateRequest struct {
	Settings
	policy.Controls
}

// A received model marshals its raw snapshot for inspection. Writes instead
// project exactly the seven own source properties, including null defaults.
type authenticationContextWrite struct {
	Identity             *string `json:"Identity"`
	ID                   *string `json:"Id"`
	PublishedName        *string `json:"PublishedName"`
	PublishedDescription *string `json:"PublishedDescription"`
	EntraName            *string `json:"EntraName"`
	EntraDescription     *string `json:"EntraDescription"`
	Published            *bool   `json:"Published"`
}

func meetingFields(input Settings) (map[string]json.RawMessage, error) {
	if err := validatePositivePorts(input.ScalarSettings); err != nil {
		return nil, err
	}
	fields, err := policyrp.Fields(input.ScalarSettings)
	if err != nil {
		return nil, err
	}
	if input.PublishedEntraAuthenticationContexts.IsSet() {
		values, _ := input.PublishedEntraAuthenticationContexts.Value()
		wire := make([]*authenticationContextWrite, len(values))
		for i, v := range values {
			if v == nil {
				continue
			}
			if err := v.Validate(); err != nil {
				return nil, err
			}
			wire[i] = &authenticationContextWrite{v.Identity, v.ID, v.PublishedName, v.PublishedDescription, v.EntraName, v.EntraDescription, v.Published}
		}
		raw, err := json.Marshal(wire)
		if err != nil {
			return nil, ErrInput
		}
		fields["PublishedEntraAuthenticationContexts"] = raw
	}
	return fields, nil
}

// The public parameter setters store zero, but the own DTO positiveInteger
// setters reject it before sending the update.
func validatePositivePorts(input ScalarSettings) error {
	for _, field := range []policy.Field[uint32]{input.ClientAudioPort, input.ClientAudioPortRange, input.ClientVideoPort, input.ClientVideoPortRange, input.ClientAppSharingPort, input.ClientAppSharingPortRange} {
		if value, ok := field.Value(); ok && value == 0 {
			return ErrInput
		}
	}
	return nil
}
