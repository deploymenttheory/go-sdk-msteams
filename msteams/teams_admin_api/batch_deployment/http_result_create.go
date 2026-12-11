package batchdeployment

import (
	"encoding/json"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

type createResponse struct{ Value *Submission }

func (decodedWire *createResponse) UnmarshalResponse(response *resty.Response) (err error) {
	var value Submission
	if json.Unmarshal(response.Bytes(), &value) != nil || json.Unmarshal(response.Bytes(), &value.RawFields) != nil || value.RawFields == nil {
		decodedWire.Value = nil
		return client.ErrDecode
	}
	if value.InstanceID == nil || strings.TrimSpace(*value.InstanceID) == "" {
		decodedWire.Value = &value
		return client.ErrDecode
	}
	decodedWire.Value = &value
	return nil
}
