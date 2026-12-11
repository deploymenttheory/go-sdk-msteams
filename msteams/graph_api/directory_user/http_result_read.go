package directoryuser

import (
	"encoding/json"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

type readResponse struct{ Value *User }

func (decodedWire *readResponse) UnmarshalResponse(response *resty.Response) (err error) {
	var value *User
	if len(response.Bytes()) != 0 {
		var decoded User
		if json.Unmarshal(response.Bytes(), &decoded) != nil {
			decodedWire.Value = nil
			return client.ErrDecode
		}
		value = &decoded
	}
	if response.StatusCode() == 202 {
		decodedWire.Value = value
		return ErrPending
	}
	if value == nil {
		decodedWire.Value = nil
		return client.ErrDecode
	}
	decodedWire.Value = value
	return nil
}
