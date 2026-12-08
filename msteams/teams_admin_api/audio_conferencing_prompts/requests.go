package audioconferencingprompts

import (
	"encoding/json"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

// Settings contains complete typed arrays for sparse PATCH writes.
// Nil bound slices emit []; explicit null fields are not source DTO arrays.
type Settings struct {
	Prompts  policy.Field[[]*Prompt]
	Packages policy.Field[[]*PromptPackage]
}
type UpdateRequest struct {
	Settings
	policy.Controls
}

func promptDTO(x *Prompt) map[string]any {
	if x == nil {
		return nil
	}
	return map[string]any{"Identity": x.Identity, "Id": x.ID, "Name": x.Name, "AudioPrompt": x.AudioPrompt, "TextPrompt": x.TextPrompt, "Type": x.Type, "Locale": x.Locale}
}
func packageDTO(x *PromptPackage) map[string]any {
	if x == nil {
		return nil
	}
	return map[string]any{
		"Identity": x.Identity, "Id": x.ID, "Name": x.Name, "DefaultLocale": x.DefaultLocale,
		"InboundStartRecordingPrompt":  append([]*string{}, x.InboundStartRecordingPrompt...),
		"InboundEndRecordingPrompt":    append([]*string{}, x.InboundEndRecordingPrompt...),
		"OutboundStartRecordingPrompt": append([]*string{}, x.OutboundStartRecordingPrompt...),
		"OutboundEndRecordingPrompt":   append([]*string{}, x.OutboundEndRecordingPrompt...),
		"MeetingStartRecordingPrompt":  append([]*string{}, x.MeetingStartRecordingPrompt...),
		"MeetingEndRecordingPrompt":    append([]*string{}, x.MeetingEndRecordingPrompt...),
	}
}
func project[T any](values []*T, dto func(*T) map[string]any) []map[string]any {
	out := make([]map[string]any, len(values))
	for i, v := range values {
		out[i] = dto(v)
	}
	return out
}
func arrayField[T any](body map[string]json.RawMessage, key string, value policy.Field[[]*T], dto func(*T) map[string]any, valid func(*T) bool) error {
	if !value.IsSet() {
		return nil
	}
	if value.IsNull() {
		return ErrInput
	}
	items, _ := value.Value()
	for _, v := range items {
		if !valid(v) {
			return ErrInput
		}
	}
	raw, e := json.Marshal(project(items, dto))
	if e != nil {
		return ErrInput
	}
	body[key] = raw
	return nil
}
func fields(v Settings) (map[string]json.RawMessage, error) {
	out := make(map[string]json.RawMessage)
	if e := arrayField(out, "Prompts", v.Prompts, promptDTO, func(v *Prompt) bool { return v == nil || v.ID == nil || validID(*v.ID) }); e != nil {
		return nil, e
	}
	if e := arrayField(out, "Packages", v.Packages, packageDTO, func(v *PromptPackage) bool { return v == nil || v.ID == nil || validID(*v.ID) }); e != nil {
		return nil, e
	}
	return out, nil
}
