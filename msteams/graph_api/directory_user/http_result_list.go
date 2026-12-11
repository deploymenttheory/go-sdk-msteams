package directoryuser

import (
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

type listResponse struct{ Value *ListPage }

func (decodedWire *listResponse) UnmarshalResponse(response *resty.Response) (err error) {
	page, err := client.DecodeCollection[User](response.Bytes(), "value", "@odata.nextLink")
	if err != nil {
		decodedWire.Value = nil
		return err
	}
	decodedWire.Value = &ListPage{Items: page.Items, NextLink: page.Next}
	return nil
}
