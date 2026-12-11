package batchdeployment

import (
	"resty.dev/v3"
)

type getByIdResponse struct{ Value *Status }

func (decodedWire *getByIdResponse) UnmarshalResponse(response *resty.Response) (err error) {
	decodedWire.Value = &Status{Text: string(response.Bytes())}
	return nil
}
