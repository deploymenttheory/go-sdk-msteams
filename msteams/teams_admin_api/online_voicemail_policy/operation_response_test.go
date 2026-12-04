package onlinevoicemailpolicy_test

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
)

// Authored decoder vectors exercise actual HTTP200 success decoding through the
// public generated route. They are not tenant operation-state captures.
func TestUnitAssignmentOperationSuccessDecodingRetainsReceiptAndOpenFields(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("testdata/operation_decode_vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var vectors struct {
		Cases []struct {
			Name        string          `json:"name"`
			Response    json.RawMessage `json:"response"`
			DecodeError bool            `json:"decode_error"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &vectors); err != nil {
		t.Fatal(err)
	}
	for _, vector := range vectors.Cases {
		t.Run(vector.Name, func(t *testing.T) {
			want := testutil.Expected{Status: 200, Body: vector.Response}
			if vector.DecodeError {
				want.Error = client.ErrDecode
			}
			run(t, testutil.Case{Name: vector.Name, Want: want, Steps: []testutil.Exchange{
				discovery(t),
				generatedWire("GET", origin+"/Skype.Policy/assignments/operations/fixture%2Foperation", "Get-CsBatchPolicyAssignmentOperation", nil, 200, string(vector.Response)),
			}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				value, response, err := sdk.TeamsAdminAPI.OnlineVoicemailPolicies.GetAssignmentOperation(ctx, "fixture/operation")
				if response == nil || response.StatusCode() != 200 {
					t.Fatal("operation decoder lost the actual HTTP200 receipt")
				}
				if vector.DecodeError {
					if value != nil {
						t.Error("invalid operation success fabricated a snapshot")
					}
					return testutil.Observation{Response: response, Err: err}
				}
				if err != nil || value == nil {
					if value == nil && err == nil {
						t.Error("valid operation object decoded to a nil snapshot")
					}
					return testutil.Observation{Response: response, Err: err}
				}
				var fields map[string]json.RawMessage
				if json.Unmarshal(vector.Response, &fields) != nil || !reflect.DeepEqual(fields, value.RawFields) {
					t.Error("operation object lost raw field presence or future fields")
				}
				var status *string
				if rawStatus, present := fields["overallStatus"]; present && json.Unmarshal(rawStatus, &status) != nil {
					t.Fatal("invalid authored status vector")
				}
				if !reflect.DeepEqual(status, value.OverallStatus) {
					t.Error("operation status was restricted or changed")
				}
				for name, actual := range map[string]*int32{"completedCount": value.CompletedCount, "errorCount": value.ErrorCount, "inProgressCount": value.InProgressCount, "notStartedCount": value.NotStartedCount} {
					var expected *int32
					if count, present := fields[name]; present && json.Unmarshal(count, &expected) != nil {
						t.Fatal("invalid authored count vector")
					}
					if !reflect.DeepEqual(actual, expected) {
						t.Error("optional operation count changed")
					}
				}
				encoded, marshalErr := json.Marshal(value)
				var original, roundTrip any
				if marshalErr != nil || json.Unmarshal(vector.Response, &original) != nil || json.Unmarshal(encoded, &roundTrip) != nil || !reflect.DeepEqual(original, roundTrip) {
					t.Error("operation JSON round trip lost optional or future fields")
				}
				return testutil.Observation{Response: response, Err: err}
			}})
		})
	}
}
