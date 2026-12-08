package teamsmessagingpolicy_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_messaging_policy"
)

func TestUnitUpdateSendsOneSparsePatchWithCallerIdentity(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ identity, route string }{
		{"fixture-policy", "fixture-policy"},
		{"Tag:fixture-policy", "Tag%3Afixture-policy"},
		{"Global", "Global"},
		{"scope/fixture/policy", "scope/fixture%2Fpolicy"},
	} {
		t.Run(tc.identity, func(t *testing.T) {
			// Exact body comparison rejects omitted settings becoming null or false,
			// and the single expected exchange rejects hidden GETs or write replay.
			body := json.RawMessage(`{"Identity":"` + tc.identity + `","AllowGiphy":false,"Description":null,"Force":"False"}`)
			run(t, testutil.Case{Name: "single-sparse-patch", Steps: []testutil.Exchange{
				compiledWire("PATCH", "/Skype.Policy/configurations/TeamsMessagingPolicy/configuration/"+tc.route, "Set-CsTeamsMessagingPolicy", body, 204, ""),
			}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				value, response, err := sdk.TeamsAdminAPI.TeamsMessagingPolicies.UpdateById(ctx, tc.identity, resource.UpdateRequest{
					Settings: resource.Settings{AllowGiphy: policy.Set(false), Description: policy.Null[string]()},
					Controls: policy.Controls{Force: new(false)},
				})
				if value != nil {
					t.Fatal("empty PATCH response must not fabricate a policy")
				}
				return testutil.Observation{Response: response, Err: err}
			}})
		})
	}
}

func TestUnitUpdateReturnsTheResourceAndPreservesFailureResponses(t *testing.T) {
	t.Parallel()
	// Reuse the persisted policy fixture to exercise typed body decoding. This
	// synthetic PATCH reply does not claim that the tenant returns a 200 body.
	updated := readResponseFixture(t, "update_readback.json")
	for _, tc := range []struct {
		name   string
		status int
		body   []byte
		want   testutil.Expected
	}{
		{"resource", 200, updated, testutil.Expected{JSON: updated}},
		{"empty", 204, []byte{}, testutil.Expected{JSON: json.RawMessage("null")}},
		{"decode-error", 200, []byte(`{"AllowGiphy":"invalid"}`), testutil.Expected{JSON: json.RawMessage("null"), Error: client.ErrDecode}},
		{"forbidden", 403, []byte(`{"code":"Forbidden"}`), testutil.Expected{JSON: json.RawMessage("null"), Error: auth.ErrForbidden}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			step := compiledWire("PATCH", "/Skype.Policy/configurations/TeamsMessagingPolicy/configuration/Tag%3Afixture-policy", "Set-CsTeamsMessagingPolicy", json.RawMessage(`{"Identity":"Tag:fixture-policy","AllowGiphy":false}`), tc.status, string(tc.body))
			step.Reply.Headers.Set("Content-Type", "application/json")
			step.Reply.Headers.Set("X-Ms-Request-Id", "fixture-update")
			tc.want.Body = tc.body
			tc.want.Headers = http.Header{"X-Ms-Request-Id": {"fixture-update"}}
			run(t, testutil.Case{Name: tc.name, Steps: []testutil.Exchange{step}, Want: tc.want,
				Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
					value, response, err := sdk.TeamsAdminAPI.TeamsMessagingPolicies.UpdateById(ctx, "Tag:fixture-policy", resource.UpdateRequest{Settings: resource.Settings{AllowGiphy: policy.Set(false)}})
					if tc.name == "resource" && (value == nil || value.Identity == nil || *value.Identity != "Tag:fixture-policy" || value.AllowGiphy == nil || *value.AllowGiphy) {
						t.Fatal("PATCH response did not return the typed policy")
					}
					return testutil.Observation{Value: value, Response: response, Err: err}
				}})
		})
	}
}
