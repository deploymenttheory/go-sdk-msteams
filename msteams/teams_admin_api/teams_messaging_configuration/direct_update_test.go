package teamsmessagingconfiguration_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_messaging_configuration"
)

// Authored protocol vectors verify one PATCH and the actual response, not tenant success.
func TestUnitDirectUpdateSequenceAndResponse(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"resource", 200, `{"Identity":"Global","Future":{"flag":false}}`},
		{"empty", 204, ""}, {"malformed", 200, `[]`},
		{"denied", 403, `{"code":"Forbidden"}`}, {"throttled", 429, `{"code":"TooManyRequests"}`}, {"unavailable", 503, `{"code":"Unavailable"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, runErr := testutil.Run(t.Context(), testutil.Case{Name: tc.name, Steps: []testutil.Exchange{
				{Request: testutil.WireRequest{Method: "PATCH", URL: "https://api.interfaces.records.teams.microsoft.com/Skype.Policy/configurations/TeamsMessagingConfiguration/configuration/Global", Audience: auth.TeamsAdminAudience, Headers: http.Header{"MPACmdlet": {"true"}, "X-MS-CmdletName": {"Set-CsTeamsMessagingConfiguration"}, "X-MS-Target-Uri": nil, "Content-Type": {"application/json; charset=utf-8"}}, JSON: json.RawMessage(`{"Identity":"Global","EnableVideoMessageCaptions":false}`)}, Reply: testutil.Reply{Status: tc.status, Headers: http.Header{"Content-Type": {"application/json"}}, Body: []byte(tc.body)}},
			}, Want: testutil.Expected{Status: tc.status, Body: []byte(tc.body)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				value, response, err := sdk.TeamsAdminAPI.TeamsMessagingConfigurations.UpdateById(ctx, "Global", resource.UpdateRequest{Settings: resource.Settings{ScalarSettings: resource.ScalarSettings{EnableVideoMessageCaptions: policy.Set(false)}}})
				if response == nil {
					t.Fatal("response lost")
				}
				switch {
				case tc.status >= 400:
					var api *client.APIError
					if !errors.As(err, &api) || api.StatusCode != tc.status || value != nil {
						t.Fatal("HTTP error lost or resource invented")
					}
				case tc.name == "malformed":
					if !errors.Is(err, client.ErrDecode) || value != nil {
						t.Fatal("invalid body did not retain decode failure")
					}
				case tc.name == "empty":
					if err != nil || value != nil {
						t.Fatal("empty response invented resource")
					}
				default:
					if err != nil || value == nil || string(value.RawFields["Future"]) != `{"flag":false}` {
						t.Fatal("resource response lost unknown fields")
					}
				}
				return testutil.Observation{Response: response}
			}})
			if runErr != nil || !result.Passed() {
				t.Fatalf("direct update differs: %v %+v", runErr, result.Differences())
			}
		})
	}
}

func TestUnitDirectUpdateValidatesBeforeCredentials(t *testing.T) {
	for _, cancelled := range []bool{false, true} {
		expected := resource.ErrInput
		if cancelled {
			expected = context.Canceled
		}
		result, err := testutil.Run(t.Context(), testutil.Case{Name: "local-validation", Want: testutil.Expected{Error: expected}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			if cancelled {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			input := resource.UpdateRequest{Controls: policy.Controls{Force: new(false)}}
			if cancelled {
				input = resource.UpdateRequest{Settings: resource.Settings{ScalarSettings: resource.ScalarSettings{EnableVideoMessageCaptions: policy.Set(false)}}}
			}
			value, response, err := sdk.TeamsAdminAPI.TeamsMessagingConfigurations.UpdateById(ctx, "Global", input)
			if value != nil || response != nil {
				t.Fatal("local rejection invented resource or response")
			}
			return testutil.Observation{Err: err}
		}})
		if err != nil || !result.Passed() {
			t.Fatalf("local update differs: %v %+v", err, result.Differences())
		}
	}
}

func TestUnitSelectedListIsCompleteReplacement(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value *policy.StringList
		wire  string
	}{
		{"empty", policy.Strings(), `[]`}, {"duplicates", policy.Strings("one", "one"), `["one","one"]`}, {"nullable", policy.NullableStrings(new("one"), nil), `["one",null]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := testutil.Run(t.Context(), testutil.Case{Name: tc.name, Steps: []testutil.Exchange{
				{Request: testutil.WireRequest{Method: "PATCH", URL: "https://api.interfaces.records.teams.microsoft.com/Skype.Policy/configurations/TeamsMessagingConfiguration/configuration/Global", Audience: auth.TeamsAdminAudience, Headers: http.Header{"MPACmdlet": {"true"}, "X-MS-CmdletName": {"Set-CsTeamsMessagingConfiguration"}, "X-MS-Target-Uri": nil, "Content-Type": {"application/json; charset=utf-8"}}, JSON: json.RawMessage(`{"Identity":"Global","FileTypeBlockList":` + tc.wire + `}`)}, Reply: testutil.Reply{Status: 204}},
			}, Want: testutil.Expected{Status: 204}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				value, response, err := sdk.TeamsAdminAPI.TeamsMessagingConfigurations.UpdateById(ctx, "Global", resource.UpdateRequest{Settings: resource.Settings{FileTypeBlockList: tc.value}})
				if value != nil {
					t.Fatal("empty response invented resource")
				}
				return testutil.Observation{Response: response, Err: err}
			}})
			if err != nil || !result.Passed() {
				t.Fatalf("replacement differs: %v %+v", err, result.Differences())
			}
		})
	}
}
