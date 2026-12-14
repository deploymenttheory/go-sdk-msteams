package policyrp

import (
	"bytes"
	"encoding/json"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
)

// Object retains raw fields while visiting properties in wire order. Individual
// models own case matching and setter/coercion rules, including repeated keys.
func Object(raw []byte, visit func(string, json.RawMessage) error) (map[string]json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields == nil {
		return nil, client.ErrDecode
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	if _, err := d.Token(); err != nil {
		return nil, client.ErrDecode
	}
	for d.More() {
		key, err := d.Token()
		if err != nil {
			return nil, client.ErrDecode
		}
		name, ok := key.(string)
		if !ok {
			return nil, client.ErrDecode
		}
		var body json.RawMessage
		if d.Decode(&body) != nil || visit(name, body) != nil {
			return nil, client.ErrDecode
		}
	}
	return fields, nil
}
