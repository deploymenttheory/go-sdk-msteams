package licensereport

import (
	"net/http"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

type readPageResponse[T any] struct{ Value *ListPage[T] }

func (decodedWire *readPageResponse[T]) UnmarshalResponse(response *resty.Response) (err error) {
	if response.StatusCode() != http.StatusOK {
		decodedWire.Value = nil
		return client.ErrPageStatus
	}
	page, err := client.DecodeCollection[T](response.Bytes(), "value", "@odata.nextLink")
	if err != nil {
		decodedWire.Value = nil
		return err
	}
	decodedWire.Value = &ListPage[T]{Items: page.Items, NextLink: page.Next}
	return nil
}
