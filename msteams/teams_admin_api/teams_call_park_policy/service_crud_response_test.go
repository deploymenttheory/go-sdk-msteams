package teamscallparkpolicy_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_call_park_policy"
)

func TestUnitOwnedCRUDUsesAcceptanceResponses(t *testing.T) {
	t.Parallel()
	const initial = "SDK lab non-default initial description"
	const updated = "SDK lab non-default updated description"
	const base = "/Skype.Policy/configurations/TeamsCallParkPolicy"
	const tagged = base + "/configuration/Tag:fixture-policy"
	create := readResponseFixture(t, "create_201.body")
	before := readResponseFixture(t, "create_readback.json")
	patch := readResponseFixture(t, "update_204.body")
	after := readResponseFixture(t, "update_readback.json")
	list := readResponseFixture(t, "owned_list.json")
	deleted := readResponseFixture(t, "delete_204.body")
	missing := readResponseFixture(t, "get_deleted_404.json")
	steps := []testutil.Exchange{
		discovery(t),
		wire("POST", base, "New-CsTeamsCallParkPolicy", json.RawMessage(`{"Identity":"fixture-policy","Description":"`+initial+`","AllowCallPark":true,"ParkTimeoutSeconds":180}`), 201, string(create)),
		wire("GET", base+"/configuration/fixture-policy", "Get-CsTeamsCallParkPolicy", nil, 200, string(before)),
		wire("PUT", tagged, "Set-CsTeamsCallParkPolicy", json.RawMessage(`{"Identity":"Tag:fixture-policy","Description":"`+updated+`"}`), 204, string(patch)),
		wire("GET", tagged, "Get-CsTeamsCallParkPolicy", nil, 200, string(after)),
		wire("GET", base, "Get-CsTeamsCallParkPolicy", nil, 200, string(list)),
		wire("DELETE", tagged, "Remove-CsTeamsCallParkPolicy", nil, 204, string(deleted)),
		wire("GET", tagged, "Get-CsTeamsCallParkPolicy", nil, 404, string(missing)),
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
			s := sdk.TeamsAdminAPI.TeamsCallParkPolicies
			response, err := s.CreateByIdentity(ctx, "fixture-policy", resource.Settings{Description: new(initial), AllowCallPark: new(true), ParkTimeoutSeconds: new(int64(180))})
			if err != nil || response == nil || response.StatusCode() != 201 {
				t.Fatal("create request or acceptance changed")
			}
			value, response, err := s.GetByIdentity(ctx, "fixture-policy")
			if err != nil || response == nil || response.StatusCode() != 200 || value == nil || value.Identity != "Tag:fixture-policy" || value.Description == nil || *value.Description != initial || value.AllowCallPark == nil || !*value.AllowCallPark || value.ParkTimeoutSeconds == nil || *value.ParkTimeoutSeconds != 180 {
				t.Fatal("actual create response was decoded incorrectly")
			}
			response, err = s.UpdateByIdentity(ctx, "Tag:fixture-policy", resource.UpdateRequest{Description: new(updated)})
			if err != nil || response == nil || response.StatusCode() != 204 {
				t.Fatal("sparse update lost its HTTP acceptance")
			}
			value, response, err = s.GetByIdentity(ctx, "Tag:fixture-policy")
			if err != nil || response == nil || response.StatusCode() != 200 || value == nil || value.Description == nil || *value.Description != updated || value.AllowCallPark == nil || !*value.AllowCallPark || value.ParkTimeoutSeconds == nil || *value.ParkTimeoutSeconds != 180 || value.RawFields["ConfigMetadata"] == nil {
				t.Fatal("actual update response lost the changed or omitted setting")
			}
			values, response, err := s.List(ctx)
			if err != nil || response == nil || response.StatusCode() != 200 {
				t.Fatal("actual owned list response was not decoded")
			}
			found := 0
			for _, item := range values {
				if item.Identity == "Tag:fixture-policy" {
					found++
				}
			}
			if found != 1 {
				t.Fatal("owned policy missing or duplicated")
			}
			deleted, err := s.DeleteByIdentity(ctx, "Tag:fixture-policy")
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

// Tenant run 47408466274 at f11d925 returned an empty native204, which is a
// successful receipt distinct from asynchronous202 Accepted=true.
func TestUnitGroupGrantUsesAcceptanceReceipt(t *testing.T) {
	t.Parallel()
	const group = "00000000-0000-4000-8000-000000000020"
	raw := readResponseFixture(t, "assign_group_204.body")
	run(t, testutil.Case{Name: "native-group-actual-receipt", Steps: []testutil.Exchange{
		discovery(t), wire("POST", "/Skype.Policy/groupPolicyAssignments/"+group+"/policyTypes/TeamsCallParkPolicy", "Grant-CsTeamsCallParkPolicy", json.RawMessage(`{"policyName":"fixture-policy-a","priority":1}`), 204, string(raw)),
	}, Want: testutil.Expected{Status: 204, Body: raw}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		rank := int32(1)
		value, response, err := sdk.TeamsAdminAPI.TeamsCallParkPolicies.AssignToGroup(ctx, group, "fixture-policy-a", &rank)
		if err == nil && (value == nil || value.Accepted || value.OperationID != "" || value.RawJSON != nil || response == nil || response.StatusCode() != 204) {
			t.Error("native204 receipt invented asynchronous acceptance or operation data")
		}
		return testutil.Observation{Response: response, Err: err}
	}})
}
