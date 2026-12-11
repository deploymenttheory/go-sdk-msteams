package teamsartifact

import (
	"net/http"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

type listChildrenResponse struct{ Value *ChildrenPage }

func (decodedWire *listChildrenResponse) UnmarshalResponse(response *resty.Response) (err error) {
	if response.StatusCode() != http.StatusOK {
		decodedWire.Value = nil
		return client.ErrPageStatus
	}
	page, err := client.DecodeCollection[DriveItem](response.Bytes(), "value", "@odata.nextLink")
	if err != nil {
		decodedWire.Value = nil
		return err
	}
	decodedWire.Value = &ChildrenPage{Items: page.Items, NextLink: page.Next}
	return nil
}
