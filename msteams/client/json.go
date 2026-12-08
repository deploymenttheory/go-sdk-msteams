package client

import "encoding/json"

// DecodeFields decodes a typed object and retains its complete wire fields.
// value must point to an alias without a recursive UnmarshalJSON method.
func DecodeFields(raw []byte, value any, fields *map[string]json.RawMessage) error {
	if json.Unmarshal(raw, value) != nil || json.Unmarshal(raw, fields) != nil || *fields == nil {
		return ErrDecode
	}
	return nil
}

// DecodeProperty decodes a required non-null property of a JSON object. Resource
// models remain responsible for validating the property's contents.
func DecodeProperty(raw []byte, name string, result any) error {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields == nil {
		return ErrDecode
	}
	value, ok := fields[name]
	if !ok || string(value) == "null" || json.Unmarshal(value, result) != nil {
		return ErrDecode
	}
	return nil
}
