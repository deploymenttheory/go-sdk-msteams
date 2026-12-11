package resourceaccounts

import (
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

type getByIdResponse struct{ Value *ApplicationInstance }

func (decodedWire *getByIdResponse) UnmarshalResponse(response *resty.Response) (err error) {
	if values, err := decodeInstances(response.Bytes()); err == nil {
		if len(values) != 1 {
			decodedWire.Value = nil
			return client.ErrDecode
		}
		decodedWire.Value = values[0]
		return nil
	}
	value, err := decodeInstance(response.Bytes())
	if err != nil {
		decodedWire.Value = nil
		return err
	}
	decodedWire.Value = value
	return nil
}
