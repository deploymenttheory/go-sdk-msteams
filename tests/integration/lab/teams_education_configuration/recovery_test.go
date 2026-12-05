package teamseducationconfigurationacc

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
)

func TestUnitEducationConfigurationRecoveryPreservesOtherSettings(t *testing.T) {
	t.Parallel()
	original, err := os.ReadFile("testdata/recovery_original.json")
	if err != nil {
		t.Fatal(err)
	}
	changed, err := os.ReadFile("testdata/recovery_changed.json")
	if err != nil {
		t.Fatal(err)
	}
	wire := func(method string, status int, body []byte) testutil.Exchange {
		headers := http.Header{}
		var input json.RawMessage
		if method == "PATCH" {
			headers.Set("Content-Type", "application/json; charset=utf-8")
			input = json.RawMessage(`{"Identity":"Global","EduGenerativeAIEnhancements":"Enabled"}`)
		}
		return testutil.Exchange{Request: testutil.WireRequest{Method: method, URL: "https://api.interfaces.records.teams.microsoft.com/Skype.Policy/configurations/TeamsEducationConfiguration/configuration/Global", Audience: auth.TeamsAdminAudience, Headers: headers, JSON: input}, Reply: testutil.Reply{Status: status, Headers: http.Header{"Content-Type": {"application/json"}}, Body: body}}
	}
	for _, tc := range []struct {
		name     string
		snapshot json.RawMessage
		target   string
		steps    []testutil.Exchange
		want     error
	}{
		{name: "restore-original", steps: []testutil.Exchange{wire("GET", 200, changed), wire("PATCH", 204, nil), wire("GET", 200, original)}},
		{name: "already-restored", steps: []testutil.Exchange{wire("GET", 200, original)}},
		{name: "foreign-target", target: "Other", want: lab.ErrUnresolved},
		{name: "null-snapshot", snapshot: json.RawMessage(`{"value":null}`), want: lab.ErrUnresolved},
		{name: "unsupported-original", snapshot: json.RawMessage(`{"value":"Disabled"}`), want: lab.ErrUnresolved},
		{name: "extra-snapshot", snapshot: json.RawMessage(`{"extra":true}`), want: lab.ErrUnresolved},
		{name: "trailing-snapshot", snapshot: json.RawMessage(`{"value":"Enabled"} {}`), want: lab.ErrUnresolved},
		{name: "denied-read", steps: []testutil.Exchange{wire("GET", 403, nil)}, want: auth.ErrForbidden},
		{name: "null-current", steps: []testutil.Exchange{wire("GET", 200, []byte(`{"Identity":"Global","EduGenerativeAIEnhancements":null}`))}, want: lab.ErrUnresolved},
		{name: "denied-patch", steps: []testutil.Exchange{wire("GET", 200, changed), wire("PATCH", 403, nil)}, want: auth.ErrForbidden},
		{name: "denied-confirmation", steps: []testutil.Exchange{wire("GET", 200, changed), wire("PATCH", 204, nil), wire("GET", 403, nil)}, want: auth.ErrForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snapshot := tc.snapshot
			if snapshot == nil {
				snapshot = json.RawMessage(`{"value":"Enabled"}`)
			}
			target := tc.target
			if target == "" {
				target = "Global"
			}
			result, err := testutil.Run(t.Context(), testutil.Case{Name: tc.name, Steps: tc.steps, Want: testutil.Expected{Error: tc.want}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				return testutil.Observation{Err: RecoveryHandlers(sdk)["education-configuration"].Restore(ctx, lab.Entry{ResourceID: target, Snapshot: snapshot})}
			}})
			if err != nil || !result.Passed() {
				t.Fatalf("unsafe recovery outcome: %v %+v", err, result.Differences())
			}
		})
	}
}
