package teamsadminapi

import (
	"encoding/json"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
)

// GrantActionResult preserves one pinned ConfigAPI GrantActionStatus. Result is
// service text, not an instruction to retry the whole operation.
type GrantActionResult struct {
	ID     string `json:"id"`
	State  string `json:"state"`
	Result string `json:"result"`
}

// BatchPolicyResult preserves counts and returned per-user outcomes from a batch
// policy operation. Missing userState means details were not supplied, not that
// there were no affected users. Summary and detail requests remain resource-owned.
type BatchPolicyResult struct {
	OperationID     string              `json:"operationId"`
	OverallStatus   string              `json:"overallStatus"`
	CompletedCount  *int                `json:"completedCount"`
	ErrorCount      *int                `json:"errorCount"`
	NotStartedCount *int                `json:"notStartedCount"`
	InProgressCount *int                `json:"inProgressCount"`
	Users           []GrantActionResult `json:"userState"`
}

func (GrantActionResult) String() string     { return "msteams batch user result (redacted)" }
func (r GrantActionResult) GoString() string { return r.String() }
func (BatchPolicyResult) String() string     { return "msteams batch policy result (redacted)" }
func (r BatchPolicyResult) GoString() string { return r.String() }

// DecodeBatchPolicyResult returns server status, counts and per-user outcomes.
// Failed and future status values remain data for the caller to interpret.
func DecodeBatchPolicyResult(body []byte) (BatchPolicyResult, error) {
	var result BatchPolicyResult
	if json.Unmarshal(body, &result) != nil || result.OperationID == "" {
		return result, client.ErrDecode
	}
	seen := make(map[string]bool, len(result.Users))
	for _, item := range result.Users {
		id := strings.ToLower(item.ID)
		if id == "" || seen[id] {
			return result, client.ErrDecode
		}
		seen[id] = true
	}
	return result, nil
}
