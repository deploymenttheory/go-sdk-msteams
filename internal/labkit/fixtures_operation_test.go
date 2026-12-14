package labkit

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestUnitResponseFixtureRedactsOpaqueOperationReferenceAcrossReceiptAndRead(t *testing.T) {
	t.Parallel()
	const opaque = "private-operation:opaque/path~not-a-guid"
	const fixed = "00000000-0000-4000-8000-000000000030"
	replacements := map[string]string{opaque: fixed}
	for _, raw := range [][]byte{
		[]byte(`{"OperationId":"` + opaque + `"}`),
		[]byte(`{"operationId":"` + opaque + `","overallStatus":"Future","errorCount":0,"Future":false}`),
	} {
		sanitized, err := fixtureJSON(raw, replacements)
		if err != nil || bytes.Contains(sanitized, []byte(opaque)) {
			t.Fatal("opaque operation identifier survived capture")
		}
		var value struct {
			OperationID string `json:"operationId"`
		}
		if json.Unmarshal(sanitized, &value) != nil || value.OperationID != fixed {
			t.Fatal("receipt/read operation references diverged")
		}
	}
}
