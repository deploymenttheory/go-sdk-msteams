package privatechannelmigrationacc

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

// Temporary PR366 instrumentation. Only fixed enums and booleans may leave
// this observer; JWT decoding is a diagnostic, not issuer authentication.
type migrationDiagnostic struct {
	Method                string `json:"method"`
	RouteMatch            bool   `json:"route_match"`
	AuthorizationPresent  bool   `json:"authorization_present"`
	JWTParsed             bool   `json:"jwt_parsed"`
	TokenFormat           string `json:"token_format"`
	AudienceMatch         bool   `json:"audience_match"`
	TenantMatch           bool   `json:"tenant_match"`
	ClientMatch           bool   `json:"client_match"`
	IssuerMatch           bool   `json:"issuer_match"`
	TimeValid             bool   `json:"time_valid"`
	AppClaim              bool   `json:"app_claim"`
	RolesPresent          bool   `json:"roles_present"`
	DirectoryRolesPresent bool   `json:"directory_roles_present"`
	ScopesPresent         bool   `json:"scopes_present"`
	Status                int    `json:"status"`
	BodyKind              string `json:"body_kind"`
	Challenge             string `json:"challenge"`
}

func migrationTokenDiagnostic(token, tenant, app string, now time.Time) migrationDiagnostic {
	result := migrationDiagnostic{TokenFormat: "opaque"}
	if len(token) > 128<<10 {
		return result
	}
	parts := strings.Split(token, ".")
	switch len(parts) {
	case 3:
		result.TokenFormat = "signed"
	case 5:
		result.TokenFormat = "encrypted"
	case 1:
		result.TokenFormat = "opaque"
	default:
		result.TokenFormat = "other"
	}
	if len(parts) != 3 {
		return result
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return result
	}
	defer clear(raw)
	var claims struct {
		Audience       string   `json:"aud"`
		Tenant         string   `json:"tid"`
		App            string   `json:"appid"`
		Party          string   `json:"azp"`
		Issuer         string   `json:"iss"`
		Type           string   `json:"idtyp"`
		Expires        int64    `json:"exp"`
		NotBefore      int64    `json:"nbf"`
		Roles          []string `json:"roles"`
		DirectoryRoles []string `json:"wids"`
		Scopes         string   `json:"scp"`
	}
	if json.Unmarshal(raw, &claims) != nil {
		return result
	}
	result.JWTParsed = true
	result.AudienceMatch = claims.Audience == "https://templates.teams.microsoft.com"
	result.TenantMatch = tenant != "" && strings.EqualFold(claims.Tenant, tenant)
	result.ClientMatch = app != "" && (strings.EqualFold(claims.App, app) || strings.EqualFold(claims.Party, app))
	result.IssuerMatch = tenant != "" && (strings.EqualFold(claims.Issuer, "https://sts.windows.net/"+tenant+"/") || strings.EqualFold(claims.Issuer, "https://login.microsoftonline.com/"+tenant+"/v2.0"))
	result.TimeValid = claims.Expires > now.Unix() && claims.NotBefore <= now.Unix()
	result.AppClaim = claims.Type == "app"
	result.RolesPresent, result.DirectoryRolesPresent, result.ScopesPresent = len(claims.Roles) > 0, len(claims.DirectoryRoles) > 0, claims.Scopes != ""
	return result
}

type migrationBackendDiagnostic struct {
	Method     string `json:"method"`
	Category   string `json:"category"`
	AADSTSCode int    `json:"aadsts_code"`
	IDXCode    int    `json:"idx_code"`
}

var aadstsCodePattern = regexp.MustCompile(`(?i)AADSTS([0-9]{5,8})`)
var idxCodePattern = regexp.MustCompile(`(?i)\bIDX([0-9]{5})\b`)

func migrationBackendCategory(body []byte) migrationBackendDiagnostic {
	result := migrationBackendDiagnostic{Category: "other"}
	if len(body) > 16<<10 {
		result.Category = "oversized"
		return result
	}
	message := strings.ToLower(string(body))
	if match := aadstsCodePattern.FindStringSubmatch(message); len(match) == 2 {
		result.AADSTSCode, _ = strconv.Atoi(match[1])
	}
	if match := idxCodePattern.FindStringSubmatch(message); len(match) == 2 {
		result.IDXCode, _ = strconv.Atoi(match[1])
	}
	switch {
	case len(body) == 0:
		result.Category = "empty"
	case (strings.Contains(message, "app-only") || strings.Contains(message, "app only") || strings.Contains(message, "application-only")) && (strings.Contains(message, "unsupported") || strings.Contains(message, "not supported")):
		result.Category = "app-only-unsupported"
	case strings.Contains(message, "user context") || strings.Contains(message, "user token") || strings.Contains(message, "delegated"):
		result.Category = "user-context"
	case strings.Contains(message, "audience"):
		result.Category = "audience"
	case strings.Contains(message, "issuer"):
		result.Category = "issuer"
	case strings.Contains(message, "expired"):
		result.Category = "expired"
	case strings.Contains(message, "decrypt"):
		result.Category = "token-decryption"
	case strings.Contains(message, "signature"):
		result.Category = "token-signature"
	case strings.Contains(message, "well formed") || strings.Contains(message, "well-formed") || strings.Contains(message, "canreadtoken") || strings.Contains(message, "malformed"):
		result.Category = "token-format"
	case strings.Contains(message, "role") || strings.Contains(message, "permission") || strings.Contains(message, "privilege") || strings.Contains(message, "not authorized") || strings.Contains(message, "access denied"):
		result.Category = "authorization"
	case strings.Contains(message, "token"):
		result.Category = "token"
	case strings.Contains(message, "unauthoriz"):
		result.Category = "unauthorized"
	}
	return result
}

func logMigrationBackend(t *testing.T, body []byte) {
	t.Helper()
	value := migrationBackendCategory(body)
	value.Method = os.Getenv("MSTEAMS_LAB_AUTH_METHOD")
	if value.Method == "" {
		value.Method = "certificate"
	}
	if raw, err := json.Marshal(value); err == nil {
		t.Logf("[DEBUG-migration366-response] %s", raw)
	}
}

func TestUnitMigrationBackendDiagnosticsEmitOnlyFixedCategories(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		body, category string
		code           int
	}{
		{`{"message":"Unauthorized private-client"}`, "unauthorized", 0},
		{`{"error":"AADSTS501051: private-client missing permission"}`, "authorization", 501051},
		{`{"error":"Invalid token audience private-tenant"}`, "audience", 0},
		{`{"error":"A delegated user context is required"}`, "user-context", 0},
		{`{"error":"app-only is not supported"}`, "app-only-unsupported", 0},
		{`{"error":"IDX10609: private token decryption failed"}`, "token-decryption", 0},
		{`{"error":"IDX12709: CanReadToken returned false private-token"}`, "token-format", 0},
	} {
		value := migrationBackendCategory([]byte(tc.body))
		raw, err := json.Marshal(value)
		if err != nil || value.Category != tc.category || value.AADSTSCode != tc.code || strings.Contains(string(raw), "private") {
			t.Fatal("backend diagnostic leaked data or misclassified fixed category")
		}
		if strings.Contains(tc.body, "IDX10609") && value.IDXCode != 10609 {
			t.Fatal("public IdentityModel code was not retained")
		}
	}
}

type migrationObserver struct {
	t                   *testing.T
	tenant, app, method string
}

func (o *migrationObserver) RoundTrip(request *http.Request) (*http.Response, error) {
	if !strings.HasSuffix(request.URL.Path, "/channels/privateChannelMigrationStatus") {
		return http.DefaultTransport.RoundTrip(request)
	}
	authorization := request.Header.Get("Authorization")
	diagnostic := migrationTokenDiagnostic(strings.TrimPrefix(authorization, "Bearer "), o.tenant, o.app, time.Now())
	diagnostic.Method = o.method
	diagnostic.RouteMatch = request.Method == http.MethodGet && request.URL.Scheme == "https" && request.URL.Host == "teams.microsoft.com" && request.URL.Path == "/fabric/templates/api/channels/privateChannelMigrationStatus"
	diagnostic.AuthorizationPresent = strings.HasPrefix(authorization, "Bearer ") && len(authorization) > len("Bearer ")
	diagnostic.BodyKind, diagnostic.Challenge = "unspecified", "missing"
	response, err := http.DefaultTransport.RoundTrip(request)
	if response != nil {
		diagnostic.Status = response.StatusCode
		kind := strings.ToLower(response.Header.Get("Content-Type"))
		switch {
		case strings.Contains(kind, "json"):
			diagnostic.BodyKind = "json"
		case strings.Contains(kind, "html"):
			diagnostic.BodyKind = "html"
		case strings.HasPrefix(kind, "text/"):
			diagnostic.BodyKind = "text"
		case kind != "":
			diagnostic.BodyKind = "other"
		}
		challenge := strings.ToLower(response.Header.Get("WWW-Authenticate"))
		if challenge != "" {
			diagnostic.Challenge = "other"
		}
		for _, code := range []string{"invalid_token", "insufficient_claims", "insufficient_scope"} {
			if strings.Contains(challenge, `error="`+code+`"`) || strings.Contains(challenge, "error="+code) {
				diagnostic.Challenge = code
				break
			}
		}
	}
	if raw, marshalErr := json.Marshal(diagnostic); marshalErr == nil {
		o.t.Logf("[DEBUG-migration366] %s", raw)
	}
	return response, err
}

func migrationSDKClient(t *testing.T) (*msteams.Client, string, string) {
	t.Helper()
	method := os.Getenv("MSTEAMS_LAB_AUTH_METHOD")
	if method == "" {
		method = "certificate"
	}
	observer := &migrationObserver{t: t, method: method}
	sdk, binding, app := labkit.SDKClient(t, msteams.WithHTTPClient(&http.Client{Transport: observer}))
	observer.tenant, _, _ = strings.Cut(binding, "|")
	observer.app = app
	return sdk, binding, app
}

func TestUnitMigrationTokenDiagnosticsNeverRetainTokenClaims(t *testing.T) {
	t.Parallel()
	now := time.Unix(2000000000, 0)
	claims := `{"aud":"https://templates.teams.microsoft.com","tid":"private-tenant","appid":"private-client","iss":"https://sts.windows.net/private-tenant/","exp":2000000300,"nbf":1999999000,"idtyp":"app","wids":["private-role"],"roles":["private-permission"]}`
	token := "header." + base64.RawURLEncoding.EncodeToString([]byte(claims)) + ".private-signature"
	flags := migrationTokenDiagnostic(token, "private-tenant", "private-client", now)
	if !flags.JWTParsed || !flags.AudienceMatch || !flags.TenantMatch || !flags.ClientMatch || !flags.IssuerMatch || !flags.TimeValid || !flags.AppClaim || !flags.RolesPresent || !flags.DirectoryRolesPresent || flags.ScopesPresent {
		t.Fatal("diagnostic classification differs")
	}
	raw, err := json.Marshal(flags)
	if err != nil || strings.Contains(string(raw), "private") || strings.Contains(string(raw), token) {
		t.Fatal("diagnostics retained private claims")
	}
	for _, malformed := range []string{"opaque", "a.!.c", "a." + base64.RawURLEncoding.EncodeToString([]byte(`{"aud":{}}`)) + ".c"} {
		if migrationTokenDiagnostic(malformed, "private-tenant", "private-client", now).JWTParsed {
			t.Fatal("unreadable token treated as claims")
		}
	}
}
