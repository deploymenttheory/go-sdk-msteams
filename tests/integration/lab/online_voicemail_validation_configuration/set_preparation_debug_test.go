package onlinevoicemailvalidationconfigurationacc

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/online_voicemail_validation_configuration"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

const voicemailDebugURL = "https://api.interfaces.records.teams.microsoft.com/Skype.Policy/configurations/OnlineVoicemailValidationConfiguration/configuration/Global"

var errVoicemailDebugBlocked = errors.New("debug probe refuses management write or unexpected route")

type voicemailSetDiagnostic struct {
	Method                 string `json:"method"`
	GetStatus              int    `json:"get_status"`
	SetGetStatus           int    `json:"set_get_status"`
	GetHeadersMatch        bool   `json:"get_headers_match"`
	SetHeadersMatch        bool   `json:"set_headers_match"`
	PatchBlocked           bool   `json:"patch_blocked"`
	PatchRouteMatch        bool   `json:"patch_route_match"`
	PatchHeadersMatch      bool   `json:"patch_headers_match"`
	PatchBodyShapeMatch    bool   `json:"patch_body_shape_match"`
	UnexpectedWriteBlocked bool   `json:"unexpected_write_blocked"`
	UnexpectedRouteBlocked bool   `json:"unexpected_route_blocked"`
	Category               string `json:"category"`
	PolicyRPCode           int    `json:"policy_rp_code"`
}

type voicemailReadOnlyTransport struct {
	base   http.RoundTripper
	tenant string
	want   bool
	value  voicemailSetDiagnostic
}

func (o *voicemailReadOnlyTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if err := request.Context().Err(); err != nil {
		return nil, err
	}
	// Credential acquisition remains possible. This exception permits only the
	// selected identity's Entra token exchange, never a management-plane POST.
	authority := request.URL.Scheme == "https" && request.URL.Host == "login.microsoftonline.com" && request.URL.User == nil && request.URL.RawQuery == "" && request.URL.Fragment == ""
	if authority && (request.Method == http.MethodGet || request.Method == http.MethodPost && labkit.DirectoryID.MatchString(o.tenant) && (request.URL.Path == "/"+o.tenant+"/oauth2/v2.0/token" || request.URL.Path == "/"+o.tenant+"/oauth2/token")) {
		return o.base.RoundTrip(request)
	}
	exact := request.URL.String() == voicemailDebugURL
	if request.Method != http.MethodGet {
		if exact && request.Method == http.MethodPatch {
			o.value.PatchBlocked = true
			o.value.PatchRouteMatch = true
			o.value.PatchHeadersMatch = request.Header.Get("MPACmdlet") == "true" && request.Header.Get("X-MS-CmdletName") == "Set-CsOnlineVoicemailValidationConfiguration" && labkit.DirectoryID.MatchString(request.Header.Get("X-MS-Correlation-Id")) && strings.HasPrefix(request.Header.Get("Authorization"), "Bearer ") && request.Header.Get("Content-Type") == "application/json; charset=utf-8"
			if request.Body != nil {
				raw, err := io.ReadAll(io.LimitReader(request.Body, 4097))
				_ = request.Body.Close()
				var body map[string]json.RawMessage
				var identity string
				var enabled bool
				o.value.PatchBodyShapeMatch = err == nil && len(raw) <= 4096 && json.Unmarshal(raw, &body) == nil && len(body) == 2 && json.Unmarshal(body["Identity"], &identity) == nil && identity == "Global" && string(body["AudioFileValidationEnabled"]) != "null" && json.Unmarshal(body["AudioFileValidationEnabled"], &enabled) == nil && enabled == o.want
				clear(raw)
			}
		} else {
			o.value.UnexpectedWriteBlocked = true
		}
		return nil, errVoicemailDebugBlocked
	}
	command := request.Header.Get("X-MS-CmdletName")
	if !exact || command != "Get-CsOnlineVoicemailValidationConfiguration" && command != "Set-CsOnlineVoicemailValidationConfiguration" {
		o.value.UnexpectedRouteBlocked = true
		return nil, errVoicemailDebugBlocked
	}
	headers := request.Header.Get("MPACmdlet") == "true" && labkit.DirectoryID.MatchString(request.Header.Get("X-MS-Correlation-Id")) && strings.HasPrefix(request.Header.Get("Authorization"), "Bearer ")
	response, err := o.base.RoundTrip(request)
	status := 0
	if response != nil {
		status = response.StatusCode
	}
	if command == "Get-CsOnlineVoicemailValidationConfiguration" {
		o.value.GetStatus, o.value.GetHeadersMatch = status, headers
	} else {
		o.value.SetGetStatus, o.value.SetHeadersMatch = status, headers
	}
	return response, err
}

func voicemailDebugCategory(raw []byte, status int) (string, int) {
	if status == 200 {
		return "ok", 0
	}
	if len(raw) == 0 {
		return "empty", 0
	}
	if len(raw) > 8192 {
		return "oversized", 0
	}
	var body struct {
		Code      string `json:"code"`
		ErrorCode int    `json:"errorCode"`
		Message   string `json:"message"`
	}
	if json.Unmarshal(raw, &body) != nil {
		return "other", 0
	}
	code := 0
	// Only numeric codes already evidenced by repository PolicyRP envelopes.
	if body.ErrorCode == 40003 || body.ErrorCode == 40301 {
		code = body.ErrorCode
	}
	message := strings.ToLower(body.Message)
	if body.Code == "Forbidden" || strings.Contains(message, "permission") || strings.Contains(message, "not authorized") {
		return "authorization", code
	}
	if strings.Contains(message, "token") {
		return "token", code
	}
	if body.Code == "ClientError" && code == 40003 && strings.HasSuffix(message, "is not currently enabled in flighting") {
		return "capability", code
	}
	return "other", code
}

func observeVoicemailSetPreparation(ctx context.Context, sdk *msteams.Client, observer *voicemailReadOnlyTransport) bool {
	s := sdk.TeamsAdminAPI.OnlineVoicemailValidationConfigurations
	before, _, err := s.GetByIdentity(ctx, "Global")
	if err != nil || before == nil || before.Identity == nil || *before.Identity != "Global" || before.AudioFileValidationEnabled == nil {
		return false
	}
	observer.want = !*before.AudioFileValidationEnabled
	result, _, _ := s.UpdateByIdentity(ctx, "Global", resource.UpdateRequest{Settings: resource.Settings{AudioFileValidationEnabled: policy.Set(observer.want)}})
	if result != nil && result.ReadResponse != nil {
		observer.value.Category, observer.value.PolicyRPCode = voicemailDebugCategory(result.ReadResponse.Body(), result.ReadResponse.StatusCode())
	}
	return observer.value.GetStatus == 200 && observer.value.SetGetStatus == 200 && observer.value.GetHeadersMatch && observer.value.SetHeadersMatch && observer.value.PatchBlocked && observer.value.PatchHeadersMatch && observer.value.PatchBodyShapeMatch && !observer.value.UnexpectedWriteBlocked && !observer.value.UnexpectedRouteBlocked
}

func TestAccVoicemailValidationSetPreparationReadOnly(t *testing.T) {
	cfg := labkit.ReadOnlyEnabled(t)
	if os.Getenv("MSTEAMS_LAB_AUTH_METHOD") != "all" {
		t.Fatal("voicemail Set preparation diagnostics require the credential-owning auth partition")
	}
	for _, method := range []string{"client-secret", "certificate"} {
		t.Run(method, func(t *testing.T) {
			t.Setenv("MSTEAMS_LAB_AUTH_METHOD", method)
			observer := &voicemailReadOnlyTransport{base: http.DefaultTransport, value: voicemailSetDiagnostic{Method: method, Category: "not-read"}}
			sdk, binding, _ := labkit.SDKClient(t, msteams.WithHTTPClient(&http.Client{Transport: observer}))
			observer.tenant, _, _ = strings.Cut(binding, "|")
			ctx, cancel := context.WithTimeout(t.Context(), cfg.Timeout)
			defer cancel()
			if !observeVoicemailSetPreparation(ctx, sdk, observer) {
				t.Error("voicemail Set preparation read or local write-block proof failed; no management write submitted")
			}
			if raw, err := json.Marshal(observer.value); err == nil {
				t.Logf("[DEBUG-voicemail185-set-read] %s", raw)
			}
		})
	}
}
