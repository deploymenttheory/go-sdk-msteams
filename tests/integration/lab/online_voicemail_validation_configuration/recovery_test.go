package onlinevoicemailvalidationconfigurationacc

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
)

func TestUnitVoicemailValidationRecoveryRequiresReadableOriginalAndVerifiedRestoration(t *testing.T) {
	t.Parallel()
	original, err := os.ReadFile("testdata/recovery_original.json")
	if err != nil {
		t.Fatal(err)
	}
	changed, err := os.ReadFile("testdata/recovery_changed.json")
	if err != nil {
		t.Fatal(err)
	}
	wire := func(method string, status int, body []byte, value bool) testutil.Exchange {
		headers := http.Header{}
		var input json.RawMessage
		if method == http.MethodPatch {
			headers.Set("Content-Type", "application/json; charset=utf-8")
			input = json.RawMessage(`{"Identity":"Global","AudioFileValidationEnabled":false}`)
			if value {
				input = json.RawMessage(`{"Identity":"Global","AudioFileValidationEnabled":true}`)
			}
		}
		return testutil.Exchange{Request: testutil.WireRequest{Method: method, URL: "https://api.interfaces.records.teams.microsoft.com/Skype.Policy/configurations/OnlineVoicemailValidationConfiguration/configuration/Global", Audience: auth.TeamsAdminAudience, Headers: headers, JSON: input}, Reply: testutil.Reply{Status: status, Headers: http.Header{"Content-Type": {"application/json"}}, Body: body}}
	}
	for _, tc := range []struct {
		name  string
		entry lab.Entry
		steps []testutil.Exchange
		want  error
	}{
		{name: "foreign-target", entry: lab.Entry{ResourceID: "Tag:foreign", Snapshot: json.RawMessage(`{"value":false}`)}, want: lab.ErrUnresolved},
		{name: "null-original", entry: lab.Entry{ResourceID: "Global", Snapshot: json.RawMessage(`{"value":null}`)}, want: lab.ErrUnresolved},
		{name: "missing-original", entry: lab.Entry{ResourceID: "Global", Snapshot: json.RawMessage(`{}`)}, want: lab.ErrUnresolved},
		{name: "wrong-type", entry: lab.Entry{ResourceID: "Global", Snapshot: json.RawMessage(`{"value":"false"}`)}, want: lab.ErrUnresolved},
		{name: "unknown-field", entry: lab.Entry{ResourceID: "Global", Snapshot: json.RawMessage(`{"value":false,"extra":true}`)}, want: lab.ErrUnresolved},
		{name: "trailing-document", entry: lab.Entry{ResourceID: "Global", Snapshot: json.RawMessage(`{"value":false} {}`)}, want: lab.ErrUnresolved},
		{name: "already-restored", steps: []testutil.Exchange{wire("GET", 200, original, false)}},
		{name: "restore-false", steps: []testutil.Exchange{wire("GET", 200, changed, false), wire("PATCH", 204, nil, false), wire("GET", 200, original, false)}},
		{name: "restore-true", entry: lab.Entry{ResourceID: "Global", Snapshot: json.RawMessage(`{"value":true}`)}, steps: []testutil.Exchange{wire("GET", 200, original, false), wire("PATCH", 204, nil, true), wire("GET", 200, changed, false)}},
		{name: "preserve-independent-uri", steps: []testutil.Exchange{wire("GET", 200, []byte(strings.ReplaceAll(string(changed), "Check?case=Original", "Other?case=Changed")), false), wire("PATCH", 204, nil, false), wire("GET", 200, []byte(strings.ReplaceAll(string(original), "Check?case=Original", "Other?case=Changed")), false)}},
		{name: "preserve-null-uri", steps: []testutil.Exchange{wire("GET", 200, []byte(`{"Identity":"Global","AudioFileValidationEnabled":true,"AudioFileValidationUri":null}`), false), wire("PATCH", 204, nil, false), wire("GET", 200, []byte(`{"Identity":"Global","AudioFileValidationEnabled":false,"AudioFileValidationUri":null}`), false)}},
		{name: "denied-read", steps: []testutil.Exchange{wire("GET", 403, nil, false)}, want: auth.ErrForbidden},
		{name: "null-current", steps: []testutil.Exchange{wire("GET", 200, []byte(`{"Identity":"Global","AudioFileValidationEnabled":null}`), false)}, want: lab.ErrUnresolved},
		{name: "wrong-current-identity", steps: []testutil.Exchange{wire("GET", 200, []byte(`{"Identity":"Other","AudioFileValidationEnabled":true}`), false)}, want: lab.ErrUnresolved},
		{name: "missing-current-identity", steps: []testutil.Exchange{wire("GET", 200, []byte(`{"AudioFileValidationEnabled":true}`), false)}, want: lab.ErrUnresolved},
		{name: "denied-patch", steps: []testutil.Exchange{wire("GET", 200, changed, false), wire("PATCH", 403, nil, false)}, want: auth.ErrForbidden},
		{name: "denied-confirmation", steps: []testutil.Exchange{wire("GET", 200, changed, false), wire("PATCH", 204, nil, false), wire("GET", 403, nil, false)}, want: auth.ErrForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry := tc.entry
			if entry.ResourceID == "" {
				entry = lab.Entry{ResourceID: "Global", Snapshot: json.RawMessage(`{"value":false}`)}
			}
			result, err := testutil.Run(t.Context(), testutil.Case{Name: tc.name, Steps: tc.steps, Want: testutil.Expected{Error: tc.want}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				return testutil.Observation{Err: RecoveryHandlers(sdk)["voicemail-validation-config"].Restore(ctx, entry)}
			}})
			if err != nil || !result.Passed() {
				t.Fatalf("voicemail validation recovery did not preserve sparse restoration safety: %v %+v", err, result.Differences())
			}
		})
	}
}
