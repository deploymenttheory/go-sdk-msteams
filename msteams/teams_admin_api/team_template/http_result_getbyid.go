package teamtemplate

import (
	"encoding/json"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

type getByIdResponse struct{ Value *Template }

func (decodedWire *getByIdResponse) UnmarshalResponse(response *resty.Response) (err error) {
	fields, ok := object(response.Bytes())
	if !ok {
		decodedWire.Value = nil
		return client.ErrDecode
	}
	var value Template
	if json.Unmarshal(fields["value"], &value) != nil || value.RawFields == nil {
		decodedWire.Value = nil
		return client.ErrDecode
	}
	decodedWire.Value = &value
	return nil
}
