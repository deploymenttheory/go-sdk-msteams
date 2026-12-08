package teamoperation_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	operation "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team_operation"
)

const teamID = "11111111-1111-4111-8111-111111111111"
const operationID = "opaque/operation+#Ã©â€ºÂª"

func path() string { return "/beta/teams/" + teamID + "/operations/" + url.PathEscape(operationID) }

func wire(status int, body string) testutil.Exchange {
	return testutil.Exchange{Request: testutil.WireRequest{Method: "GET", URL: auth.GraphAudience + path(), Audience: auth.GraphAudience, Headers: http.Header{"Accept": {"application/json"}}}, Reply: testutil.Reply{Status: status, Headers: http.Header{"Content-Type": {"application/json"}}, Body: []byte(body)}}
}

func body(status string) string { return `{"id":"` + operationID + `","status":"` + status + `"}` }

func run(t *testing.T, c testutil.Case) testutil.Result {
	t.Helper()

	r, e := testutil.Run(t.Context(), c)
	if e != nil || !r.Passed() {
		t.Fatalf("operation contract differs: setup=%v differences=%+v", e, r.Differences())
	}
	return r
}

func TestUnitGetOperationPreservesNativeStatesAndFutureData(t *testing.T) {
	t.Parallel()

	for _, status := range []string{"notStarted", "inProgress", "succeeded", "failed", "futureStatus"} {
		t.Run(status, func(t *testing.T) {
			raw := `{"id":"` + operationID + `","status":"` + status + `","operationType":"futureType","attemptsCount":0,"createdDateTime":"2026-01-01T00:00:00Z","lastActionDateTime":null,"targetResourceId":"fixture-resource","targetResourceLocation":"https://foreign.invalid/opaque","error":{"code":"FixtureFailure","message":"private-message","future":7},"future":{"enabled":false}}`
			run(t, testutil.Case{Name: "get-" + strings.ToLower(status), Steps: []testutil.Exchange{wire(200, raw)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				v, r, e := sdk.GraphAPI.TeamOperations.GetById(ctx, teamID, operationID)

				var value any
				if v != nil {
					value = map[string]any{"id": v.ID, "status": v.Status, "type": v.OperationType, "attempts": v.AttemptsCount, "target": v.TargetResourceLocation, "raw": v.RawFields}
					if v.Error == nil || v.Error.Code == nil || *v.Error.Code != "FixtureFailure" || string(v.Error.RawFields["future"]) != "7" {
						t.Error("typed/future failure diagnostics were lost")
					}
				}
				return testutil.Observation{Value: value, Response: r, Err: e}
			}, Want: testutil.Expected{Status: 200, JSON: json.RawMessage(`{"id":"` + operationID + `","status":"` + status + `","type":"futureType","attempts":0,"target":"https://foreign.invalid/opaque","raw":` + raw + `}`)}})
		})
	}
}

func TestUnitGetRejectsMalformedAndUnexpectedResponses(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name, body string
		status     int
		err        error
	}{
		{"malformed", "{", 200, client.ErrDecode}, {"missing-id", `{"status":"succeeded"}`, 200, client.ErrDecode}, {"null", "null", 200, client.ErrDecode}, {"array", "[]", 200, client.ErrDecode}, {"invalid-time", `{"id":"x","createdDateTime":"invalid"}`, 200, client.ErrDecode}, {"invalid-error", `{"id":"x","error":"invalid"}`, 200, client.ErrDecode},
		{"accepted-status", body("inProgress"), 202, operation.ErrUnexpectedStatus}, {"partial-status", body("succeeded"), 206, operation.ErrUnexpectedStatus},
		{"forbidden", `{"error":{"code":"Denied"}}`, 403, auth.ErrForbidden}, {"unauthenticated", `{"error":{"code":"Unauthorized"}}`, 401, auth.ErrUnauthenticated},
		{"different-id", `{"id":"different","status":"succeeded"}`, 200, client.ErrOperationState},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run(t, testutil.Case{Name: "get-" + tc.name, Steps: []testutil.Exchange{wire(tc.status, tc.body)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				v, r, e := sdk.GraphAPI.TeamOperations.GetById(ctx, teamID, operationID)

				return testutil.Observation{Value: v, Response: r, Err: e}
			}, Want: testutil.Expected{Status: tc.status, Error: tc.err}})
		})
	}
}

func TestUnitTransientReadThenDenialHonorsMinimumCadence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		run(t, testutil.Case{Name: "read-retry-denial", Steps: []testutil.Exchange{wire(503, `{"error":{"code":"UnitBusy"}}`), wire(403, `{"error":{"code":"UnitRequestDenied"}}`)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			_, response, err := sdk.GraphAPI.TeamOperations.GetById(ctx, teamID, operationID)
			return testutil.Observation{Response: response, Err: err}
		}, Want: testutil.Expected{Status: 403, Error: auth.ErrForbidden}})
		if time.Since(start) < 31*time.Second {
			t.Error("transient retry ignored the Graph polling minimum")
		}
	})
}
func TestUnitLocalValidationDoesNotAcquireCredentials(t *testing.T) {
	t.Parallel()
	for index, id := range []string{"", ".", "..", " ", "line\n", "back\\slash"} {
		t.Run(strconv.Itoa(index), func(t *testing.T) {
			run(t, testutil.Case{Name: "invalid-id-" + strconv.Itoa(index), Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				v, r, e := sdk.GraphAPI.TeamOperations.GetById(ctx, teamID, id)

				return testutil.Observation{Value: v, Response: r, Err: e}
			}, Want: testutil.Expected{Error: client.ErrRequest}})
		})
	}
	run(t, testutil.Case{Name: "cancelled", Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		v, r, e := sdk.GraphAPI.TeamOperations.GetById(cancelled, teamID, operationID)

		return testutil.Observation{Value: v, Response: r, Err: e}
	}, Want: testutil.Expected{Error: context.Canceled}})
	value := operation.Operation{ID: operationID, Error: &operation.OperationError{Message: stringPointer("private-message")}}
	for _, v := range []any{value, *value.Error} {
		if text := fmt.Sprintf("%+v %#v", v, v); strings.Contains(text, operationID) || strings.Contains(text, "private-message") {
			t.Fatal("resource formatting leaked server data")
		}
	}
}

func stringPointer(value string) *string { return &value }
