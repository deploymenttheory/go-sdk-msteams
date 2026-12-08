package client_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
)

func TestUnitSharedObjectDecodingRetainsPresenceAndUnknownFields(t *testing.T) {
	t.Parallel()
	var value struct {
		Known *bool `json:"known"`
	}
	var fields map[string]json.RawMessage
	if err := client.DecodeFields([]byte(`{"known":false,"nullable":null,"future":{"value":1}}`), &value, &fields); err != nil {
		t.Fatal(err)
	}
	if value.Known == nil || *value.Known || string(fields["nullable"]) != "null" || string(fields["future"]) != `{"value":1}` {
		t.Fatal("object fields lost")
	}
	for _, body := range []string{"", `null`, `[]`, `{"known":`, `{"known":"invalid"}`} {
		var out struct {
			Known *bool `json:"known"`
		}
		var raw map[string]json.RawMessage
		if !errors.Is(client.DecodeFields([]byte(body), &out, &raw), client.ErrDecode) {
			t.Fatalf("invalid object accepted: %q", body)
		}
	}
}

func TestUnitRequiredPropertyDistinguishesEmptyArrayFromMissingAndNull(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		body  string
		valid bool
	}{{`{"items":[]}`, true}, {`{"items":["one"]}`, true}, {`{}`, false}, {`{"items":null}`, false}, {`null`, false}, {`[]`, false}, {`{"items":42}`, false}, {`{"items":[]`, false}} {
		var values []string
		err := client.DecodeProperty([]byte(tc.body), "items", &values)
		if tc.valid {
			if err != nil || values == nil {
				t.Fatalf("valid array lost: %v", err)
			}
		} else if !errors.Is(err, client.ErrDecode) {
			t.Fatalf("invalid property accepted: %q", tc.body)
		}
	}
}
