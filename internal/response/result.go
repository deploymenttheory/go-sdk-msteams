// Package response contains result models for backend wire envelopes.
package response

import (
	"encoding/json"
	"reflect"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

// Property describes a required, non-null property in a backend envelope.
type Property[T any] struct {
	Name  string
	Value T
}

func (r *Property[T]) UnmarshalJSON(raw []byte) error {
	if err := client.DecodeProperty(raw, r.Name, &r.Value); err != nil {
		return err
	}
	value := reflect.ValueOf(r.Value)
	if value.Kind() == reflect.Slice {
		for i := 0; i < value.Len(); i++ {
			item := value.Index(i)
			if item.Kind() == reflect.Pointer && item.IsNil() {
				return client.ErrDecode
			}
		}
	}
	return nil
}
func (r *Property[T]) UnmarshalEmptyResponse() error { return client.ErrDecode }

// Text retains a buffered text response without applying JSON string decoding.
type Text string

func (r *Text) UnmarshalResponse(response *resty.Response) error {
	*r = Text(response.Bytes())
	return nil
}

// JSON accepts any nonempty valid JSON value and allows an empty receipt.
type JSON struct{ Raw json.RawMessage }

func (r *JSON) UnmarshalJSON(raw []byte) error { r.Raw = append(r.Raw[:0], raw...); return nil }
