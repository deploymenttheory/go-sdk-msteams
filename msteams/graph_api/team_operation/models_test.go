package teamoperation_test

import (
	"encoding/json"
	"testing"

	operation "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team_operation"
)

func TestUnitResourcePreservesNullZeroAndMissingFields(t *testing.T) {
	t.Parallel()
	var v operation.Operation
	if json.Unmarshal([]byte(`{"id":"fixture","error":null,"attemptsCount":0,"status":"future"}`), &v) != nil || v.Error != nil || v.AttemptsCount == nil || *v.AttemptsCount != 0 || string(v.RawFields["error"]) != "null" {
		t.Fatal("null or zero state was lost")
	}
	if _, exists := v.RawFields["operationType"]; exists {
		t.Fatal("missing operation type was invented")
	}
}
