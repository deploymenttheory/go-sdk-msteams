package recordingmessages

import (
	"encoding/json"
)

// LocalizationInput mirrors the local builder, without a locale whitelist or
// invented text limits. Empty required Language fails; whitespace is preserved.
type LocalizationInput struct {
	Language                     string
	InitiatorImplicit            *string
	ParticipantImplicit          *string
	InitiatorExplicit            *string
	ParticipantExplicitRequested *string
	ParticipantExplicitProvided  *string
	AgreementDialogue            *string
}

// NewLocalization is a pure local builder; it performs no token or HTTP work.
func NewLocalization(input LocalizationInput) (*Localization, error) {
	if input.Language == "" {
		return nil, ErrInput
	}
	return cloneLocalization(&Localization{Language: &input.Language, InitiatorImplicit: input.InitiatorImplicit, ParticipantImplicit: input.ParticipantImplicit, InitiatorExplicit: input.InitiatorExplicit, ParticipantExplicitRequested: input.ParticipantExplicitRequested, ParticipantExplicitProvided: input.ParticipantExplicitProvided, AgreementDialogue: input.AgreementDialogue}), nil
}
func cloneString(v *string) *string {
	if v == nil {
		return nil
	}
	return new(*v)
}
func cloneLocalization(v *Localization) *Localization {
	if v == nil {
		return nil
	}
	x := *v
	x.Identity = cloneString(v.Identity)
	x.Language = cloneString(v.Language)
	x.InitiatorImplicit = cloneString(v.InitiatorImplicit)
	x.ParticipantImplicit = cloneString(v.ParticipantImplicit)
	x.InitiatorExplicit = cloneString(v.InitiatorExplicit)
	x.ParticipantExplicitRequested = cloneString(v.ParticipantExplicitRequested)
	x.ParticipantExplicitProvided = cloneString(v.ParticipantExplicitProvided)
	x.AgreementDialogue = cloneString(v.AgreementDialogue)
	if v.RawFields != nil {
		x.RawFields = make(map[string]json.RawMessage, len(v.RawFields))
		for k, raw := range v.RawFields {
			x.RawFields[k] = append(json.RawMessage(nil), raw...)
		}
	}
	return &x
}

// localizationDTO excludes future received fields, just as the pinned model
// serializer does, while serializing every known nullable child property.
func localizationDTO(v []*Localization) []map[string]*string {
	result := make([]map[string]*string, len(v))
	for i, x := range v {
		if x != nil {
			result[i] = map[string]*string{"Identity": x.Identity, "Language": x.Language, "InitiatorImplicit": x.InitiatorImplicit, "ParticipantImplicit": x.ParticipantImplicit, "InitiatorExplicit": x.InitiatorExplicit, "ParticipantExplicitRequested": x.ParticipantExplicitRequested, "ParticipantExplicitProvided": x.ParticipantExplicitProvided, "AgreementDialogue": x.AgreementDialogue}
		}
	}
	return result
}
