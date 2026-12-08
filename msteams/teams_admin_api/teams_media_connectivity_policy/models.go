// Package teamsmediaconnectivitypolicy manages compiled Teams media connectivity policy.
package teamsmediaconnectivitypolicy

import (
	"encoding/json"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

var ErrInput = policy.ErrInput

// Policy preserves nullable known settings and an owned complete snapshot.
// The source DirectConnection string remains opaque and nullable.
type Policy struct {
	Identity         *string                    `json:"Identity"`
	DirectConnection *string                    `json:"DirectConnection"`
	RawFields        map[string]json.RawMessage `json:"-"`
	RawJSON          json.RawMessage            `json:"-"`
}

func (p *Policy) UnmarshalJSON(raw []byte) error {
	type snapshot Policy
	var next snapshot
	if json.Unmarshal(raw, &next) != nil || json.Unmarshal(raw, &next.RawFields) != nil || next.RawFields == nil {
		return client.ErrDecode
	}
	next.RawJSON = append(json.RawMessage(nil), raw...)
	*p = Policy(next)
	return nil
}
func (p Policy) MarshalJSON() ([]byte, error) {
	if p.RawJSON != nil {
		return append([]byte(nil), p.RawJSON...), nil
	}
	type snapshot Policy
	return json.Marshal(snapshot(p))
}
func (Policy) String() string     { return "media connectivity policy (redacted)" }
func (p Policy) GoString() string { return p.String() }

// Settings distinguishes omission, explicit null and bound empty values.
// The pinned setter binds DirectConnection as an opaque string with no enum.
type Settings struct {
	DirectConnection policy.Field[string] `json:"DirectConnection,omitzero"`
}

// CreateRequest carries optional settings for one compiled New POST.
type CreateRequest struct {
	Settings
	policy.Controls
}

// UpdateRequest selects settings for a single PATCH using the supplied identity.
type UpdateRequest struct {
	Settings
	policy.Controls
}

func (Settings) String() string     { return "media connectivity policy settings (redacted)" }
func (p Settings) GoString() string { return p.String() }
