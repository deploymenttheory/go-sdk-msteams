package labkit

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestUnitResponseFixtureRedactsSignedAndEncryptedAccessTokens(t *testing.T) {
	t.Parallel()
	// Authored, nonfunctional compact tokens. First-party APIs can issue JWE
	// tokens; direct encryption legitimately leaves the encrypted-key part empty.
	for _, token := range []string{
		"eyJhbGciOiJub25lIn0.cGF5bG9hZA.c2lnbmF0dXJl",
		"eyJhbGciOiJSU0EifQ.a2V5.aXY.Y2lwaGVydGV4dA.dGFn",
		"eyJhbGciOiJkaXIifQ..aXY.Y2lwaGVydGV4dA.dGFn",
	} {
		raw, err := json.Marshal(map[string]any{"Future": map[string]string{"Value": token}, "MigrationStatus": "RequiresAdminAttention"})
		if err != nil {
			t.Fatal("could not encode authored fixture")
		}
		got, err := fixtureJSON(raw, nil)
		if err != nil || bytes.Contains(got, []byte(token)) {
			t.Fatal("compact access token retained in response fixture")
		}
		var value struct {
			Future          struct{ Value string }
			MigrationStatus string
		}
		if json.Unmarshal(got, &value) != nil || value.Future.Value != "fixture-token" || value.MigrationStatus != "RequiresAdminAttention" {
			t.Fatal("fixture token replacement or unrelated status changed")
		}
	}
}

func TestUnitResponseFixtureRedactsUPNsPhonesAddressesAndTenantIDs(t *testing.T) {
	t.Parallel()
	tenant := "8e1a2b3c-4d5e-4f60-8a7b-9c0d1e2f3a4b"
	raw := []byte(`{"UserPrincipalName":"alice@contoso.example","TelephoneNumber":"+442071234567","LineUri":"tel:+14255550123;ext=1","Notes":"call +33123456789 now",` +
		`"ClientIpAddress":"203.0.113.77","SourceIp":"2a01:111:f400::1","Version":"1.0.0.0","TenantId":"` + tenant + `","Owned":"+15555550100"}`)
	got, err := fixtureJSON(raw, map[string]string{tenant: "00000000-0000-4000-8000-0000000000aa"})
	if err != nil {
		t.Fatal(err)
	}
	for _, private := range []string{"alice", "contoso", "442071234567", "14255550123", "33123456789", "203.0.113.77", "2a01:111", tenant} {
		if bytes.Contains(got, []byte(private)) {
			t.Fatalf("private fixture value %q retained", private)
		}
	}
	var fields map[string]string
	if json.Unmarshal(got, &fields) != nil {
		t.Fatal("redacted fixture is not an object of strings")
	}
	if fields["Version"] != "1.0.0.0" || fields["Owned"] != "+15555550100" || fields["TenantId"] != "00000000-0000-4000-8000-0000000000aa" {
		t.Fatal("public version, reserved number or tenant placeholder changed")
	}
	if !strings.HasPrefix(fields["ClientIpAddress"], "192.0.2.") || !strings.HasPrefix(fields["SourceIp"], "2001:db8::") ||
		!strings.HasPrefix(fields["LineUri"], "tel:+1555") || !strings.HasSuffix(fields["LineUri"], ";ext=1") {
		t.Fatal("addresses or telephone URI were not mapped to documentation values")
	}
	again, err := fixtureJSON(raw, map[string]string{tenant: "00000000-0000-4000-8000-0000000000aa"})
	if err != nil || !bytes.Equal(got, again) {
		t.Fatal("redaction is not deterministic")
	}
}

func TestUnitResponseFixturePreservesJSONTypesAndRedactsPrivateValues(t *testing.T) {
	t.Parallel()
	raw := []byte(`{"Identity":"Global","Description":null,"XmlRoot":{"name":"TeamsFilesPolicy"},"Values":[false,null,9007199254740993,1.00],"TurnItInApiKey":"private-key-value","ContentPin":"123456","Contact":"operator@tenant.example","Uri":"https://private.example/file?sig=private-value"}`)
	got, err := fixtureJSON(raw, nil)
	if err != nil || !bytes.Contains(got, []byte("9007199254740993")) || !bytes.Contains(got, []byte("1.00")) {
		t.Fatal("response numeric values changed")
	}
	for _, private := range []string{"private-key-value", "123456", "operator@tenant.example", "private.example", "private-value"} {
		if bytes.Contains(got, []byte(private)) {
			t.Fatal("private fixture value retained")
		}
	}
	if !bytes.Contains(got, []byte(`"Identity": "Global"`)) || !bytes.Contains(got, []byte(`"Description": null`)) {
		t.Fatal("public identity or null changed")
	}
	if !bytes.Contains(got, []byte(`"name": "TeamsFilesPolicy"`)) {
		t.Fatal("technical schema name changed")
	}
	for _, invalid := range []string{`{"a":1,"a":2}`, `{} {}`, `{"a":`} {
		if _, err := fixtureJSON([]byte(invalid), nil); err == nil {
			t.Fatal("invalid/ambiguous JSON fixture accepted")
		}
	}
}

func TestUnitResponseFixturePreservesCaseVariantMemberOrder(t *testing.T) {
	t.Parallel()
	raw := []byte(`{"allowEmailIntoChannel":false,"AllowEmailIntoChannel":true}`)
	got, err := fixtureJSON(raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	var original, sanitized struct{ AllowEmailIntoChannel bool }
	if json.Unmarshal(raw, &original) != nil || json.Unmarshal(got, &sanitized) != nil || original != sanitized {
		t.Fatal("fixture changed case-insensitive last-value decoding")
	}
}

func TestUnitResponseFixturePreservesScopedIdentityRelationship(t *testing.T) {
	t.Parallel()
	for _, id := range []string{"11111111-1111-4111-8111-111111111111", "private-record"} {
		t.Run(id, func(t *testing.T) {
			raw := []byte(`{"Identity":"Global/` + id + `","Id":"` + id + `"}`)
			got, err := fixtureJSON(raw, nil)
			var value struct{ Identity, Id string }
			if err != nil || json.Unmarshal(got, &value) != nil || value.Identity != "Global/"+value.Id {
				t.Fatal("fixture broke scoped identity/ID relationship")
			}
		})
	}
}

func TestUnitResponseFixtureRedactsConfiguredLabelsAndURLFragments(t *testing.T) {
	t.Parallel()
	raw := []byte(`{"BrandedDisplayName":"private-value","LabelForAllowedAcsUsers":"private-value","Branding":{"Name":"private-value","Label":"private-value"},"Uri":"https://private.example/file#access_token=private-value","XmlRoot":{"name":"TeamsFilesPolicy"}}`)
	got, err := fixtureJSON(raw, nil)
	if err != nil || bytes.Contains(got, []byte("private-value")) {
		t.Fatal("private label or URL fragment retained")
	}
	if !bytes.Contains(got, []byte("TeamsFilesPolicy")) {
		t.Fatal("technical schema name changed")
	}
}

func TestUnitResponseFixtureRedactsCompactAudioID(t *testing.T) {
	t.Parallel()
	const privateID = "123456781234412381231234567890ab"
	raw, err := fixtureJSON([]byte(`{"AudioFileId":"`+privateID+`"}`), nil)
	if err != nil || bytes.Contains(raw, []byte(privateID)) {
		t.Fatal("private audio ID retained")
	}
	var value struct {
		ID string `json:"AudioFileId"`
	}
	if json.Unmarshal(raw, &value) != nil || len(value.ID) != 32 {
		t.Fatal("compact ID representation changed")
	}
	again, err := fixtureJSON(raw, nil)
	if err != nil || !bytes.Equal(again, raw) {
		t.Fatal("sanitized fixture is not stable")
	}
}

func TestUnitResponseFixtureRedactsMediaGroupID(t *testing.T) {
	t.Parallel()
	const private = "tenantglobal123456781234412381231234567890ab"
	raw, err := fixtureJSON([]byte(`{"GroupId":"`+private+`"}`), nil)
	if err != nil || bytes.Contains(raw, []byte("123456781234412381231234567890ab")) {
		t.Fatal("tenant-derived media group ID retained")
	}
	again, err := fixtureJSON(raw, nil)
	if err != nil || !bytes.Equal(again, raw) {
		t.Fatal("sanitized fixture is not stable")
	}
}

func TestUnitResponseFixtureKeepsOwnedTemplateSelectorsConsistent(t *testing.T) {
	t.Parallel()
	raw := []byte(`{"name":"owned-template","displayName":"owned-template","channel":{"id":"General","displayName":"General"},"other":{"name":"private-name"}}`)
	value, err := fixtureJSON(raw, map[string]string{"owned-template": "fixture-template"})
	if err != nil || !bytes.Contains(value, []byte(`"name": "fixture-template"`)) || !bytes.Contains(value, []byte(`"displayName": "fixture-template"`)) || !bytes.Contains(value, []byte(`"id": "General"`)) || !bytes.Contains(value, []byte(`"displayName": "General"`)) || bytes.Contains(value, []byte("private-name")) {
		t.Fatal("template selector consistency or private-name redaction changed")
	}
}

func TestUnitResponseFixtureRedactsDirectoryAddressAndContact(t *testing.T) {
	t.Parallel()
	raw := []byte(`{"objectId":"11111111-1111-4111-8111-111111111111","displayName":"private-name","city":"private-city","street":"private-street","postalCode":"private-postcode","state":"private-state","telephoneNumber":"+15555550123","mailNickname":"private-alias","userPrincipalName":"private-upn","verifiedDomains":[{"name":"private.example","status":"Verified"}],"sipDomains":["private.example"],"countryLetterCode":"GB"}`)
	got, err := fixtureJSON(raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, private := range []string{"11111111-1111-4111-8111-111111111111", "private-name", "private-city", "private-street", "private-postcode", "private-state", "+15555550123", "private-alias", "private-upn", "private.example"} {
		if bytes.Contains(got, []byte(private)) {
			t.Fatalf("private directory value retained: %s", private)
		}
	}
	if !bytes.Contains(got, []byte(`"status": "Verified"`)) || !bytes.Contains(got, []byte(`"countryLetterCode": "GB"`)) {
		t.Fatal("public directory state changed")
	}
	again, err := fixtureJSON(got, nil)
	if err != nil || !bytes.Equal(again, got) {
		t.Fatal("sanitized fixture is not stable")
	}
}

func TestUnitHolidayResponseFixtureScrubsOwnedIdentitiesAndPreservesDateStrings(t *testing.T) {
	t.Parallel()
	raw := []byte(`{"HolidayVisualizationRecords":[{"Name":"msteams-sdk-private-fixed","Identity":"Tag:msteams-sdk-private-attendant","ScheduleId":"11111111-1111-4111-8111-111111111111","CallFlow":{"Id":"22222222-2222-4222-8222-222222222222"},"DateTimeRanges":[{"Start":"01/01/2027 00:00","End":"02/01/2027 00:00"}]}]}`)
	replacements := map[string]string{
		"msteams-sdk-private-fixed":            "msteams-sdk-fixture-fixed",
		"msteams-sdk-private-attendant":        "msteams-sdk-fixture-attendant",
		"11111111-1111-4111-8111-111111111111": "00000000-0000-4000-8000-000000000005",
		"22222222-2222-4222-8222-222222222222": "00000000-0000-4000-8000-000000000006",
	}
	got, err := fixtureJSON(raw, replacements)
	if err != nil {
		t.Fatal("holiday fixture sanitization failed")
	}
	for original := range replacements {
		if bytes.Contains(got, []byte(original)) {
			t.Fatal("holiday fixture retained an owned identity")
		}
	}
	if !bytes.Contains(got, []byte(`"Start": "01/01/2027 00:00"`)) || !bytes.Contains(got, []byte(`"End": "02/01/2027 00:00"`)) {
		t.Fatal("holiday fixture changed date-format diagnostic evidence")
	}
	WriteResponseFixtureWhen(t, false, "../not-allowed", "invalid", nil, nil)
}
