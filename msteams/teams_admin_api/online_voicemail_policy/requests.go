package onlinevoicemailpolicy

import (
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

// Settings preserves bound/unbound/null/false/empty values in sparse CRUD bodies.
// Audio-file settings are reference strings, never permission to read local files.
type Settings struct {
	Description                         policy.Field[string]   `json:"Description,omitzero"`
	ShareData                           policy.Field[string]   `json:"ShareData,omitzero"`
	PrimarySystemPromptLanguage         policy.Field[string]   `json:"PrimarySystemPromptLanguage,omitzero"`
	SecondarySystemPromptLanguage       policy.Field[string]   `json:"SecondarySystemPromptLanguage,omitzero"`
	PreambleAudioFile                   policy.Field[string]   `json:"PreambleAudioFile,omitzero"`
	PostambleAudioFile                  policy.Field[string]   `json:"PostambleAudioFile,omitzero"`
	EnableTranscription                 policy.Field[bool]     `json:"EnableTranscription,omitzero"`
	EnableTranscriptionProfanityMasking policy.Field[bool]     `json:"EnableTranscriptionProfanityMasking,omitzero"`
	EnableEditingCallAnswerRulesSetting policy.Field[bool]     `json:"EnableEditingCallAnswerRulesSetting,omitzero"`
	EnableTranscriptionTranslation      policy.Field[bool]     `json:"EnableTranscriptionTranslation,omitzero"`
	PreamblePostambleMandatory          policy.Field[bool]     `json:"PreamblePostambleMandatory,omitzero"`
	EnableVoicemailTriage               policy.Field[bool]     `json:"EnableVoicemailTriage,omitzero"`
	MaximumRecordingLength              policy.Field[TimeSpan] `json:"MaximumRecordingLength,omitzero"`
}
type UpdateRequest struct {
	Settings
	policy.Controls
}
type CreateRequest struct {
	Identity string
	Settings
	policy.Controls
}
