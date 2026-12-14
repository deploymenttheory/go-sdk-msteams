package labkit

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

func TestUnitResponseFixturePreservesCompactAudioReferenceAndDescriptionChange(t *testing.T) {
	t.Parallel()
	const originalID = "123456781234412381231234567890ab"
	const reservedID = "00000000000040008000000000000001"
	replacements := map[string]string{originalID: reservedID}
	audio, err := fixtureJSON([]byte(`{"Id":"`+originalID+`"}`), replacements)
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		ID string `json:"Id"`
	}
	if json.Unmarshal(audio, &file) != nil {
		t.Fatal("invalid audio fixture")
	}
	var descriptions []string
	for _, description := range []string{"SDK lab non-default initial description", "SDK lab non-default updated description"} {
		raw, err := fixtureJSON([]byte(`{"AudioFileId":"`+originalID+`","Description":"`+description+`"}`), replacements)
		if err != nil {
			t.Fatal(err)
		}
		var value struct {
			AudioFileID string `json:"AudioFileId"`
			Description string
		}
		if json.Unmarshal(raw, &value) != nil || file.ID != reservedID || value.AudioFileID != file.ID || !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(file.ID) {
			t.Fatal("sanitizer broke compact audio ID/reference equality")
		}
		if value.Description != description {
			t.Fatal("sanitizer lost the existing fixed description transition")
		}
		descriptions = append(descriptions, value.Description)
	}
	if descriptions[0] == descriptions[1] {
		t.Fatal("create/update descriptions collapsed")
	}
}

func TestUnitResponseFixtureReservedAudioIDDoesNotBypassPrivacy(t *testing.T) {
	t.Parallel()
	const reservedID = "00000000000040008000000000000001"
	for _, unknown := range []string{"123456781234412381231234567890ab", "unknown-private-id", "00000000000040008000zzzzzzzzzzzz", reservedID + "extra"} {
		got, err := fixtureJSON([]byte(`{"Id":"`+unknown+`"}`), nil)
		if err != nil || bytes.Contains(got, []byte(unknown)) {
			t.Fatal("unknown or malformed compact ID was not redacted")
		}
	}
	raw := []byte(`{"Id":"` + reservedID + `","GlobalClientSecret":"Global","ClientSecret":"` + reservedID + `","Authorization":"` + reservedID + `","AccessToken":"eyJfixture.private.signature","Notes":"eyJfixture.private.signature","TenantId":"11111111-2222-4333-8444-555555555555","Description":"Tenant private description"}`)
	got, err := fixtureJSON(raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	var value map[string]string
	if json.Unmarshal(got, &value) != nil {
		t.Fatal("invalid privacy fixture")
	}
	if value["GlobalClientSecret"] != "fixture-secret" || value["Id"] != reservedID || value["ClientSecret"] != "fixture-secret" || value["Authorization"] != "fixture-secret" || value["AccessToken"] != "fixture-secret" || value["Notes"] != "fixture-token" {
		t.Fatal("reserved audio placeholder bypassed sensitive-key or token redaction")
	}
	for _, private := range []string{"11111111-2222-4333-8444-555555555555", "Tenant private description", "eyJfixture.private.signature"} {
		if strings.Contains(string(got), private) {
			t.Fatal("private tenant text or token retained")
		}
	}
}
