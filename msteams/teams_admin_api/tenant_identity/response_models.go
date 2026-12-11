package tenantidentity

import (
	"encoding/json"
)

type requestDecodedGroupNode struct{ Value map[string]json.RawMessage }

func (r *requestDecodedGroupNode) UnmarshalJSON(raw []byte) error {
	value, err := groupNode(raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *requestDecodedGroupNode) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }
