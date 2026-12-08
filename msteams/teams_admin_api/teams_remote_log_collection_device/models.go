// Package teamsremotelogcollectiondevice manages the compiled Teams remote log
// collection device records. Each record asks a user's Teams client to upload
// diagnostic logs until its expiry.
package teamsremotelogcollectiondevice

import (
	"encoding/json"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

// ErrInput identifies local validation failures raised before any I/O.
var ErrInput = policy.ErrInput

// Device is one remote log collection request. Identity is Global/{Id}; the
// service requires DeviceId and UserId to be GUIDs and ExpireAfter to be an
// ISO 8601 UTC time. RawFields keeps every received property.
type Device struct {
	Identity    *string                    `json:"Identity"`
	ID          *string                    `json:"Id"`
	DeviceID    *string                    `json:"DeviceId"`
	UserID      *string                    `json:"UserId"`
	ExpireAfter *string                    `json:"ExpireAfter"`
	RawFields   map[string]json.RawMessage `json:"-"`
}

func (d *Device) UnmarshalJSON(raw []byte) error {
	type plain Device
	var value plain
	if json.Unmarshal(raw, &value) != nil || json.Unmarshal(raw, &value.RawFields) != nil || value.RawFields == nil {
		return client.ErrDecode
	}
	*d = Device(value)
	return nil
}

// String redacts the user and device identifiers.
func (Device) String() string     { return "remote log collection device (redacted)" }
func (d Device) GoString() string { return d.String() }

// Settings preserves omitted, explicit null and empty values for Set.
type Settings struct {
	DeviceID    policy.Field[string] `json:"DeviceId,omitzero"`
	UserID      policy.Field[string] `json:"UserId,omitzero"`
	ExpireAfter policy.Field[string] `json:"ExpireAfter,omitzero"`
}

// CreateRequest carries all three required settings for a caller-selected identity.
type CreateRequest struct {
	Settings
	policy.Controls
}
type UpdateRequest struct {
	Settings
	policy.Controls
}

func (v CreateRequest) complete() bool {
	device, d := v.DeviceID.Value()
	user, u := v.UserID.Value()
	expiry, e := v.ExpireAfter.Value()
	return d && u && e && device != "" && user != "" && expiry != ""
}
func fields(v Settings) (map[string]json.RawMessage, error) { return policyrp.Fields(v) }
func (v Device) MarshalJSON() ([]byte, error) {
	if v.RawFields != nil {
		return json.Marshal(v.RawFields)
	}
	type plain Device
	return json.Marshal(plain(v))
}
