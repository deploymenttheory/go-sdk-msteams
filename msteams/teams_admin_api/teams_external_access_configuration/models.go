// Package teamsexternalaccessconfiguration manages the compiled TeamsExternalAccessConfiguration ConfigAPI resource.
package teamsexternalaccessconfiguration

import (
	"bytes"
	"encoding/json"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

var ErrInput = policy.ErrInput

// Configuration retains nullable/omitted/future wire fields. RawFields is authoritative;
// native reads do not materialize defaults from the PowerShell CLR constructor.
type Configuration struct {
	Identity                *string                    `json:"Identity"`
	BlockExternalUserAccess *bool                      `json:"BlockExternalUserAccess"`
	BlockedUsers            []string                   `json:"BlockedUsers"`
	RawFields               map[string]json.RawMessage `json:"-"`
}

func (v *Configuration) UnmarshalJSON(data []byte) error {
	type snapshot Configuration
	var value snapshot
	if json.Unmarshal(data, &value) != nil || json.Unmarshal(data, &value.RawFields) != nil || value.RawFields == nil {
		return client.ErrDecode
	}
	if bytes.Equal(bytes.TrimSpace(value.RawFields["BlockedUsers"]), []byte("null")) {
		return client.ErrDecode
	}
	*v = Configuration(value)
	return nil
}
func (v Configuration) MarshalJSON() ([]byte, error) {
	if v.RawFields != nil {
		return json.Marshal(v.RawFields)
	}
	type snapshot Configuration
	return json.Marshal(snapshot(v))
}
func (Configuration) String() string {
	return "compiled TeamsExternalAccessConfiguration snapshot (redacted)"
}
func (v Configuration) GoString() string { return v.String() }

// Fields preserves omitted/null/value scalar binding for sparse request bodies.
type Fields struct {
	BlockExternalUserAccess policy.Field[bool] `json:"BlockExternalUserAccess,omitzero"`
}

// Settings contains fully materialized request arrays. A nil list pointer omits
// the property; policy.Strings() sends an explicit empty array.
type Settings struct {
	Fields
	BlockedUsers *policy.StringList `json:"BlockedUsers,omitempty"`
}

type UpdateRequest struct {
	Settings
	policy.Controls
}
