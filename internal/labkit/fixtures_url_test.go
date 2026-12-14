package labkit

import (
	"bytes"
	"encoding/json"
	"net/url"
	"strings"
	"testing"
)

func TestUnitResponseFixtureSanitizesEmbeddedCompactURLPathIDs(t *testing.T) {
	t.Parallel()
	const privateID = "123456781234412381231234567890ab"
	const reservedID = "00000000000040008000000000000001"
	for _, path := range []string{"/tenantglobal" + privateID + "/" + reservedID + "/" + privateID, "/tenantglobal/" + strings.ToUpper(privateID) + "/" + privateID, "/tenantglobal/%31" + privateID[1:] + "/" + privateID} {
		raw, _ := json.Marshal(map[string]string{"DownloadUri": "https://private.example" + path + "?sig=private-signature#private-fragment"})
		got, err := fixtureJSON(raw, nil)
		if err != nil {
			t.Fatal(err)
		}
		var value map[string]string
		if json.Unmarshal(got, &value) != nil {
			t.Fatal("invalid URL fixture")
		}
		parsed, err := url.Parse(value["DownloadUri"])
		if err != nil {
			t.Fatal("sanitized URL invalid")
		}
		if strings.Contains(strings.ToLower(parsed.Path), privateID) || strings.Contains(value["DownloadUri"], "private-") {
			t.Fatal("private compact ID or URL secret retained")
		}
		pieces := strings.Split(parsed.Path, "/")
		last := pieces[len(pieces)-1]
		if !fixtureCompactAudioPattern.MatchString(last) {
			t.Fatal("embedded ID lost reserved compact32 shape")
		}
		for _, piece := range pieces[1:] {
			piece = strings.TrimPrefix(piece, "tenantglobal")
			if piece != "" && piece != reservedID && piece != last {
				t.Fatal("same compact ID did not receive one deterministic path replacement")
			}
		}
		if strings.Contains(path, reservedID) && !strings.Contains(parsed.Path, "/"+reservedID+"/") {
			t.Fatal("reserved audio placeholder changed")
		}
		if parsed.Host != "fixture.example.invalid" || parsed.Fragment != "" || parsed.Query().Get("sig") != "fixture-value" {
			t.Fatal("existing URL privacy transformations changed")
		}
		again, err := fixtureJSON(raw, nil)
		if err != nil || !bytes.Equal(got, again) {
			t.Fatal("URL path sanitization is not deterministic")
		}
	}
}
