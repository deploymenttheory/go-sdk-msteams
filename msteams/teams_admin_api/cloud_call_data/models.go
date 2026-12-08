package cloudcalldata

import (
	"encoding/json"
	"errors"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
)

// ErrResponse identifies an undeclared successful HTTP status.
var ErrResponse = errors.New("unexpected cloud call data connection response")

// Connection is one returned cloud call data connection model. Token is the
// credential an on-premises deployment uses to upload call data; it is secret
// and never printed by String/GoString. RawFields keeps the complete object.
type Connection struct {
	Token     *string                    `json:"Token"`
	RawFields map[string]json.RawMessage `json:"-"`
}

func (v *Connection) UnmarshalJSON(raw []byte) error {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields == nil {
		return client.ErrDecode
	}
	value := Connection{RawFields: fields}
	// Generated FromJson is case-sensitive and treats a non-string Token as null.
	// Keep the complete object as a native read snapshot rather than dropping it.
	if token, ok := fields["Token"]; ok {
		var text *string
		if json.Unmarshal(token, &text) == nil {
			value.Token = text
		}
	}
	*v = value
	return nil
}

func (Connection) String() string     { return "cloud call data connection (redacted)" }
func (v Connection) GoString() string { return v.String() }
