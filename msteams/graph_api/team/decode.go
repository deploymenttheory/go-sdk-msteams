package team

import "github.com/deploymenttheory/go-sdk-msteams/msteams/client"

func (*Team) UnmarshalEmptyResponse() error { return client.ErrDecode }

func (*ListPage) UnmarshalEmptyResponse() error { return client.ErrDecode }

func (p *ListPage) UnmarshalJSON(body []byte) error {
	page, err := decodePage(body)
	if err != nil {
		return err
	}
	*p = ListPage{Items: page.Items, NextLink: page.Next}
	return nil
}

func decodePage(body []byte) (client.PageContent[Team], error) {
	return client.DecodeCollection[Team](body, "value", "@odata.nextLink")
}
