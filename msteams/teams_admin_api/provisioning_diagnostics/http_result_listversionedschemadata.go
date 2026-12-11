package provisioningdiagnostics

import (
	"encoding/json"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

type listVersionedSchemaDataResponse struct{ Value []map[string]json.RawMessage }

func (decodedWire *listVersionedSchemaDataResponse) UnmarshalResponse(response *resty.Response) (err error) {
	var items []map[string]json.RawMessage
	if json.Unmarshal(response.Bytes(), &items) != nil || items == nil {
		decodedWire.Value = nil
		return client.ErrDecode
	}
	for _, item := range items {
		if item == nil {
			decodedWire.Value = nil
			return client.ErrDecode
		}
	}
	decodedWire.Value = items
	return nil
}
