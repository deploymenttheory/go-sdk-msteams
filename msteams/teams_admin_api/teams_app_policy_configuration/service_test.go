package teamsapppolicyconfiguration_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	config "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_app_policy_configuration"
)

const route = "https://api.interfaces.records.teams.microsoft.com/Skype.Policy/configurations/TeamsAppPolicyConfiguration"
const before = `{"Identity":"Global","AppCatalogUri":"https://catalog.example.invalid/","ResourceUri":null,"Future":[]}`
const after = `{"Identity":"Global","AppCatalogUri":null,"ResourceUri":null,"Future":[]}`

// Bodies below are authored model vectors constrained by the pinned setters and
// serializer observation, not successful tenant responses.
func wire(method, path, command, body string, status int, reply string) testutil.Exchange {
	headers := http.Header{"MPACmdlet": {"true"}, "X-MS-CmdletName": {command}, "X-MS-Target-Uri": nil}
	var input json.RawMessage
	if body != "" {
		input = json.RawMessage(body)
		headers.Set("Content-Type", "application/json; charset=utf-8")
	}
	return testutil.Exchange{Request: testutil.WireRequest{Method: method, URL: route + path, Audience: auth.TeamsAdminAudience, Headers: headers, JSON: input}, Reply: testutil.Reply{Status: status, Headers: http.Header{"Content-Type": {"application/json"}}, Body: []byte(reply)}}
}
func run(t *testing.T, c testutil.Case) {
	t.Helper()

	result, err := testutil.Run(t.Context(), c)
	if err != nil || !result.Passed() {
		t.Fatalf("conditional TeamsAppPolicyConfiguration contract differed: %v %+v", err, result.Differences())
	}
}

func TestUnitConditionalGetIdentityFilterAndNullableProjection(t *testing.T) {
	t.Parallel()
	run(t, testutil.Case{Name: "get-identity-filter", Steps: []testutil.Exchange{
		wire("GET", "/configuration/Global", "Get-CsTeamsAppPolicyConfiguration", "", 200, before),
		wire("GET", "", "Get-CsTeamsAppPolicyConfiguration", "", 200, `[`+before+`]`),
		wire("GET", "", "Get-CsTeamsAppPolicyConfiguration", "", 200, `[`+before+`]`),
		wire("GET", "", "Get-CsTeamsAppPolicyConfiguration", "", 200, `[`+before+`]`),
	}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		service := sdk.TeamsAdminAPI.TeamsAppPolicyConfigurations
		value, _, err := service.GetById(ctx, "Global")
		if err != nil {
			return testutil.Observation{Err: err}
		}
		if value == nil || value.Identity == nil || *value.Identity != "Global" || value.AppCatalogURI == nil || *value.AppCatalogURI != "https://catalog.example.invalid/" || value.ResourceURI != nil || string(value.RawFields["Future"]) != "[]" {
			t.Fatal("conditional typed identity/presence projection changed")
		}
		values, _, err := service.List(ctx)
		if err != nil {
			return testutil.Observation{Err: err}
		}
		if len(values) != 1 {
			t.Fatal("omitted filter did not preserve the collection")
		}
		values, _, err = service.ListFiltered(ctx, " ")
		if err != nil {
			return testutil.Observation{Err: err}
		}
		if len(values) != 0 {
			t.Fatal("whitespace filter was trimmed instead of matched literally")
		}
		values, _, err = service.ListFiltered(ctx, "Glo*")
		if err == nil && (len(values) != 1 || values[0].Identity == nil || *values[0].Identity != "Global") {
			t.Fatal("conditional local filter discarded Global identity")
		}
		return testutil.Observation{Err: err}
	}})
}

func TestUnitConditionalUpdatePreservesExplicitNullAndResource(t *testing.T) {
	t.Parallel()
	run(t, testutil.Case{Name: "set-null", Steps: []testutil.Exchange{
		wire("PATCH", "/configuration/Global", "Set-CsTeamsAppPolicyConfiguration", `{"Identity":"Global","AppCatalogUri":null}`, 200, after),
	}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		result, response, err := sdk.TeamsAdminAPI.TeamsAppPolicyConfigurations.UpdateById(ctx, "Global", config.UpdateRequest{Settings: config.Settings{AppCatalogURI: policy.Null[string]()}})
		if err == nil && (result == nil || result.AppCatalogURI != nil || string(result.RawFields["AppCatalogUri"]) != "null" || string(result.RawFields["Future"]) != "[]" || response == nil) {
			t.Fatal("conditional update lost explicit null or response fields")
		}
		return testutil.Observation{Err: err}
	}})
}

func TestUnitConditionalUpdateRetainsHTTPAndDecodeFailures(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		status int
		body   string
		want   error
	}{
		{"denied", 403, `{"code":"Forbidden"}`, auth.ErrForbidden},
		{"invalid-body", 200, `[]`, client.ErrDecode},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run(t, testutil.Case{Name: tc.name, Steps: []testutil.Exchange{wire("PATCH", "/configuration/Global", "Set-CsTeamsAppPolicyConfiguration", `{"Identity":"Global","AppCatalogUri":null}`, tc.status, tc.body)}, Want: testutil.Expected{Error: tc.want, Status: tc.status, Body: []byte(tc.body)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				result, response, err := sdk.TeamsAdminAPI.TeamsAppPolicyConfigurations.UpdateById(ctx, "Global", config.UpdateRequest{Settings: config.Settings{AppCatalogURI: policy.Null[string]()}})
				if result != nil || response == nil || !errors.Is(err, tc.want) {
					t.Fatal("update failure lost response or invented resource")
				}
				return testutil.Observation{Response: response, Err: err}
			}})
		})
	}
}

func TestUnitConditionalSelectedSettingValidationPrecedesCredentials(t *testing.T) {
	t.Parallel()
	for _, settings := range []config.Settings{{AppCatalogURI: policy.Set("")}, {ResourceURI: policy.Set("http://resource.example.invalid/")}, {}} {
		run(t, testutil.Case{Name: "invalid-setting", Want: testutil.Expected{Error: config.ErrInput}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			_, _, err := sdk.TeamsAdminAPI.TeamsAppPolicyConfigurations.UpdateById(ctx, "Global", config.UpdateRequest{Settings: settings})
			return testutil.Observation{Err: err}
		}})
	}
}

func TestUnitConditionalResponseSnapshotPreservesRawFields(t *testing.T) {
	t.Parallel()
	var value config.Configuration
	if json.Unmarshal([]byte(before), &value) != nil {
		t.Fatal("conditional model failed to decode")
	}
	got, err := json.Marshal(value)
	var actual, expected any
	if err != nil || json.Unmarshal(got, &actual) != nil || json.Unmarshal([]byte(before), &expected) != nil || !reflect.DeepEqual(actual, expected) {
		t.Fatal("conditional model lost complete response snapshot")
	}
	for _, raw := range []string{`{"Identity":"Global","AppCatalogUri":"http://catalog.example.invalid/"}`, `[]`, `null`} {
		if !errors.Is(json.Unmarshal([]byte(raw), &value), client.ErrDecode) {
			t.Fatal("conditional model accepted an invalid known setting")
		}
	}
}

func TestUnitConditionalSparsePatchOmitsUnboundFieldsAndKeepsFalseForce(t *testing.T) {
	t.Parallel()
	flag := false
	run(t, testutil.Case{Name: "sparse-false-force", Steps: []testutil.Exchange{wire("PATCH", "/configuration/Global", "Set-CsTeamsAppPolicyConfiguration", `{"Identity":"Global","AppCatalogUri":"https://catalog.example.invalid/","Force":"False"}`, 204, "")}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		_, _, err := sdk.TeamsAdminAPI.TeamsAppPolicyConfigurations.UpdateById(ctx, "Global", config.UpdateRequest{Settings: config.Settings{AppCatalogURI: policy.Set[string]("https://catalog.example.invalid/")}, Controls: policy.Controls{Force: &flag}})
		return testutil.Observation{Err: err}
	}})
}

func TestUnitConditionalURIPreservesPinnedPrefixAndFinalLFBehavior(t *testing.T) {
	t.Parallel()
	selected := "HTTPS://catalog.example.invalid/\n"
	body := `{"Identity":"Global","AppCatalogUri":"HTTPS://catalog.example.invalid/\n"}`
	run(t, testutil.Case{Name: "uri-final-lf", Steps: []testutil.Exchange{wire("PATCH", "/configuration/Global", "Set-CsTeamsAppPolicyConfiguration", body, 204, "")}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		_, _, err := sdk.TeamsAdminAPI.TeamsAppPolicyConfigurations.UpdateById(ctx, "Global", config.UpdateRequest{Settings: config.Settings{AppCatalogURI: policy.Set(selected)}})
		return testutil.Observation{Err: err}
	}})
}

func TestUnitConditionalExplicitEmptyFilterFailsBeforeCredentials(t *testing.T) {
	t.Parallel()
	run(t, testutil.Case{Name: "explicit-empty-filter", Want: testutil.Expected{Error: config.ErrInput}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		_, _, err := sdk.TeamsAdminAPI.TeamsAppPolicyConfigurations.ListFiltered(ctx, "")
		return testutil.Observation{Err: err}
	}})
}

func TestUnitConditionalForceAloneIsNotASetting(t *testing.T) {
	t.Parallel()
	flag := false
	run(t, testutil.Case{Name: "force-only", Want: testutil.Expected{Error: config.ErrInput}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		_, _, err := sdk.TeamsAdminAPI.TeamsAppPolicyConfigurations.UpdateById(ctx, "Global", config.UpdateRequest{Controls: policy.Controls{Force: &flag}})
		return testutil.Observation{Err: err}
	}})
}
