package teamstenantabuseconfiguration_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_tenant_abuse_configuration"
)

// Authored from the pinned Core nullable scalar/list DTO, not a tenant capture.
const authoredRead = `{"Identity":"Global","LowSeatLimit":18446744073709551615,"TrialTenantValidation":null,"SkipValidation":"","CreateThreadThresholdPerSeat":0,"AddMemberThresholdPerSeat":null,"SendMessageThresholdPerSeat":9007199254740993,"CreateThreadThresholdForTrialTenants":1,"AddMemberThresholdForTrialTenants":2,"SendMessageThresholdForTrialTenants":3,"BlockedTenants":["entry",null,"entry",null],"Future":false}`

const getCommand = "Get-CsTeamsTenantAbuseConfiguration"
const collection = "/Skype.Policy/configurations/TeamsTenantAbuseConfiguration"
const selected = collection + "/configuration/Global"

func assertAuthoredRead(t *testing.T, value *resource.Configuration) {
	t.Helper()
	if value == nil || value.Identity == nil || *value.Identity != "Global" || value.LowSeatLimit == nil || *value.LowSeatLimit != ^uint64(0) || value.TrialTenantValidation != nil || value.SkipValidation == nil || *value.SkipValidation != "" || value.CreateThreadThresholdPerSeat == nil || *value.CreateThreadThresholdPerSeat != 0 || value.AddMemberThresholdPerSeat != nil || value.SendMessageThresholdPerSeat == nil || *value.SendMessageThresholdPerSeat != 9007199254740993 || value.CreateThreadThresholdForTrialTenants == nil || *value.CreateThreadThresholdForTrialTenants != 1 || value.AddMemberThresholdForTrialTenants == nil || *value.AddMemberThresholdForTrialTenants != 2 || value.SendMessageThresholdForTrialTenants == nil || *value.SendMessageThresholdForTrialTenants != 3 || !reflect.DeepEqual(value.BlockedTenants, []*string{new("entry"), nil, new("entry"), nil}) || string(value.RawFields["Future"]) != "false" || string(value.RawJSON) != authoredRead {
		t.Fatal("authored read lost typed width, zero/null/empty, nullable entries or raw fields")
	}
}

func TestUnitTenantAbuseAuthoredTypedReadListAndLiteralFilter(t *testing.T) {
	t.Parallel()
	run(t, testutil.Case{Name: "typed-read", Steps: []testutil.Exchange{compiledWire("GET", selected, getCommand, nil, 200, authoredRead)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		value, response, err := sdk.TeamsAdminAPI.TeamsTenantAbuseConfigurations.GetById(ctx, "Global")
		if err == nil {
			assertAuthoredRead(t, value)
		}
		return testutil.Observation{Response: response, Err: err}
	}})
	run(t, testutil.Case{Name: "typed-collection", Steps: []testutil.Exchange{compiledWire("GET", collection, getCommand, nil, 200, "["+authoredRead+"]")}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		values, response, err := sdk.TeamsAdminAPI.TeamsTenantAbuseConfigurations.List(ctx)
		if err == nil && len(values) != 1 {
			t.Fatal("typed Global-only collection changed")
		}
		if err == nil {
			assertAuthoredRead(t, values[0])
		}
		return testutil.Observation{Response: response, Err: err}
	}})
	for _, pattern := range []string{"Glo?al", " "} {
		run(t, testutil.Case{Name: "literal-filter", Steps: []testutil.Exchange{compiledWire("GET", collection, getCommand, nil, 200, "["+authoredRead+"]")}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			values, response, err := sdk.TeamsAdminAPI.TeamsTenantAbuseConfigurations.ListFiltered(ctx, pattern)
			if err == nil && (pattern == " " && len(values) != 0 || pattern != " " && len(values) != 1) {
				t.Fatal("literal whitespace or wildcard selection changed")
			}
			if err == nil && len(values) != 0 {
				assertAuthoredRead(t, values[0])
			}
			return testutil.Observation{Response: response, Err: err}
		}})
	}
}
