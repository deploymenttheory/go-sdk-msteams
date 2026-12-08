package onlinevoicemailpolicy_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/online_voicemail_policy"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

func TestUnitVoicemailGroupSuccessNullableRanksAndOptionalOperation(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("testdata/group_assignment_success_synthetic.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			Name        string          `json:"name"`
			Status      int             `json:"status"`
			Body        json.RawMessage `json:"body"`
			Reply       json.RawMessage `json:"reply"`
			Operation   json.RawMessage `json:"operation"`
			Rank        *int32          `json:"rank"`
			Policy      string          `json:"policy"`
			Binding     bool            `json:"binding"`
			DecodeError bool            `json:"decode_error"`
		} `json:"cases"`
	}
	if json.Unmarshal(raw, &fixture) != nil || len(fixture.Cases) != 7 {
		t.Fatal("invalid authored group response fixtures")
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			reply := tc.Reply
			if bytes.Equal(reply, []byte("null")) {
				reply = nil
			}
			steps := []testutil.Exchange{discovery(t), generatedWire("POST", origin+"/Skype.Policy/groupPolicyAssignments/fixture%2Fgroup/policyTypes/OnlineVoicemailPolicy", "Grant-CsOnlineVoicemailPolicy", tc.Body, tc.Status, string(reply))}
			if tc.Operation != nil {
				steps = append(steps, generatedWire("GET", origin+"/Skype.Policy/assignments/operations/fixture%2Foperation", "Get-CsBatchPolicyAssignmentOperation", nil, 200, string(tc.Operation)))
			}
			want := testutil.Expected{}
			if tc.DecodeError {
				want.Error = client.ErrDecode
			}
			run(t, testutil.Case{Name: tc.Name, Steps: steps, Want: want, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				name := policy.Set("Fixture")
				switch tc.Policy {
				case "null":
					name = policy.Null[string]()
				case "empty":
					name = policy.Set("")
				}
				var rank int32
				if tc.Rank != nil {
					rank = *tc.Rank
				}
				input := resource.Assignment{PolicyName: name, Group: &resource.GroupAssignment{ID: "fixture/group", Priority: tc.Rank}}
				service := sdk.TeamsAdminAPI.OnlineVoicemailPolicies
				var result *resource.AssignmentResult
				var responseObservation testutil.Observation
				if tc.Binding {
					if input.PolicyName.IsNull() {
						input.PolicyName = policy.Set("")
					}
					if input.Group.Priority != nil && *input.Group.Priority == 0 {
						input.Group.Priority = nil
					}
					v, r, e := service.Assign(ctx, input)
					result = v
					responseObservation = testutil.Observation{Response: r, Err: e}
				} else {
					v, r, e := service.AssignGroup(ctx, input.Group.ID, name, input.Group.Priority)
					result = v
					responseObservation = testutil.Observation{Response: r, Err: e}
				}
				if responseObservation.Response == nil || responseObservation.Response.StatusCode() != tc.Status || (result != nil) != (tc.Status == 202 && !tc.DecodeError) {
					t.Fatal("HTTP receipt or acceptance lost")
				}
				if tc.Rank != nil && *tc.Rank != rank {
					t.Fatal("caller rank changed during binding")
				}
				if tc.DecodeError {
					if !errors.Is(responseObservation.Err, client.ErrDecode) || result != nil {
						t.Fatal("malformed accepted receipt lost partial result or original error")
					}
					return responseObservation
				}
				if responseObservation.Err != nil {
					return responseObservation
				}
				if tc.Status == 204 {
					return responseObservation
				}
				var expected map[string]json.RawMessage
				if len(reply) > 0 && json.Unmarshal(reply, &expected) != nil {
					t.Fatal("invalid fixture reply")
				}
				var operationID *string
				if value, ok := expected["OperationId"]; ok && json.Unmarshal(value, &operationID) != nil {
					t.Fatal("invalid fixture operation ID")
				}
				if (result.OperationID == nil) != (operationID == nil) || operationID != nil && *operationID != *result.OperationID {
					t.Fatal("missing/null/empty operation ID changed")
				}
				if result.OperationID != nil && *result.OperationID != "" {
					status, response, err := service.GetAssignmentOperation(ctx, *result.OperationID)
					responseObservation = testutil.Observation{Response: response, Err: err}
					if err != nil {
						return testutil.Observation{Response: response, Err: err}
					}
					if status == nil || status.OperationID == nil || *status.OperationID != *result.OperationID || status.OverallStatus == nil || *status.OverallStatus != "Future" || status.CompletedCount != nil || status.ErrorCount == nil || *status.ErrorCount != 0 || string(status.RawFields["Future"]) != "false" {
						t.Fatal("open operation status, null/zero counts or unknown Boolean lost")
					}
				} else if tc.Operation != nil {
					t.Fatal("operation read fixture has no actual returned ID")
				}
				return responseObservation
			}})
		})
	}
}
