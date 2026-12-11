package teamtemplate

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

type deleteByIdResponse struct{}

func (decodedWire *deleteByIdResponse) UnmarshalResponse(response *resty.Response) (err error) {
	if response.StatusCode() == http.StatusOK && len(bytes.TrimSpace(response.Bytes())) != 0 && !json.Valid(response.Bytes()) {
		return client.ErrDecode
	}
	return nil
}
