package policyassignments_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy_assignments"
)

func TestUnitRegionalDecodeFailurePreservesEarlierErrors(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"status", "definition", "status-list"} {
		t.Run(kind, func(t *testing.T) {
			run(t, testutil.Case{Name: "regional-errors-" + kind,
				Steps: []testutil.Exchange{
					batchWire(kind, resource.RegionNOAM, 403, ""),
					batchWire(kind, resource.RegionEMEA, 200, "invalid-json"),
				},
				Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
					var observed testutil.Observation
					input := resource.OCEContext{TenantID: oceTenant}
					switch kind {
					case "status":
						_, observed.Response, observed.Err = sdk.TeamsAdminAPI.PolicyAssignments.FindOCEBatchStatus(ctx, input, oceOperation)
					case "definition":
						_, observed.Response, observed.Err = sdk.TeamsAdminAPI.PolicyAssignments.FindOCEBatchDefinition(ctx, input, oceOperation)
					default:
						_, observed.Response, observed.Err = sdk.TeamsAdminAPI.PolicyAssignments.ListOCEBatchStatusesAllRegions(ctx, input)
					}
					if !errors.Is(observed.Err, auth.ErrForbidden) || !errors.Is(observed.Err, client.ErrDecode) {
						t.Fatal("terminal decode failure discarded an earlier regional error")
					}
					return observed
				}, Want: testutil.Expected{Status: 200, Body: []byte("invalid-json"), Error: client.ErrDecode},
			})
		})
	}
}

// Authored from the pinned OCE LROS shapes and ordered MultiTenant regions,
// not captured regional eligibility. ProcessGetBatchOperationInfo stops at
// its first200; its status/definition projection is selected at IL79/117.
// Earlier not-found replies do not prevent a later region from supplying the resource.
func TestUnitOCEAuthoredDefaultLookupKeepsEarlierFailureAndWinningRegion(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"status", "definition"} {
		t.Run(kind, func(t *testing.T) {
			reply := authoredOCEStatus

			if kind == "definition" {
				reply = authoredOCEDefinition

			}
			// Unknown body metadata must not override the actual request region.
			reply = strings.TrimSuffix(reply, "}") + `,"Region":"NOAM"}`
			run(t, testutil.Case{Name: "default-success-" + kind, Steps: []testutil.Exchange{batchWire(kind, resource.RegionNOAM, 404, ""), batchWire(kind, resource.RegionEMEA, 200, reply)}, Want: testutil.Expected{Body: []byte(reply)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				if kind == "status" {
					value, response, err := sdk.TeamsAdminAPI.PolicyAssignments.FindOCEBatchStatus(ctx, resource.OCEContext{TenantID: oceTenant}, oceOperation)
					if err != nil {
						return testutil.Observation{Response: response, Err: err}
					}
					if value == nil || value.Region != resource.RegionEMEA || value.OperationID == nil || *value.OperationID != oceOperation || string(value.RawFields["Region"]) != `"NOAM"` {
						t.Fatal("successful default lookup lost the winning region, job or earlier failed receipt")
					}
					return testutil.Observation{Response: response}
				}
				value, response, err := sdk.TeamsAdminAPI.PolicyAssignments.FindOCEBatchDefinition(ctx, resource.OCEContext{TenantID: oceTenant}, oceOperation)
				if err != nil {
					return testutil.Observation{Response: response, Err: err}
				}
				if value == nil || value.Region != resource.RegionEMEA || value.OperationID == nil || *value.OperationID != oceOperation || value.AcceptTime == nil || *value.AcceptTime != 9007199254740993 || string(value.RawFields["Region"]) != `"NOAM"` {
					t.Fatal("successful definition lookup lost exact data, request region or prior failure")
				}
				return testutil.Observation{Response: response}
			}})
		})
	}
}

func TestUnitOCEAuthoredRegionalListPreservesPartialSuccessAndFailure(t *testing.T) {
	t.Parallel()
	const other = "00000000-0000-4000-8000-000000000006"
	noam := "[" + authoredOCESimpleStatus + "]"
	apac := "[" + strings.ReplaceAll(authoredOCESimpleStatus, oceOperation, other) + "]"
	run(t, testutil.Case{Name: "regional-partial-success", Steps: []testutil.Exchange{batchWire("status-list", resource.RegionNOAM, 200, noam), batchWire("status-list", resource.RegionEMEA, 403, ""), batchWire("status-list", resource.RegionAPAC, 200, apac)}, Want: testutil.Expected{Body: []byte(apac), Error: auth.ErrForbidden}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		value, response, err := sdk.TeamsAdminAPI.PolicyAssignments.ListOCEBatchStatusesAllRegions(ctx, resource.OCEContext{TenantID: oceTenant})
		if !errors.Is(err, auth.ErrForbidden) || value == nil || len(value) != 2 || value[0] == nil || value[1] == nil || value[0].Region != resource.RegionNOAM || value[1].Region != resource.RegionAPAC || value[0].OperationID == nil || *value[0].OperationID != oceOperation || value[1].OperationID == nil || *value[1].OperationID != other || response == nil || response.StatusCode() != 200 {
			t.Fatal("regional partial failure erased successful jobs or their exact request-region receipts")
		}
		return testutil.Observation{Response: response, Err: err}
	}})
}

func TestUnitOCEBodyCloseCancellationPreservesEarlierDecodedRegionOnly(t *testing.T) {
	t.Parallel()
	const other = "00000000-0000-4000-8000-000000000006"
	first := "[" + authoredOCESimpleStatus + "]"
	second := "[" + strings.ReplaceAll(authoredOCESimpleStatus, oceOperation, other) + "]"
	var stop context.CancelFunc
	step := batchWire("status-list", resource.RegionEMEA, 200, second)
	step.Reply.OnBodyClose = func() { stop() }
	run(t, testutil.Case{Name: "regional-body-close-cancel", Steps: []testutil.Exchange{batchWire("status-list", resource.RegionNOAM, 200, first), step}, Want: testutil.Expected{Body: []byte(second), Error: context.Canceled}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		operation, cancel := context.WithCancel(ctx)
		defer cancel()
		stop = cancel
		value, response, err := sdk.TeamsAdminAPI.PolicyAssignments.ListOCEBatchStatusesAllRegions(operation, resource.OCEContext{TenantID: oceTenant})
		// NOAM decoded before cancellation. EMEA's body was received/closed
		// but cancellation won before its model decoder; APAC must not run.
		if !errors.Is(err, context.Canceled) || value == nil || len(value) != 1 || value[0] == nil || value[0].Region != resource.RegionNOAM || value[0].OperationID == nil || *value[0].OperationID != oceOperation || response == nil || response.StatusCode() != 200 {
			t.Fatal("regional cancellation lost prior results or published an undecoded later job")
		}
		return testutil.Observation{Response: response, Err: err}
	}})
}
