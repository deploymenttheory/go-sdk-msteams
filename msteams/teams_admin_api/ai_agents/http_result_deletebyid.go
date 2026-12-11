package aiagents

import (
	"resty.dev/v3"
)

type deleteByIdResponse struct{}

func (decodedWire *deleteByIdResponse) UnmarshalResponse(response *resty.Response) (err error) {
	if _, err = generatedNode(response.Bytes()); err != nil {
		return err
	}
	return nil
}
