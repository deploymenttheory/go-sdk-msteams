package targetinghierarchy

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
)

func TestUnitNativeOperationPreservesEveryStatusAndNullableField(t *testing.T) {
	t.Parallel()
	for _, status := range []string{"NotStarted", "Running", "Succeeded", "Failed", "UnknownFutureValue", "FutureStatus", "1", "Succeeded,Running"} {
		raw := []byte(`{"id":"operation","status":"` + status + `","fileName":null,"lastActionDateTime":"wire-time","future":false}`)
		var value HierarchyOperation
		if json.Unmarshal(raw, &value) != nil || value.Status == nil || *value.Status != status || value.Filename != nil || value.LastActionDateTime == nil || *value.LastActionDateTime != "wire-time" || string(value.RawFields["future"]) != "false" {
			t.Fatal("native status or nullable fields changed")
		}
	}
	var value RetailOperation
	if json.Unmarshal([]byte(`{"id":"operation","status":null,"filename":null,"lastUpdatedAt":"wire-time","future":[]}`), &value) != nil || value.Status != nil || value.Filename != nil || string(value.RawFields["future"]) != "[]" {
		t.Fatal("retail nullable/future fields changed")
	}
}

func TestUnitRetailErrorsDecodeExplicitlyWithoutChangingNativeData(t *testing.T) {
	t.Parallel()
	for _, message := range []string{"", "not-json", `[{"errorCode":"Fixture","description":"bad {x}","args":[{"x":"A"}],"future":null}]`} {
		raw, err := json.Marshal(map[string]any{"id": "operation", "status": "Failed", "errorDetails": map[string]any{"lastKnownStatus": "Ingesting", "errorMessage": message}})
		if err != nil {
			t.Fatal(err)
		}
		var value RetailOperation
		if json.Unmarshal(raw, &value) != nil {
			t.Fatal("native error text rejected")
		}
		decoded, err := value.DecodeErrors()
		if message == "not-json" {
			if !errors.Is(err, client.ErrDecode) {
				t.Fatal("malformed nested JSON accepted")
			}
		} else if err != nil {
			t.Fatal(err)
		} else if message != "" && (len(decoded) != 1 || decoded[0].Code == nil || *decoded[0].Code != "Fixture" || decoded[0].Args[0]["x"] != "A" || string(decoded[0].RawFields["future"]) != "null") {
			t.Fatal("typed nested errors lost")
		}
		if value.ErrorDetails == nil || value.ErrorDetails.ErrorMessage == nil || *value.ErrorDetails.ErrorMessage != message {
			t.Fatal("error decoding mutated the native resource")
		}
	}
}

func TestUnitHierarchyNativeNestedErrorDetailsAreRetained(t *testing.T) {
	t.Parallel()
	var value HierarchyOperation
	if json.Unmarshal([]byte(`{"id":"operation","status":"Future","error":{"message":"failure","details":[{"code":"Fixture","message":"bad {x}","arguments":{"x":"A"},"future":[]}]}}`), &value) != nil || value.Error == nil || len(value.Error.Details) != 1 || value.Error.Details[0].Arguments["x"] != "A" || string(value.Error.Details[0].RawFields["future"]) != "[]" {
		t.Fatal("native hierarchy error data lost")
	}
}
