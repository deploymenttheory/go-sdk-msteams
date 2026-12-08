package teamsmessagingconfiguration_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_messaging_configuration"
)

const collection = "/Skype.Policy/configurations/TeamsMessagingConfiguration"
const selected = collection + "/configuration/Global"
const get = "Get-CsTeamsMessagingConfiguration"
const set = "Set-CsTeamsMessagingConfiguration"

func TestUnitReadAndFiltersUseAcceptanceResponses(t *testing.T) {
	t.Parallel()
	raw := readResponseFixture(t, "get_global.json")
	run(t, testutil.Case{Name: "read", Steps: []testutil.Exchange{compiledWire("GET", selected, get, nil, 200, string(raw))}, Want: testutil.Expected{JSON: raw}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		v, r, e := sdk.TeamsAdminAPI.TeamsMessagingConfigurations.GetById(ctx, "Global")
		return testutil.Observation{Value: v, Response: r, Err: e}
	}})
	list := readResponseFixture(t, "list.json")
	for _, tc := range []struct {
		name, pattern string
		count         int
	}{{"all", "*", 1}, {"identity", "Glo?al", 1}, {"case", "[gG]lobal", 1}, {"missing", "missing", 0}} {
		t.Run(tc.name, func(t *testing.T) {
			run(t, testutil.Case{Name: tc.name, Steps: []testutil.Exchange{compiledWire("GET", collection, get, nil, 200, string(list))}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				v, r, e := sdk.TeamsAdminAPI.TeamsMessagingConfigurations.ListFiltered(ctx, tc.pattern)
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
	run(t, testutil.Case{Name: "nullable", Steps: []testutil.Exchange{compiledWire("PATCH", selected, set, json.RawMessage(`{"Identity":"Global","CustomEmojis":null,"MessagingNotes":"","Storyline":0,"Force":"False"}`), 204, string(readResponseFixture(t, "update_204.body")))}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		_, r, e := sdk.TeamsAdminAPI.TeamsMessagingConfigurations.UpdateById(ctx, "Global", resource.UpdateRequest{Settings: resource.Settings{ScalarSettings: resource.ScalarSettings{CustomEmojis: policy.Null[bool](), MessagingNotes: policy.Set(""), Storyline: policy.Set(resource.StorylineDisabled)}}, Controls: policy.Controls{Force: new(false)}})
		return testutil.Observation{Response: r, Err: e}
	}})
}

func TestUnitValidationAndCancellationMakeNoRequests(t *testing.T) {
	t.Parallel()
	run(t, testutil.Case{Name: "local", Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		s := sdk.TeamsAdminAPI.TeamsMessagingConfigurations
		for _, id := range []string{"", " ", "scope/", "/missing", ".", "..", "bad\\id", "bad\nidentity"} {
			if _, _, e := s.GetById(ctx, id); !errors.Is(e, resource.ErrInput) {
				t.Fatal("invalid identity reached transport")
			}
		}
		if _, _, e := s.UpdateById(ctx, "Global", resource.UpdateRequest{}); !errors.Is(e, resource.ErrInput) {
			t.Fatal("unbound update accepted")
		}
		for _, pattern := range []string{"", "[bad"} {
			if _, _, e := s.ListFiltered(ctx, pattern); !errors.Is(e, resource.ErrInput) {
				t.Fatal("invalid filter reached transport")
			}
		}
		canceled, stop := context.WithCancel(ctx)
		stop()
		if _, _, e := s.UpdateById(canceled, "Global", resource.UpdateRequest{}); !errors.Is(e, context.Canceled) {
			t.Fatal("cancellation lost")
		}
		for _, empty := range []*resource.Service{nil, {}, resource.NewService(nil)} {
			if _, _, e := empty.List(ctx); !errors.Is(e, client.ErrClosed) {
				t.Fatal("uninitialized service accepted")
			}
		}
		return testutil.Observation{}
	}})
}
