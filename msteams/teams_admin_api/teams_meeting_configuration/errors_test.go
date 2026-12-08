package teamsmeetingconfiguration_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_meeting_configuration"
)

// The common PolicyRP authorization envelope is from a real privacy request.
// Replaying it here verifies error propagation; it is not a live denial claim
// for this configuration or a fabricated successful service response.
func TestUnitAuthorizationFailureRetainsRealEnvelopeWithoutReplay(t *testing.T) {
	t.Parallel()
	raw, e := os.ReadFile("../privacy_configuration/testdata/get_global_403.json")
	if e != nil {
		t.Fatal(e)
	}
	var envelope struct {
		Code      string `json:"code"`
		ErrorCode int    `json:"errorCode"`
	}
	if json.Unmarshal(raw, &envelope) != nil {
		t.Fatal("invalid actual error fixture")
	}
	var codes []string
	if envelope.Code != "" {
		codes = []string{envelope.Code}
	}
	c := testutil.Case{Name: "denied", Steps: []testutil.Exchange{compiledWire("PATCH", selected, set, json.RawMessage(`{"Identity":"Global","CustomFooterText":null}`), 403, string(raw))}, Want: testutil.Expected{APIError: &client.APIError{Backend: client.TeamsAdmin, StatusCode: 403, Codes: codes, ServiceErrorCodes: []int{envelope.ErrorCode}}}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		_, r, e := sdk.TeamsAdminAPI.TeamsMeetingConfigurations.UpdateById(ctx, "Global", resource.UpdateRequest{Settings: resource.Settings{ScalarSettings: resource.ScalarSettings{CustomFooterText: policy.Null[string]()}}})
		return testutil.Observation{Response: r, Err: e}
	}}
	run(t, c)
}

// Deliberately malformed replies (not service fixtures) fail decoding, and a
// malformed PATCH response retains the received HTTP response.
func TestUnitMalformedResponsesFailDecoding(t *testing.T) {
	t.Parallel()
	for _, reply := range []string{`{`, `[]`, `{"PublishedEntraAuthenticationContexts":{}}`, `{"ClientVideoPort":"x"}`} {
		run(t, testutil.Case{Name: "malformed-get", Steps: []testutil.Exchange{compiledWire("GET", selected, get, nil, 200, reply)}, Want: testutil.Expected{Error: client.ErrDecode}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			_, r, e := sdk.TeamsAdminAPI.TeamsMeetingConfigurations.GetById(ctx, "Global")
			return testutil.Observation{Response: r, Err: e}
		}})
		run(t, testutil.Case{Name: "malformed-update", Steps: []testutil.Exchange{compiledWire("PATCH", selected, set, json.RawMessage(`{"Identity":"Global","EnableQoS":true}`), 200, reply)}, Want: testutil.Expected{Error: client.ErrDecode}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			v, r, e := sdk.TeamsAdminAPI.TeamsMeetingConfigurations.UpdateById(ctx, "Global", resource.UpdateRequest{Settings: resource.Settings{ScalarSettings: resource.ScalarSettings{EnableQoS: policy.Set(true)}}})
			if v != nil || r == nil || r.StatusCode() != 200 {
				t.Fatal("malformed update response fabricated a resource or lost its response")
			}
			return testutil.Observation{Response: r, Err: e}
		}})
	}
	run(t, testutil.Case{Name: "malformed-list", Steps: []testutil.Exchange{compiledWire("GET", collection, get, nil, 200, `{}`)}, Want: testutil.Expected{Error: client.ErrDecode}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		_, r, e := sdk.TeamsAdminAPI.TeamsMeetingConfigurations.List(ctx)
		return testutil.Observation{Response: r, Err: e}
	}})
}
