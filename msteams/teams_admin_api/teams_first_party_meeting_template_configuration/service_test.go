package teamsfirstpartymeetingtemplateconfiguration_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_first_party_meeting_template_configuration"
)

const collection = "/Skype.Policy/configurations/TeamsFirstPartyMeetingTemplateConfiguration"
const selected = collection + "/configuration/Global"
const get = "Get-CsTeamsFirstPartyMeetingTemplateConfiguration"
const set = "Set-CsTeamsFirstPartyMeetingTemplateConfiguration"

func TestUnitReadAndFiltersUseAcceptanceResponses(t *testing.T) {
	t.Parallel()
	raw := readResponseFixture(t, "get_global.json")
	run(t, testutil.Case{Name: "read", Steps: []testutil.Exchange{compiledWire("GET", selected, get, nil, 200, string(raw))}, Want: testutil.Expected{JSON: raw}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		v, r, e := sdk.TeamsAdminAPI.TeamsFirstPartyMeetingTemplateConfigurations.GetById(ctx, "Global")
		if e == nil && (v == nil || v.Identity == nil || *v.Identity != "Global" || len(v.TeamsMeetingTemplates) == 0) {
			t.Fatal("typed first-party templates lost from the real response")
		}
		return testutil.Observation{Value: v, Response: r, Err: e}
	}})
	list := readResponseFixture(t, "list.json")
	run(t, testutil.Case{Name: "list", Steps: []testutil.Exchange{compiledWire("GET", collection, get, nil, 200, string(list))}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		v, r, e := sdk.TeamsAdminAPI.TeamsFirstPartyMeetingTemplateConfigurations.List(ctx)
		if e == nil && (len(v) != 1 || v[0] == nil || v[0].Identity == nil || *v[0].Identity != "Global") {
			t.Fatal("bare collection selection differs")
		}
		return testutil.Observation{Response: r, Err: e}
	}})
	for _, tc := range []struct {
		name, pattern string
		count         int
	}{{"all", "*", 1}, {"identity", "Glo?al", 1}, {"case", "[gG]lobal", 1}, {"tag", "Glob*", 1}, {"missing", "missing", 0}} {
		t.Run(tc.name, func(t *testing.T) {
			run(t, testutil.Case{Name: tc.name, Steps: []testutil.Exchange{compiledWire("GET", collection, get, nil, 200, string(list))}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				v, r, e := sdk.TeamsAdminAPI.TeamsFirstPartyMeetingTemplateConfigurations.ListFiltered(ctx, tc.pattern)
				if e == nil && len(v) != tc.count {
					t.Fatal("local filter selection differs")
				}
				return testutil.Observation{Response: r, Err: e}
			}})
		})
	}
}

func TestUnitNullableSettingsAndControlsStayBound(t *testing.T) {
	t.Parallel()
	run(t, testutil.Case{Name: "nullable", Steps: []testutil.Exchange{compiledWire("PATCH", selected, set, json.RawMessage(`{"Identity":"Global","Description":null,"Force":"False"}`), 204, string(readResponseFixture(t, "update_204.body")))}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		_, r, e := sdk.TeamsAdminAPI.TeamsFirstPartyMeetingTemplateConfigurations.UpdateById(ctx, "Global", resource.UpdateRequest{Settings: resource.Settings{ScalarSettings: resource.ScalarSettings{Description: policy.Null[string]()}}, Controls: policy.Controls{Force: new(false)}})
		return testutil.Observation{Response: r, Err: e}
	}})
	run(t, testutil.Case{Name: "patch-templates", Steps: []testutil.Exchange{compiledWire("PATCH", selected, set, json.RawMessage(`{"Identity":"Global","TeamsMeetingTemplates":[],"Force":"True"}`), 204, string(readResponseFixture(t, "update_204.body")))}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		_, r, e := sdk.TeamsAdminAPI.TeamsFirstPartyMeetingTemplateConfigurations.UpdateById(ctx, "Global", resource.UpdateRequest{Settings: resource.Settings{TeamsMeetingTemplates: policy.Set[[]*resource.Template](nil)}, Controls: policy.Controls{Force: new(true)}})
		return testutil.Observation{Response: r, Err: e}
	}})
}
