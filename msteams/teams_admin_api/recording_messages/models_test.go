package recordingmessages_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/recording_messages"
)

func sameJSON(a, b []byte) bool {
	var x, y any
	return json.Unmarshal(a, &x) == nil && json.Unmarshal(b, &y) == nil && reflect.DeepEqual(x, y)
}

type modelFixture struct {
	Models []struct {
		Name        string
		Observation struct {
			Failure *string
			Value   json.RawMessage
		}
	} `json:"models"`
}

func models(t *testing.T) modelFixture {
	t.Helper()

	v := modelFixture{
		Models: []struct {
			Name        string
			Observation struct {
				Failure *string
				Value   json.RawMessage
			}
		}{

			{
				Name: "language-null",
				Observation: struct {
					Failure *string
					Value   json.RawMessage
				}{
					Failure: new("System.ArgumentNullException"),
				},
			},

			{
				Name: "language-empty",
				Observation: struct {
					Failure *string
					Value   json.RawMessage
				}{
					Value: json.RawMessage("{\"AgreementDialogue\":null,\"Identity\":null,\"InitiatorExplicit\":null,\"InitiatorImplicit\":null,\"Language\":\"\",\"ParticipantExplicitProvided\":null,\"ParticipantExplicitRequested\":null,\"ParticipantImplicit\":null}"),
				},
			},

			{
				Name: "language-space",
				Observation: struct {
					Failure *string
					Value   json.RawMessage
				}{
					Value: json.RawMessage("{\"AgreementDialogue\":null,\"Identity\":null,\"InitiatorExplicit\":null,\"InitiatorImplicit\":null,\"Language\":\" \",\"ParticipantExplicitProvided\":null,\"ParticipantExplicitRequested\":null,\"ParticipantImplicit\":null}"),
				},
			},

			{
				Name: "language-future",
				Observation: struct {
					Failure *string
					Value   json.RawMessage
				}{
					Value: json.RawMessage("{\"AgreementDialogue\":null,\"Identity\":null,\"InitiatorExplicit\":null,\"InitiatorImplicit\":null,\"Language\":\"Future-Language\",\"ParticipantExplicitProvided\":null,\"ParticipantExplicitRequested\":null,\"ParticipantImplicit\":null}"),
				},
			},

			{
				Name: "localization-absent",
				Observation: struct {
					Failure *string
					Value   json.RawMessage
				}{
					Value: json.RawMessage("{\"AgreementDialogue\":null,\"Identity\":null,\"InitiatorExplicit\":null,\"InitiatorImplicit\":null,\"Language\":null,\"ParticipantExplicitProvided\":null,\"ParticipantExplicitRequested\":null,\"ParticipantImplicit\":null}"),
				},
			},

			{
				Name: "localization-null-language",
				Observation: struct {
					Failure *string
					Value   json.RawMessage
				}{
					Failure: new("Newtonsoft.Json.JsonSerializationException"),
				},
			},

			{
				Name: "message-absent",
				Observation: struct {
					Failure *string
					Value   json.RawMessage
				}{
					Value: json.RawMessage("{\"Description\":null,\"Id\":null,\"Identity\":null,\"RecordingAndTranscriptionLocalizationCustomMessage\":[]}"),
				},
			},

			{
				Name: "message-null-id",
				Observation: struct {
					Failure *string
					Value   json.RawMessage
				}{
					Value: json.RawMessage("{\"Description\":null,\"Id\":null,\"Identity\":null,\"RecordingAndTranscriptionLocalizationCustomMessage\":[]}"),
				},
			},

			{
				Name: "message-empty-id",
				Observation: struct {
					Failure *string
					Value   json.RawMessage
				}{
					Failure: new("XsdClassGenerator.PropertyArgumentException"),
				},
			},

			{
				Name: "message-invalid-id",
				Observation: struct {
					Failure *string
					Value   json.RawMessage
				}{
					Failure: new("XsdClassGenerator.PropertyArgumentException"),
				},
			},

			{
				Name: "message-id-final-lf",
				Observation: struct {
					Failure *string
					Value   json.RawMessage
				}{
					Value: json.RawMessage("{\"Description\":null,\"Id\":\"00000000-0000-4000-8000-000000000031\\n\",\"Identity\":null,\"RecordingAndTranscriptionLocalizationCustomMessage\":[]}"),
				},
			},

			{
				Name: "message-null-collection",
				Observation: struct {
					Failure *string
					Value   json.RawMessage
				}{
					Failure: new("Newtonsoft.Json.JsonSerializationException"),
				},
			},

			{
				Name: "message-long-description",
				Observation: struct {
					Failure *string
					Value   json.RawMessage
				}{
					Value: json.RawMessage("{\"Description\":\"" + strings.Repeat("x", 2000) + "\",\"Id\":null,\"Identity\":null,\"RecordingAndTranscriptionLocalizationCustomMessage\":[]}"),
				},
			},
		},
	}

	return v
}
func TestUnitRecordingTypedModelSetterAndConstructorRules(t *testing.T) {
	t.Parallel()
	for _, c := range models(t).Models {
		var value any
		var err error
		switch c.Name {
		case "language-null", "localization-null-language":
			var v resource.Localization
			err = json.Unmarshal([]byte(`{"Language":null}`), &v)
			value = &v
		case "language-empty":
			value = &resource.Localization{Language: new("")}
		case "language-space":
			value = &resource.Localization{Language: new(" ")}
		case "language-future":
			value = &resource.Localization{Language: new("Future-Language")}
		case "localization-absent":
			value = &resource.Localization{}
		case "message-absent", "message-null-id":
			value = &resource.Message{}
		case "message-empty-id", "message-invalid-id", "message-null-collection":
			body := `{"Id":""}`
			if c.Name == "message-invalid-id" {
				body = `{"Id":"fixture-invalid"}`
			}
			if c.Name == "message-null-collection" {
				body = `{"RecordingAndTranscriptionLocalizationCustomMessage":null}`
			}
			var v resource.Message
			err = json.Unmarshal([]byte(body), &v)
			value = &v
		case "message-id-final-lf":
			value = &resource.Message{ID: new(relative + "\n")}
		case "message-long-description":
			value = &resource.Message{Description: new(strings.Repeat("x", 2000))}
		default:
			t.Fatal("unmapped pinned model case")
		}
		if (err != nil) != (c.Observation.Failure != nil) {
			t.Fatal("pinned model acceptance changed: " + c.Name)
		}
		if err != nil {
			continue
		}
		raw, e := json.Marshal(value)
		if e != nil || !sameJSON(raw, c.Observation.Value) {
			t.Fatal("pinned constructor projection changed: " + c.Name)
		}
	}
}
func TestUnitRecordingSnapshotsRetainPresenceAndRejectEarlierBadSetters(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{`{}`, `{"Identity":"fixture-private","Id":null,"Future":{"a":[],"b":null}}`, `{"Id":"` + relative + `\n","RecordingAndTranscriptionLocalizationCustomMessage":[{"Language":"","InitiatorImplicit":"","Future":false},null]}`} {
		var v resource.Message
		if json.Unmarshal([]byte(raw), &v) != nil {
			t.Fatal("valid snapshot rejected")
		}
		after, e := json.Marshal(v)
		if e != nil || !sameJSON([]byte(raw), after) {
			t.Fatal("recording snapshot presence changed")
		}
		if strings.Contains(fmt.Sprintf("%v %#v", v, v), "fixture-private") {
			t.Fatal("recording formatting exposed tenant data")
		}
	}
	for _, raw := range []string{`{"Id":"bad","Id":"` + relative + `"}`, `{"RecordingAndTranscriptionLocalizationCustomMessage":null,"RecordingAndTranscriptionLocalizationCustomMessage":[]}`, `{"RecordingAndTranscriptionLocalizationCustomMessage":[{"Language":null,"Language":"en-US"}]}`, `[]`} {
		var v resource.Message
		if json.Unmarshal([]byte(raw), &v) == nil {
			t.Fatal("earlier setter failure bypassed")
		}
	}
}
