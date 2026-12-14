package policyassignments_test

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy_assignments"
)

const responseGroupID = "00000000-0000-4000-8000-000000000020"
const responseGroupPath = origin + "/Skype.Policy/groupPolicyAssignments/" + responseGroupID + "/policyTypes"

// These fixtures were independently captured, rather than changing the policy
// type inside one family's response. Calling was captured in tenant run
// 47390264388 at defdc95; AppSetup in 47399711665 at 05e8693.
// Call Park was captured in 47408466274 at f11d925.
// Meeting was captured in 47426328243 at 2513e59.
// Private identifiers were sanitized by labkit.
var groupResponseFamilies = []struct{ name, prefix, policyType string }{
	{"application-access", "group_application_access_", "ApplicationAccessPolicy"},
	{"calling", "group_calling_", "TeamsCallingPolicy"},
	{"app-setup", "group_app_setup_", "TeamsAppSetupPolicy"},
	{"call-park", "group_call_park_", "TeamsCallParkPolicy"},
	{"meeting", "group_meeting_", "TeamsMeetingPolicy"},
}

func groupResponseFixture(t *testing.T, prefix, name string) []byte {
	t.Helper()
	root, err := os.OpenRoot("testdata")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	raw, err := root.ReadFile(prefix + name)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func verifyGroupRead(t *testing.T, value *resource.GroupAssignment, raw map[string]json.RawMessage) {
	t.Helper()
	if value == nil || !reflect.DeepEqual(value.RawFields, raw) {
		t.Fatal("complete actual group assignment snapshot changed")
	}
	var expected struct {
		GroupID     string `json:"groupId"`
		Priority    int32  `json:"priority"`
		PolicyType  string `json:"policyType"`
		PolicyName  string `json:"policyName"`
		CreatedBy   string `json:"createdBy"`
		CreatedTime string `json:"createdTime"`
	}
	body, err := json.Marshal(raw)
	if err != nil || json.Unmarshal(body, &expected) != nil {
		t.Fatal("invalid group response fixture")
	}
	if value.GroupID == nil || *value.GroupID != expected.GroupID || value.Priority == nil || *value.Priority != expected.Priority || value.PolicyType == nil || *value.PolicyType != expected.PolicyType || value.PolicyName == nil || *value.PolicyName != expected.PolicyName || value.CreatedBy == nil || *value.CreatedBy != expected.CreatedBy || value.CreatedTime == nil || *value.CreatedTime != expected.CreatedTime {
		t.Fatal("typed group assignment fields differ from actual response")
	}
}

func TestUnitGroupReadsUseAcceptanceResponses(t *testing.T) {
	t.Parallel()
	for _, family := range groupResponseFamilies {
		t.Run(family.name, func(t *testing.T) {
			for _, state := range []string{"created", "updated", "granted"} {
				t.Run(state, func(t *testing.T) {
					raw := groupResponseFixture(t, family.prefix, state+"_get.json")
					var expected map[string]json.RawMessage
					if json.Unmarshal(raw, &expected) != nil {
						t.Fatal("invalid actual group response")
					}
					run(t, testutil.Case{Name: state, Steps: []testutil.Exchange{discovery(t), wire("GET", responseGroupPath+"/"+family.policyType, "Get-CsGroupPolicyAssignment", nil, 200, string(raw))}, Want: testutil.Expected{Body: raw, JSON: raw}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
						value, response, err := sdk.TeamsAdminAPI.PolicyAssignments.GetGroupById(ctx, responseGroupID, family.policyType)
						if err == nil {
							verifyGroupRead(t, value, expected)
						}
						return testutil.Observation{Value: value, Response: response, Err: err}
					}})
				})
			}
		})
	}
}

func TestUnitGroupListsUseAcceptanceResponses(t *testing.T) {
	t.Parallel()
	for _, family := range groupResponseFamilies {
		t.Run(family.name, func(t *testing.T) {
			for _, state := range []string{"before", "created_list", "updated_list", "granted_list", "list_deleted", "restored_list_deleted"} {
				t.Run(state, func(t *testing.T) {
					raw := groupResponseFixture(t, family.prefix, state+".json")
					var expected []map[string]json.RawMessage
					if json.Unmarshal(raw, &expected) != nil || expected == nil {
						t.Fatal("actual group list must remain a bare array")
					}
					run(t, testutil.Case{Name: state, Steps: []testutil.Exchange{discovery(t), wire("GET", responseGroupPath, "Get-CsGroupPolicyAssignment", nil, 200, string(raw))}, Want: testutil.Expected{Body: raw, JSON: raw}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
						values, response, err := sdk.TeamsAdminAPI.PolicyAssignments.ListGroup(ctx, responseGroupID)
						if err == nil {
							if len(values) != len(expected) {
								t.Fatal("actual group list length changed")
							}
							for i, value := range values {
								verifyGroupRead(t, value, expected[i])
							}
						}
						return testutil.Observation{Value: values, Response: response, Err: err}
					}})
				})
			}
		})
	}
}

func TestUnitGroupWritesUseAcceptanceResponses(t *testing.T) {
	t.Parallel()
	for _, family := range groupResponseFamilies {
		t.Run(family.name, func(t *testing.T) {
			for _, tc := range []struct{ name, method, command, policyName string }{
				{"create", "PUT", "New-CsGroupPolicyAssignment", "fixture-policy-a"},
				{"update", "PATCH", "Set-CsGroupPolicyAssignment", "fixture-policy-b"},
				{"delete", "DELETE", "Remove-CsGroupPolicyAssignment", ""},
				{"restored_delete", "DELETE", "Remove-CsGroupPolicyAssignment", ""},
			} {
				t.Run(tc.name, func(t *testing.T) {
					raw := groupResponseFixture(t, family.prefix, tc.name+"_204.body")
					var body json.RawMessage
					if tc.policyName != "" {
						body = json.RawMessage(`{"policyName":"` + tc.policyName + `","priority":1}`)
					}
					steps := []testutil.Exchange{discovery(t), wire(tc.method, responseGroupPath+"/"+family.policyType, tc.command, body, 204, string(raw))}
					if tc.method == "PUT" {
						detail := groupResponseFixture(t, family.prefix, "created_get.json")
						steps = append(steps, wire("GET", responseGroupPath+"/"+family.policyType, "Get-CsGroupPolicyAssignment", nil, 200, string(detail)))
					}
					run(t, testutil.Case{Name: tc.name, Steps: steps, Want: testutil.Expected{Status: 204, Body: raw}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
						settings := resource.GroupSettings{PolicyName: policy.Set(tc.policyName), Priority: policy.Set(int32(1))}
						var observation testutil.Observation
						var result *resource.OperationResult
						switch tc.method {
						case "PUT":
							result, observation.Response, observation.Err = sdk.TeamsAdminAPI.PolicyAssignments.CreateGroup(ctx, responseGroupID, family.policyType, settings)
						case "PATCH":
							result, observation.Response, observation.Err = sdk.TeamsAdminAPI.PolicyAssignments.UpdateGroupById(ctx, responseGroupID, family.policyType, settings)
						case "DELETE":
							result, observation.Response, observation.Err = sdk.TeamsAdminAPI.PolicyAssignments.DeleteGroupById(ctx, responseGroupID, family.policyType)
						}
						if observation.Err == nil {
							if tc.method == "PUT" {
								if result == nil || result.OperationID != nil || result.Assignment == nil ||
									result.Assignment.PolicyName == nil || *result.Assignment.PolicyName != tc.policyName {
									t.Fatal("empty create did not return the saved assignment alongside its receipt")
								}
							} else if result != nil {
								t.Fatal("actual HTTP 204 result fabricated operation data")
							}
						}
						return observation
					}})
				})
			}
		})
	}
}

func TestUnitGroupDeletedReadsUseAcceptanceResponses(t *testing.T) {
	t.Parallel()
	for _, family := range groupResponseFamilies {
		t.Run(family.name, func(t *testing.T) {
			for _, name := range []string{"get_deleted_404", "restored_get_deleted_404"} {
				t.Run(name, func(t *testing.T) {
					raw := groupResponseFixture(t, family.prefix, name+".json")
					run(t, testutil.Case{Name: name, Steps: []testutil.Exchange{discovery(t), wire("GET", responseGroupPath+"/"+family.policyType, "Get-CsGroupPolicyAssignment", nil, 404, string(raw))}, Want: testutil.Expected{Body: raw, APIError: &client.APIError{Backend: client.TeamsAdmin, StatusCode: 404, Codes: []string{"ClientError"}, ServiceErrorCodes: []int{40404}}}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
						value, response, err := sdk.TeamsAdminAPI.PolicyAssignments.GetGroupById(ctx, responseGroupID, family.policyType)
						if value != nil {
							t.Fatal("deleted assignment fabricated a value")
						}
						return testutil.Observation{Response: response, Err: err}
					}})
				})
			}
		})
	}
}
