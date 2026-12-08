package conversationrolessetting_test

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	settings "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/conversation_roles_setting"
)

const route = "https://api.interfaces.records.teams.microsoft.com/Skype.Policy/configurations/ConversationRolesSetting"
const firstID = "00000000-0000-4000-8000-000000000001"
const firstRole = `{"Identity":"Global/00000000-0000-4000-8000-000000000001","Id":"00000000-0000-4000-8000-000000000001","Name":"Controlled role","Permissions":{"Chat":{"AddParticipants":false},"Calling":{"SendAudio":true}},"IsAssignable":null,"CreatedAt":"2027-01-01T00:00:00","UpdatedAt":"2027-01-02T00:00:00Z"}`
const before = `{"Identity":"Global","ConversationRoles":[` + firstRole + `],"Future":[]}`

// Response bodies are authored source-constrained DTO vectors, never successful
// tenant evidence. Captured expected requests are offline pinned serializer output.
func wire(method, path, command, body string, status int, response string) testutil.Exchange {
	headers := http.Header{"MPACmdlet": {"true"}, "X-MS-CmdletName": {command}, "X-MS-Target-Uri": nil}
	var raw json.RawMessage
	if body != "" {
		raw = json.RawMessage(body)
		headers.Set("Content-Type", "application/json; charset=utf-8")
	}
	return testutil.Exchange{Request: testutil.WireRequest{Method: method, URL: route + path, Audience: auth.TeamsAdminAudience, Headers: headers, JSON: raw}, Reply: testutil.Reply{Status: status, Headers: http.Header{"Content-Type": {"application/json"}}, Body: []byte(response)}}
}
func run(t *testing.T, c testutil.Case) {
	t.Helper()

	result, e := testutil.Run(t.Context(), c)
	if e != nil || !result.Passed() {
		t.Fatalf("conversation settings vector differed: %v %+v", e, result.Differences())
	}
}
func TestUnitConversationSettingsGetSetsPreservePresenceAndLocalFilter(t *testing.T) {
	t.Parallel()
	run(t, testutil.Case{Name: "get-selectors", Steps: []testutil.Exchange{
		wire("GET", "/configuration/Global", "Get-CsConversationRolesSetting", "", 200, before),
		wire("GET", "", "Get-CsConversationRolesSetting", "", 200, `[`+before+`]`),
		wire("GET", "", "Get-CsConversationRolesSetting", "", 200, `[`+before+`]`),
		wire("GET", "", "Get-CsConversationRolesSetting", "", 200, `[`+before+`]`),
	}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		service := sdk.TeamsAdminAPI.ConversationRoleSettings
		value, _, e := service.GetById(ctx, "Global")
		if e != nil {
			return testutil.Observation{Err: e}
		}
		if value == nil || len(value.ConversationRoles) != 1 || value.ConversationRoles[0].ID == nil || *value.ConversationRoles[0].ID != firstID || string(value.RawFields["Future"]) != "[]" {
			t.Fatal("typed list/unknown presence lost")
		}
		raw, e := json.Marshal(value)
		var actual, expected any
		if e != nil || json.Unmarshal(raw, &actual) != nil || json.Unmarshal([]byte(before), &expected) != nil || !reflect.DeepEqual(actual, expected) {
			t.Fatal("full settings response snapshot changed")
		}
		values, _, e := service.List(ctx)
		if e != nil {
			return testutil.Observation{Err: e}
		}
		if len(values) != 1 {
			t.Fatal("list missing")
		}
		values, _, e = service.ListFiltered(ctx, "Glo*")
		if e != nil {
			return testutil.Observation{Err: e}
		}
		if len(values) != 1 {
			t.Fatal("wildcard missing")
		}
		values, _, e = service.ListFiltered(ctx, " ")
		if e == nil && len(values) != 0 {
			t.Fatal("literal whitespace changed")
		}
		return testutil.Observation{Err: e}
	}})
}
func TestUnitConversationSettingsNullOmittedAndEmptyResponseCollections(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{`{}`, `{"ConversationRoles":null}`, `{"ConversationRoles":[]}`} {
		var value settings.Configuration
		if json.Unmarshal([]byte(raw), &value) != nil || value.ConversationRoles == nil || len(value.ConversationRoles) != 0 {
			t.Fatal("CLR empty collection projection changed")
		}
		encoded, e := json.Marshal(value)
		var actual, expected any
		if e != nil || json.Unmarshal(encoded, &actual) != nil || json.Unmarshal([]byte(raw), &expected) != nil || !reflect.DeepEqual(actual, expected) {
			t.Fatal("null/omitted/empty raw presence lost")
		}
	}
	var value settings.Configuration
	if json.Unmarshal([]byte(`{"ConversationRoles":[null]}`), &value) != nil || len(value.ConversationRoles) != 1 || value.ConversationRoles[0] != nil {
		t.Fatal("source-accepted null element rejected")
	}
}
