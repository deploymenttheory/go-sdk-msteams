package provisioningdiagnostics

import (
	"encoding/json"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

type invokeCustomHandlerCallbackResponse struct{ Value map[string]json.RawMessage }

func (decodedWire *invokeCustomHandlerCallbackResponse) UnmarshalResponse(response *resty.Response) (err error) {
	var result map[string]json.RawMessage
	if json.Unmarshal(response.Bytes(), &result) != nil || result == nil {
		decodedWire.Value = nil
		return client.ErrDecode
	}
	decodedWire.Value = result
	return nil
}
