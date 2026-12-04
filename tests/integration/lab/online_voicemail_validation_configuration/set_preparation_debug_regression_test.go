package onlinevoicemailvalidationconfigurationacc

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
)

type voicemailDebugRoundTrip func(*http.Request) (*http.Response, error)

func (f voicemailDebugRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestUnitVoicemailSetPreparationNeverForwardsManagementWrites(t *testing.T) {
	for _, status := range []int{200, 403} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			reads, writes := 0, 0
			observer := &voicemailReadOnlyTransport{base: voicemailDebugRoundTrip(func(r *http.Request) (*http.Response, error) {
				if r.Method != http.MethodGet {
					writes++
					t.Error("management write reached network transport")
				}
				reads++
				code := 200
				body := `{"Identity":"Global","AudioFileValidationEnabled":true,"AudioFileValidationUri":null}`
				if r.Header.Get("X-MS-CmdletName") == "Set-CsOnlineVoicemailValidationConfiguration" {
					code = status
					if status == 403 {
						body = `{"code":"Forbidden","errorCode":40301,"message":"private-identity permission denied"}`
					}
				}
				return &http.Response{StatusCode: code, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
			})}
			sdk, err := msteams.NewClient(&auth.Config{Method: auth.SuppliedTokens, TenantID: "00000000-0000-4000-8000-000000000001", IdentityID: "fixture-identity", TokenMode: auth.Application, AccessTokens: map[string]auth.Token{auth.TeamsAdminAudience: {AccessToken: "private-token", ExpiresAt: time.Now().Add(time.Hour)}}}, msteams.WithHTTPClient(&http.Client{Transport: observer}))
			if err != nil {
				t.Fatal("synthetic debug client unavailable")
			}
			defer func() { _ = sdk.Close() }()
			ok := observeVoicemailSetPreparation(t.Context(), sdk, observer)
			if ok != (status == 200) || reads != 2 || writes != 0 || observer.value.SetGetStatus != status || observer.value.PatchBlocked != (status == 200) {
				t.Fatal("Set read/block proof differs")
			}
			raw, err := json.Marshal(observer.value)
			if err != nil || strings.Contains(string(raw), "private") {
				t.Fatal("debug output contains private response or credential data")
			}
			if status == 403 && (observer.value.Category != "authorization" || observer.value.PolicyRPCode != 40301) {
				t.Fatal("fixed error classification differs")
			}
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			if observeVoicemailSetPreparation(ctx, sdk, observer) || reads != 2 || writes != 0 {
				t.Fatal("cancelled probe reached network")
			}
		})
	}
}

func TestUnitVoicemailDebugBlocksOtherPathsAndAllowsOnlyBoundTokenPost(t *testing.T) {
	const tenant = "00000000-0000-4000-8000-000000000001"
	calls := 0
	observer := &voicemailReadOnlyTransport{tenant: tenant, base: voicemailDebugRoundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{}`)), Request: r}, nil
	})}
	for _, tc := range []struct{ method, url string }{
		{http.MethodPatch, strings.ReplaceAll(voicemailDebugURL, "Global", "Other")},
		{http.MethodPost, voicemailDebugURL}, {http.MethodDelete, voicemailDebugURL},
		{http.MethodGet, strings.ReplaceAll(voicemailDebugURL, "Global", "Other")},
		{http.MethodPost, "https://untrusted.example/token"},
		{http.MethodPost, "https://login.microsoftonline.com/other/oauth2/v2.0/token"},
	} {
		request, err := http.NewRequestWithContext(t.Context(), tc.method, tc.url, nil)
		if err != nil {
			t.Fatal("synthetic request unavailable")
		}
		response, err := observer.RoundTrip(request)
		if response != nil {
			_ = response.Body.Close()
		}
		if err == nil {
			t.Fatal("unexpected management operation was not blocked")
		}
	}
	if calls != 0 || !observer.value.UnexpectedWriteBlocked || !observer.value.UnexpectedRouteBlocked {
		t.Fatal("unexpected management operation reached network")
	}
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "https://login.microsoftonline.com/"+tenant+"/oauth2/v2.0/token", strings.NewReader("private-credential"))
	if err != nil {
		t.Fatal("synthetic token request unavailable")
	}
	response, err := observer.RoundTrip(request)
	if err != nil || calls != 1 {
		t.Fatal("bound identity token POST was blocked")
	}
	_ = response.Body.Close()
}
