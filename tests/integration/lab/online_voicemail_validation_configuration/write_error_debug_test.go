package onlinevoicemailvalidationconfigurationacc

import (
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/go-resty/resty/v2"
)

type voicemailWriteDiagnostic struct {
	Method       string `json:"method"`
	Status       int    `json:"status"`
	BodyKind     string `json:"body_kind"`
	Category     string `json:"category"`
	PolicyRPCode int    `json:"policy_rp_code"`
	AADSTSCode   int    `json:"aadsts_code"`
	IDXCode      int    `json:"idx_code"`
}

var voicemailAADSTSCode = regexp.MustCompile(`(?i)\bAADSTS([0-9]{5,8})\b`)
var voicemailIDXCode = regexp.MustCompile(`(?i)\bIDX([0-9]{5})\b`)

// Only fixed categories and bounded public code numbers leave this classifier.
// No error text, identifiers, token, URI, payload or arbitrary code string does.
func classifyVoicemailWriteFailure(status int, body []byte) voicemailWriteDiagnostic {
	value := voicemailWriteDiagnostic{Status: status, BodyKind: "empty", Category: "other"}
	if len(body) > 16<<10 {
		value.BodyKind = "oversized"
		return value
	}
	if len(body) == 0 {
		return value
	}
	value.BodyKind = "text"
	if json.Valid(body) {
		value.BodyKind = "json"
	} else if strings.HasPrefix(strings.TrimSpace(string(body)), "<") {
		value.BodyKind = "html"
	}
	message := strings.ToLower(string(body))
	if match := voicemailAADSTSCode.FindStringSubmatch(message); len(match) == 2 {
		value.AADSTSCode, _ = strconv.Atoi(match[1])
	}
	if match := voicemailIDXCode.FindStringSubmatch(message); len(match) == 2 {
		value.IDXCode, _ = strconv.Atoi(match[1])
	}
	api := client.NewAPIError(client.TeamsAdmin, status, http.Header{}, body)
	for _, code := range api.ServiceErrorCodes {
		if code == 40003 || code == 40301 {
			value.PolicyRPCode = code
			break
		}
	}
	contains := func(values ...string) bool {
		for _, part := range values {
			if strings.Contains(message, part) {
				return true
			}
		}
		return false
	}
	switch {
	case contains("read-only", "read only", "readonly"):
		value.Category = "read-only"
	case contains("license", "licence", "licensing", "licensed"):
		value.Category = "licence"
	case contains("flighting", "feature flag", "featureflag", "feature is disabled", "feature is not enabled"):
		value.Category = "feature-flag"
	case contains("invalid field", "invalid property", "invalid parameter", "unknown field", "unknown property", "unknown parameter", "validation failed"):
		value.Category = "invalid-field"
	case contains("token", "aadsts", "idx"):
		value.Category = "token"
	case contains("permission", "forbidden", "not authorized", "access denied", "authorization"):
		value.Category = "authorization"
	}
	return value
}

func logVoicemailWriteFailure(t *testing.T, response *resty.Response) {
	t.Helper()
	status := 0
	var body []byte
	if response != nil {
		status, body = response.StatusCode(), response.Body()
	}
	value := classifyVoicemailWriteFailure(status, body)
	value.Method = os.Getenv("MSTEAMS_LAB_AUTH_METHOD")
	if value.Method == "" {
		value.Method = "certificate"
	}
	if raw, err := json.Marshal(value); err == nil {
		t.Logf("[DEBUG-voicemail185-write] %s", raw)
	}
}

func TestUnitVoicemailWriteErrorClassifierPrivacyAndBounds(t *testing.T) {
	for _, tc := range []struct{ body, category string }{
		{`{"message":"private-tenant is read-only"}`, "read-only"},
		{`{"message":"private-user lacks a license"}`, "licence"},
		{`{"code":"ClientError","errorCode":40003,"message":"Type private-type is not enabled in flighting"}`, "feature-flag"},
		{`{"message":"Invalid property private-property"}`, "invalid-field"},
		{`{"message":"private-token AADSTS501051 IDX10214"}`, "token"},
		{`{"code":"Forbidden","errorCode":40301,"message":"private-identity permission denied"}`, "authorization"},
		{`{"code":"private-code","errorCode":123456,"message":"private-message"}`, "other"},
	} {
		value := classifyVoicemailWriteFailure(403, []byte(tc.body))
		raw, err := json.Marshal(value)
		if err != nil || value.Category != tc.category || value.BodyKind != "json" || strings.Contains(string(raw), "private") {
			t.Fatal("fixed classifier or privacy invariant failed")
		}
		if strings.Contains(tc.body, "AADSTS") && (value.AADSTSCode != 501051 || value.IDXCode != 10214) {
			t.Fatal("bounded public identity codes missing")
		}
		if strings.Contains(tc.body, "123456") && value.PolicyRPCode != 0 {
			t.Fatal("arbitrary numeric PolicyRP value escaped")
		}
	}
	oversized := classifyVoicemailWriteFailure(403, []byte(strings.Repeat("private-token", 2000)))
	if oversized.BodyKind != "oversized" || oversized.Category != "other" || oversized.PolicyRPCode != 0 || oversized.AADSTSCode != 0 || oversized.IDXCode != 0 {
		t.Fatal("oversized body was classified")
	}
	if classifyVoicemailWriteFailure(0, nil).BodyKind != "empty" || classifyVoicemailWriteFailure(403, []byte("<html>private</html>")).BodyKind != "html" {
		t.Fatal("fixed body kind differs")
	}
}
