package teamscallingpolicy_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_calling_policy"
)

func TestUnitOwnedCRUDUsesAcceptanceResponses(t *testing.T) {
	t.Parallel()
	const initial = "SDK lab non-default initial description"
	const updated = "SDK lab non-default updated description"
	const base = "/Skype.Policy/configurations/TeamsCallingPolicy"
	const tagged = base + "/configuration/Tag%3Afixture-policy"
	create := readResponseFixture(t, "create_201.body")
	before := readResponseFixture(t, "create_readback.json")
	patch := readResponseFixture(t, "update_204.body")
	after := readResponseFixture(t, "update_readback.json")
	list := readResponseFixture(t, "owned_list.json")
	deleted := readResponseFixture(t, "delete_204.body")
	missing := readResponseFixture(t, "get_deleted_404.json")
	steps := []testutil.Exchange{
		compiledWire("POST", base, "New-CsTeamsCallingPolicy", json.RawMessage(`{"Identity":"fixture-policy","Description":"`+initial+`","AllowPrivateCalling":false}`), 201, string(create)),
		compiledWire("GET", base+"/configuration/fixture-policy", "Get-CsTeamsCallingPolicy", nil, 200, string(before)),
		compiledWire("GET", tagged, "Set-CsTeamsCallingPolicy", nil, 200, string(before)),
		compiledWire("PATCH", tagged, "Set-CsTeamsCallingPolicy", json.RawMessage(`{"Identity":"Tag:fixture-policy","Description":"`+updated+`"}`), 204, string(patch)),
		compiledWire("GET", tagged, "Get-CsTeamsCallingPolicy", nil, 200, string(after)),
		compiledWire("GET", base, "Get-CsTeamsCallingPolicy", nil, 200, string(list)),
		compiledWire("DELETE", tagged, "Remove-CsTeamsCallingPolicy", json.RawMessage(`{"Identity":"Tag:fixture-policy"}`), 204, string(deleted)),
		compiledWire("GET", tagged, "Get-CsTeamsCallingPolicy", nil, 404, string(missing)),
	}
	for i := range steps {
		steps[i].Reply.Headers.Set("Content-Type", "application/json")
	}
	var envelope struct {
		Code      string `json:"code"`
		ErrorCode int    `json:"errorCode"`
	}
	if json.Unmarshal(missing, &envelope) != nil {
		t.Fatal("invalid error fixture")
	}
	run(t, testutil.Case{Name: "owned-crud", Steps: steps,
		Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			s := sdk.TeamsAdminAPI.TeamsCallingPolicies
			_, response, err := s.CreateByIdentity(ctx, "fixture-policy", resource.CreateRequest{Settings: resource.Settings{Description: policy.Set(initial), AllowPrivateCalling: policy.Set(false)}})
			if err != nil || response == nil || response.StatusCode() != 201 {
				t.Fatal("create request or acceptance changed")
			}
			value, response, err := s.GetByIdentity(ctx, "fixture-policy")
			if err != nil || response == nil || response.StatusCode() != 200 || value == nil || value.Identity == nil || !strings.EqualFold(*value.Identity, "Tag:fixture-policy") || value.Description == nil || *value.Description != initial || value.AllowPrivateCalling == nil || *value.AllowPrivateCalling {
				t.Fatal("actual create response was decoded incorrectly")
			}
			changed, response, err := s.UpdateByIdentity(ctx, "Tag:fixture-policy", resource.UpdateRequest{Settings: resource.Settings{Description: policy.Set(updated)}})
			if err != nil || response == nil || response.StatusCode() != 204 || changed == nil || !changed.HTTPAccepted || changed.Before == nil || changed.Before.Description == nil || *changed.Before.Description != initial || !changed.PatchInvoked {
				t.Fatal("sparse update lost preparation or HTTP acceptance")
			}
			value, response, err = s.GetByIdentity(ctx, "Tag:fixture-policy")
			if err != nil || response == nil || response.StatusCode() != 200 || value == nil || value.Description == nil || *value.Description != updated || value.AllowPrivateCalling == nil || *value.AllowPrivateCalling || value.RawFields["ConfigMetadata"] == nil {
				t.Fatal("actual update response lost the changed or omitted setting")
			}
			values, response, err := s.List(ctx)
			if err != nil || response == nil || response.StatusCode() != 200 {
				t.Fatal("actual owned list response was not decoded")
			}
			found := 0
			for _, item := range values {
				if item != nil && item.Identity != nil && *item.Identity == "Tag:fixture-policy" {
					found++
				}
			}
			if found != 1 {
				t.Fatal("owned policy missing or duplicated")
			}
			_, deleted, err := s.DeleteByIdentity(ctx, "Tag:fixture-policy", policy.Controls{})
			if err != nil || deleted.StatusCode() != 204 {
				t.Fatal("actual delete response changed")
			}
			_, response, err = s.GetByIdentity(ctx, "Tag:fixture-policy")
			var api *client.APIError
			if !errors.As(err, &api) || api.StatusCode != 404 {
				t.Fatal("actual absence response lost its typed error")
			}
			return testutil.Observation{Response: response, Err: err}
		}, Want: testutil.Expected{Status: 404, Body: missing, APIError: &client.APIError{Backend: client.TeamsAdmin, StatusCode: 404, Codes: []string{envelope.Code}, ServiceErrorCodes: []int{envelope.ErrorCode}}}})
}

// The native grant acknowledged with an empty 204 in tenant run 47390264388
// (defdc95). Persistence is established by PolicyAssignments reads, never by
// fabricating a Policy from this receipt.
func TestUnitGroupGrantUsesAcceptanceReceipt(t *testing.T) {
	t.Parallel()
	const group = "00000000-0000-4000-8000-000000000020"
	raw := readResponseFixture(t, "assign_group_204.body")
	run(t, testutil.Case{
		Name:  "native-group-grant-receipt",
		Steps: []testutil.Exchange{compiledWire("POST", "/Skype.Policy/groupPolicyAssignments/"+group+"/policyTypes/TeamsCallingPolicy", "Grant-CsTeamsCallingPolicy", json.RawMessage(`{"policyName":"fixture-policy-a","priority":1}`), 204, string(raw))},
		Want:  testutil.Expected{Status: 204, Body: raw},
		Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			name := "fixture-policy-a"
			value, response, err := sdk.TeamsAdminAPI.TeamsCallingPolicies.AssignGroup(ctx, group, &name, 1)
			if err == nil && (value != nil || response == nil || response.StatusCode() != 204) {
				t.Error("empty native group grant receipt fabricated a policy or lost status")
			}
			return testutil.Observation{Response: response, Err: err}
		},
	})
}
