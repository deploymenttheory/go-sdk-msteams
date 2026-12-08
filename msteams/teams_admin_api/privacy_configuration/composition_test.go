package privacyconfiguration_test

import (
	"context"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/privacy_configuration"
)

func TestUnitPrivacyRejectedFilterRequests(t *testing.T) {
	t.Parallel()
	// This retained fixture does not supply a successful list. These controlled
	// errors prove request construction only, not current live capability.
	for _, pattern := range []string{"*", "Global", "Fixture*"} {
		result, err := testutil.Run(t.Context(), testutil.Case{
			Name:  "request-only-filter",
			Steps: responseFixtureSteps(t, "/Skype.Policy/configurations/PrivacyConfiguration", 400, nil),
			Want:  testutil.Expected{Status: 400, APIError: &client.APIError{Backend: client.TeamsAdmin, StatusCode: 400}},
			Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				value, response, err := sdk.TeamsAdminAPI.PrivacyConfigurations.ListFiltered(ctx, pattern)
				return testutil.Observation{Value: value, Response: response, Err: err}
			},
		})
		if err != nil || !result.Passed() {
			t.Fatalf("request-only filter differs: %v %+v", err, result.Differences())
		}
	}

}

// Primary-authored Core PrivacyConfiguration DTOs, not a retained tenant list.
// Only Global is authored; no unsupported nondefault scope is inferred.
func TestUnitPrivacyAuthoredListAndLiteralFilterResponses(t *testing.T) {
	t.Parallel()
	const body = `[{"Identity":"Global","EnablePrivacyMode":false,"AutoInitiateContacts":null,"Future":false}]`
	for _, tc := range []struct {
		name, pattern string
		list          bool
		count         int
	}{
		{name: "omitted-list", list: true, count: 1},
		{name: "all", pattern: "*", count: 1},
		{name: "case-insensitive-global", pattern: "global", count: 1},
		{name: "missing", pattern: "__sdk_missing__"},
		{name: "literal-whitespace", pattern: " "},
	} {

		run(t, testutil.Case{Name: "authored-" + tc.name, Steps: []testutil.Exchange{wire("GET", collection, "Get-CsPrivacyConfiguration", nil, 200, body)}, Want: testutil.Expected{Body: []byte(body)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			var values []*resource.Configuration
			var observed testutil.Observation
			if tc.list {
				values, observed.Response, observed.Err = sdk.TeamsAdminAPI.PrivacyConfigurations.List(ctx)
			} else {
				values, observed.Response, observed.Err = sdk.TeamsAdminAPI.PrivacyConfigurations.ListFiltered(ctx, tc.pattern)
			}
			if observed.Err == nil {
				if len(values) != tc.count {
					t.Fatal("successful list/filter did not execute its own selection")
				}
				if len(values) == 1 && (values[0] == nil || values[0].Identity == nil || *values[0].Identity != "Global" || values[0].EnablePrivacyMode == nil || *values[0].EnablePrivacyMode || string(values[0].RawFields["AutoInitiateContacts"]) != "null" || string(values[0].RawFields["Future"]) != "false") {
					t.Fatal("typed privacy list lost identity, false/null or future data")
				}
			}
			observed.Value = values
			return observed
		}})
	}
}
