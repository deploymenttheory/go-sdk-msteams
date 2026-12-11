package team

import (
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
)

type requestDecodedDecodePage struct{ Value client.PageContent[Team] }

func (r *requestDecodedDecodePage) UnmarshalJSON(raw []byte) error {
	value, err := decodePage(raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *requestDecodedDecodePage) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }

type requestDecodedDecodeTeam struct{ Value *Team }

func (r *requestDecodedDecodeTeam) UnmarshalJSON(raw []byte) error {
	value, err := decodeTeam(raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *requestDecodedDecodeTeam) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }
