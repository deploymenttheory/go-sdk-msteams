package recordingmessages_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/recording_messages"
)

// Authored DTOs/receipts from the pinned Core recording/localization properties
// and identity/relative-ID bindings; not nonempty tenant captures. The public
// command supports localized messages, while current documentation warns that
// client effect is not fully released. Nothing here qualifies meeting display.
const authoredRecordingLocalization = `{"Identity":null,"Language":"en-US","InitiatorImplicit":"fixture initiator","ParticipantImplicit":"","InitiatorExplicit":null,"ParticipantExplicitRequested":"fixture requested","ParticipantExplicitProvided":null,"AgreementDialogue":"fixture agreement"}`
const authoredRecordingIdentity = "Global/" + relative
const authoredRecordingMessage = `{"Identity":"` + authoredRecordingIdentity + `","Id":"` + relative + `","Description":"","RecordingAndTranscriptionLocalizationCustomMessage":[` + authoredRecordingLocalization + `],"Future":false}`

func verifyAuthoredRecordingMessage(t *testing.T, value *resource.Message) {
	t.Helper()
	if value == nil || value.Identity == nil || *value.Identity != authoredRecordingIdentity || value.ID == nil || *value.ID != relative || value.Description == nil || *value.Description != "" || len(value.Localizations) != 1 || value.Localizations[0] == nil || value.Localizations[0].Language == nil || *value.Localizations[0].Language != "en-US" || value.Localizations[0].ParticipantImplicit == nil || *value.Localizations[0].ParticipantImplicit != "" || value.Localizations[0].InitiatorExplicit != nil || string(value.Localizations[0].RawFields["InitiatorExplicit"]) != "null" || string(value.RawFields["Future"]) != "false" {
		t.Fatal("recording message lost typed identity, localization, empty/null or future fields")
	}
}

func TestUnitRecordingAuthoredSelectorResponses(t *testing.T) {
	t.Parallel()
	const get = "Get-CsTeamsRecordingAndTranscriptionCustomMessage"
	const create = "New-CsTeamsRecordingAndTranscriptionCustomMessage"
	const patch = "Set-CsTeamsRecordingAndTranscriptionCustomMessage"
	const remove = "Remove-CsTeamsRecordingAndTranscriptionCustomMessage"
	for _, tc := range []struct {
		name, operation, selector, method, command, path string
		body                                             json.RawMessage
		status                                           int
	}{
		{"get-identity", "get", "identity", "GET", get, item, nil, 200},
		{"create-identity", "create", "identity", "POST", create, collection, json.RawMessage(`{"Identity":"` + authoredRecordingIdentity + `","Id":"` + relative + `","Description":"","RecordingAndTranscriptionLocalizationCustomMessage":[` + authoredRecordingLocalization + `]}`), 201},
		{"patch-identity", "patch", "identity", "PATCH", patch, item, json.RawMessage(`{"Identity":"` + authoredRecordingIdentity + `","Description":null}`), 204},
		{"remove-identity", "remove", "identity", "DELETE", remove, item, json.RawMessage(`{"Identity":"` + authoredRecordingIdentity + `"}`), 204},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reply := ""

			want := testutil.Expected{Body: []byte{}}
			if tc.operation == "get" || tc.operation == "create" {
				reply = authoredRecordingMessage
				want = testutil.Expected{JSON: json.RawMessage(reply), Body: []byte(reply)}
			}
			run(t, testutil.Case{Name: "typed-" + tc.name, Steps: []testutil.Exchange{wire(tc.method, tc.path, tc.command, tc.body, tc.status, reply)}, Want: want, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				s := sdk.TeamsAdminAPI.RecordingMessages
				var observed testutil.Observation
				var value *resource.Message
				switch tc.operation {
				case "get":
					if tc.selector == "id" {
						value, observed.Response, observed.Err = s.GetById(ctx, "Global/"+relative)
					} else {
						value, observed.Response, observed.Err = s.GetById(ctx, authoredRecordingIdentity)
					}
				case "create":
					input := resource.CreateRequest{Settings: resource.Settings{Description: policy.Set(""), Localizations: policy.Set([]*resource.Localization{fixtureLocalization()})}}
					if tc.selector == "id" {
						value, observed.Response, observed.Err = s.Create(ctx, "Global/"+relative, input)
					} else {
						value, observed.Response, observed.Err = s.Create(ctx, authoredRecordingIdentity, input)
					}
				case "patch":
					input := resource.UpdateRequest{Settings: resource.Settings{Description: policy.Null[string]()}}
					if tc.selector == "id" {
						value, observed.Response, observed.Err = s.UpdateById(ctx, "Global/"+relative, input)
					} else {
						value, observed.Response, observed.Err = s.UpdateById(ctx, authoredRecordingIdentity, input)
					}
				default:
					if tc.selector == "id" {
						value, observed.Response, observed.Err = s.DeleteById(ctx, "Global/"+relative, policy.Controls{})
					} else {
						value, observed.Response, observed.Err = s.DeleteById(ctx, authoredRecordingIdentity, policy.Controls{})
					}
				}
				if observed.Err == nil {
					if tc.operation == "get" || tc.operation == "create" {
						verifyAuthoredRecordingMessage(t, value)
					} else if value != nil {
						t.Fatal("empty recording receipt fabricated a readback")
					}
				}
				observed.Value = value
				return observed
			}})
		})
	}
}

func TestUnitRecordingAuthoredNonemptyFilterPreservesTypedItem(t *testing.T) {
	t.Parallel()
	other := strings.ReplaceAll(authoredRecordingMessage, relative, "00000000-0000-4000-8000-000000000032")
	reply := "[" + other + "," + authoredRecordingMessage + "]"
	want := "[" + authoredRecordingMessage + "]"
	run(t, testutil.Case{Name: "nonempty-recording-filter", Steps: []testutil.Exchange{wire("GET", collection, "Get-CsTeamsRecordingAndTranscriptionCustomMessage", nil, 200, reply)}, Want: testutil.Expected{JSON: json.RawMessage(want), Body: []byte(reply)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		values, response, err := sdk.TeamsAdminAPI.RecordingMessages.ListFiltered(ctx, "*"+relative)
		if err == nil {
			if len(values) != 1 {
				t.Fatal("nonempty recording filter selected the wrong resource")
			}
			verifyAuthoredRecordingMessage(t, values[0])
		}
		return testutil.Observation{Value: values, Response: response, Err: err}
	}})
}

func TestUnitRecordingAuthoredMalformed200RetainsResponse(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, reply string }{
		{"invalid-id", `{"Id":"not-a-guid"}`},
		{"null-language", `{"RecordingAndTranscriptionLocalizationCustomMessage":[{"Language":null}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run(t, testutil.Case{Name: tc.name, Steps: []testutil.Exchange{wire("GET", item, "Get-CsTeamsRecordingAndTranscriptionCustomMessage", nil, 200, tc.reply)}, Want: testutil.Expected{Body: []byte(tc.reply), Error: client.ErrDecode}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				value, response, err := sdk.TeamsAdminAPI.RecordingMessages.GetById(ctx, "Global/"+relative)
				if value != nil {
					t.Fatal("malformed recording reply exposed a fabricated result")
				}
				return testutil.Observation{Response: response, Err: err}
			}})
		})
	}
}

func TestUnitRecordingAuthoredReplacementAndExplicitReadback(t *testing.T) {
	t.Parallel()
	const nextLocalization = `{"Identity":null,"Language":"fr-FR","InitiatorImplicit":null,"ParticipantImplicit":"new message","InitiatorExplicit":null,"ParticipantExplicitRequested":null,"ParticipantExplicitProvided":null,"AgreementDialogue":null}`
	const updated = `{"Identity":"` + authoredRecordingIdentity + `","Id":"` + relative + `","Description":"","RecordingAndTranscriptionLocalizationCustomMessage":[` + nextLocalization + `],"Future":false}`
	// These authored replacement and explicit-read responses verify the wire
	// contract; they are not evidence of tenant persistence or client display.
	steps := []testutil.Exchange{
		wire("PATCH", item, "Set-CsTeamsRecordingAndTranscriptionCustomMessage", json.RawMessage(`{"Identity":"`+authoredRecordingIdentity+`","RecordingAndTranscriptionLocalizationCustomMessage":[`+nextLocalization+`]}`), 204, ""),
		wire("GET", item, "Get-CsTeamsRecordingAndTranscriptionCustomMessage", nil, 200, updated),
	}
	run(t, testutil.Case{Name: "recording-replacement", Steps: steps, Want: testutil.Expected{JSON: json.RawMessage(updated), Body: []byte(updated)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		add, err := resource.NewLocalization(resource.LocalizationInput{Language: "fr-FR", ParticipantImplicit: new("new message")})
		if err != nil {
			t.Fatal(err)
		}
		s := sdk.TeamsAdminAPI.RecordingMessages
		result, response, err := s.UpdateById(ctx, authoredRecordingIdentity, resource.UpdateRequest{Settings: resource.Settings{Localizations: policy.Set([]*resource.Localization{add})}})
		if err != nil || response == nil || response.StatusCode() != 204 || result != nil {
			t.Fatal("direct recording update returned an unexpected resource")
		}
		value, response, err := s.GetById(ctx, authoredRecordingIdentity)
		if err == nil && (value == nil || value.Description == nil || *value.Description != "" || len(value.Localizations) != 1 || value.Localizations[0] == nil || value.Localizations[0].Language == nil || *value.Localizations[0].Language != "fr-FR" || value.Localizations[0].ParticipantImplicit == nil || *value.Localizations[0].ParticipantImplicit != "new message") {
			t.Fatal("authored recording readback lost the replacement or an omitted scalar")
		}
		return testutil.Observation{Value: value, Response: response, Err: err}
	}})
}
