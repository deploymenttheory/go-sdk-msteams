package calltemplates_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	ct "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/call_templates"
)

func TestUnitTemplateReplacementDoesNotReplayAmbiguous503(t *testing.T) {
	t.Parallel()
	raw := readFile(t, "testdata/history_update.json")
	var envelope struct {
		Template ct.SharedCallHistoryTemplate `json:"SharedCallHistoryTemplate"`
	}
	if json.Unmarshal(raw, &envelope) != nil || envelope.Template.ID == nil {
		t.Fatal("actual replacement fixture unavailable")
	}
	id := *envelope.Template.ID
	body := json.RawMessage(`{"Name":"fixture-template","Description":"SDK lab non-default updated description","IncomingMissedCalls":2,"AnsweredAndOutboundCalls":0,"IncomingRedirectedCalls":2}`)
	failure := readFile(t, "testdata/ambiguous_update_503.json")
	run(t, testutil.Case{Name: "replacement-ambiguous503", Steps: []testutil.Exchange{
		discovery(t), wire("PUT", "shared-call-history-template/"+id, "Set-CsSharedCallHistoryTemplate", body, 503, failure),
	}, Want: testutil.Expected{Status: 503, Body: failure, APIError: apiError(503, failure)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		value, response, err := sdk.TeamsAdminAPI.CallTemplates.SharedCallHistory.UpdateByID(ctx, id, &envelope.Template)
		if value != nil {
			t.Error("failed replacement invented a successful template")
		}
		return testutil.Observation{Response: response, Err: err}
	}})
}

func TestUnitTemplateReplacementDoesNotReplayAmbiguous429(t *testing.T) {
	t.Parallel()
	var envelope struct {
		Template ct.SharedCallHistoryTemplate `json:"SharedCallHistoryTemplate"`
	}
	if json.Unmarshal(readFile(t, "testdata/history_update.json"), &envelope) != nil || envelope.Template.ID == nil {
		t.Fatal("actual replacement fixture unavailable")
	}
	id := *envelope.Template.ID
	body := json.RawMessage(`{"Name":"fixture-template","Description":"SDK lab non-default updated description","IncomingMissedCalls":2,"AnsweredAndOutboundCalls":0,"IncomingRedirectedCalls":2}`)
	failure := readFile(t, "testdata/ambiguous_update_429.json")
	step := wire("PUT", "shared-call-history-template/"+id, "Set-CsSharedCallHistoryTemplate", body, 429, failure)
	step.Reply.Headers.Set("Retry-After", "0")
	run(t, testutil.Case{Name: "replacement-ambiguous429", Steps: []testutil.Exchange{discovery(t), step}, Want: testutil.Expected{Status: 429, Body: failure, Headers: step.Reply.Headers, APIError: apiError(429, failure)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		value, response, err := sdk.TeamsAdminAPI.CallTemplates.SharedCallHistory.UpdateByID(ctx, id, &envelope.Template)
		if value != nil {
			t.Error("throttled replacement invented a successful template")
		}
		return testutil.Observation{Response: response, Err: err}
	}})
}

type templateRetryTransport func(*http.Request) (*http.Response, error)

func (f templateRetryTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestUnitTemplateReplacementDoesNotReplayLostTransportReply(t *testing.T) {
	t.Parallel()
	var envelope struct {
		Template ct.SharedCallHistoryTemplate `json:"SharedCallHistoryTemplate"`
	}
	if json.Unmarshal(readFile(t, "testdata/history_update.json"), &envelope) != nil || envelope.Template.ID == nil {
		t.Fatal("actual replacement fixture unavailable")
	}
	id := *envelope.Template.ID
	discoveryBody := discovery(t).Reply.Body
	provider, err := auth.NewSuppliedTokenProvider(auth.Binding{TenantID: "fixture-tenant", IdentityID: "fixture-identity", Cloud: "commercial", Mode: auth.Application}, map[string]auth.Token{auth.TeamsAdminAudience: {AccessToken: "fixture-template-token", ExpiresAt: time.Now().Add(time.Hour)}})
	if err != nil {
		t.Fatal("synthetic token provider unavailable")
	}
	t.Cleanup(provider.Close)
	var mutations atomic.Int32
	transport := templateRetryTransport(func(request *http.Request) (*http.Response, error) {
		switch {
		case request.Method == http.MethodGet && request.URL.String() == configOrigin+"/Teams.Tenant/serviceDiscovery":
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(bytes.NewReader(discoveryBody)), Request: request}, nil
		case request.Method == http.MethodPut && request.URL.String() == configOrigin+"/Teams.VoiceApps/shared-call-history-template/"+id:
			mutations.Add(1)
			if request.Header.Get("X-MS-CmdletName") != "Set-CsSharedCallHistoryTemplate" || request.Header.Get("X-MS-Target-Uri") != targetForest {
				t.Error("replacement lost native command routing")
			}
			raw, err := io.ReadAll(request.Body)
			if err != nil {
				t.Error("replacement request body unreadable")
			}
			var got, want any
			expected := `{"Name":"fixture-template","Description":"SDK lab non-default updated description","IncomingMissedCalls":2,"AnsweredAndOutboundCalls":0,"IncomingRedirectedCalls":2}`
			if json.Unmarshal(raw, &got) != nil || json.Unmarshal([]byte(expected), &want) != nil || !reflect.DeepEqual(got, want) {
				t.Error("ambiguous replacement payload differs from the actual fixture")
			}
			// The whole mutation body has reached the remote seam before its reply is
			// lost. No HTTP receipt exists and the SDK cannot infer whether it applied.
			return nil, errors.New("synthetic reply lost after receiving replacement")
		default:
			t.Error("unexpected offline template request")
			return nil, errors.New("unexpected offline template request")
		}
	})
	sdk, err := msteams.NewClient(&auth.Config{Method: auth.ExternalProvider, TenantID: "fixture-tenant", IdentityID: "fixture-identity", Cloud: "commercial", TokenMode: auth.Application, Provider: provider}, msteams.WithHTTPClient(&http.Client{Transport: transport}), msteams.WithRequestPolicy(client.RequestPolicy{MaxAttempts: 3, BaseDelay: time.Nanosecond, MaxDelay: time.Nanosecond}))
	if err != nil {
		t.Fatal("synthetic SDK unavailable")
	}
	t.Cleanup(func() { _ = sdk.Close() })
	value, response, err := sdk.TeamsAdminAPI.CallTemplates.SharedCallHistory.UpdateByID(t.Context(), id, &envelope.Template)
	if mutations.Load() != 1 {
		t.Errorf("ambiguous replacement was submitted %d times", mutations.Load())
	}
	if !errors.Is(err, client.ErrTransport) || errors.Is(err, client.ErrRetryBudget) {
		t.Error("transport failure was replaced with retry budget exhaustion")
	}
	if value != nil || response != nil && response.StatusCode() != 0 {
		t.Error("lost reply invented a successful value or HTTP receipt")
	}
}

func TestUnitTemplateReadStillRetriesTransientFailure(t *testing.T) {
	t.Parallel()
	success := readFile(t, "testdata/history_get.json")
	id := fixtureID(t, success, "SharedCallHistoryTemplate")
	failure := readFile(t, "testdata/ambiguous_update_503.json")
	var envelope map[string]json.RawMessage
	if json.Unmarshal(success, &envelope) != nil {
		t.Fatal("actual read fixture unavailable")
	}
	run(t, testutil.Case{Name: "read-retries503", Steps: []testutil.Exchange{
		discovery(t), wire("GET", "shared-call-history-template/"+id, "Get-CsSharedCallHistoryTemplate", nil, 503, failure),
		wire("GET", "shared-call-history-template/"+id, "Get-CsSharedCallHistoryTemplate", nil, 200, success),
	}, Want: testutil.Expected{Status: 200, JSON: envelope["SharedCallHistoryTemplate"]}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		value, response, err := sdk.TeamsAdminAPI.CallTemplates.SharedCallHistory.GetByID(ctx, id)
		return testutil.Observation{Value: value, Response: response, Err: err}
	}})
}
