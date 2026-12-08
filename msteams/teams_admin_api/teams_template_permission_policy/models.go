// Package teamstemplatepermissionpolicy manages Teams template permission policies.
package teamstemplatepermissionpolicy

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

var ErrInput = policy.ErrInput

// HiddenTemplate follows the pinned Id setter. Missing Id remains distinct
// from an explicit null setter.
type HiddenTemplate struct {
	Identity  *string                    `json:"Identity"`
	ID        *string                    `json:"Id"`
	RawFields map[string]json.RawMessage `json:"-"`
	RawJSON   json.RawMessage            `json:"-"`
}

// Policy is a received snapshot. RawJSON retains repeated properties and wire
// order; RawFields exposes the last occurrence of each exact key for inspection.
// Mutation requests are separate and do not serialize this raw snapshot.
type Policy struct {
	Identity        *string                    `json:"Identity"`
	Description     *string                    `json:"Description"`
	HiddenTemplates []*HiddenTemplate          `json:"HiddenTemplates"`
	RawFields       map[string]json.RawMessage `json:"-"`
	RawJSON         json.RawMessage            `json:"-"`
}

func (v *HiddenTemplate) UnmarshalJSON(raw []byte) error {
	var value HiddenTemplate
	fields, e := policyrp.Object(raw, func(key string, body json.RawMessage) error {
		switch strings.ToLower(key) {
		case "identity":
			if json.Unmarshal(body, &value.Identity) != nil {
				return client.ErrDecode
			}
		case "id":
			if json.Unmarshal(body, &value.ID) != nil || value.ID == nil {
				return client.ErrDecode
			}
		}
		return nil
	})
	if e != nil {
		return e
	}
	value.RawFields = fields
	value.RawJSON = append(json.RawMessage(nil), raw...)
	*v = value
	return nil
}
func (v HiddenTemplate) MarshalJSON() ([]byte, error) {
	if v.RawJSON != nil {
		return append([]byte(nil), v.RawJSON...), nil
	}
	type plain HiddenTemplate
	return json.Marshal(plain(v))
}
func (v *Policy) UnmarshalJSON(raw []byte) error {
	value := Policy{HiddenTemplates: []*HiddenTemplate{}}
	fields, err := policyrp.Object(raw, func(key string, body json.RawMessage) error {
		switch strings.ToLower(key) {
		case "identity":
			return json.Unmarshal(body, &value.Identity)
		case "description":
			return json.Unmarshal(body, &value.Description)
		case "hiddentemplates":
			if !bytes.Equal(bytes.TrimSpace(body), []byte("null")) {
				var items []*HiddenTemplate
				if json.Unmarshal(body, &items) != nil {
					return client.ErrDecode
				}
				value.HiddenTemplates = append(value.HiddenTemplates, items...)
			}
		}
		return nil
	})
	if err != nil {
		return client.ErrDecode
	}
	value.RawFields = fields
	value.RawJSON = append(json.RawMessage(nil), raw...)
	*v = value
	return nil
}
func (v Policy) MarshalJSON() ([]byte, error) {
	if v.RawJSON != nil {
		return append([]byte(nil), v.RawJSON...), nil
	}
	type plain Policy
	value := plain(v)
	if value.HiddenTemplates == nil {
		value.HiddenTemplates = []*HiddenTemplate{}
	}
	return json.Marshal(value)
}
func (Policy) String() string             { return "Teams template permission policy (redacted)" }
func (v Policy) GoString() string         { return v.String() }
func (HiddenTemplate) String() string     { return "hidden team template (redacted)" }
func (v HiddenTemplate) GoString() string { return v.String() }
