package teamtemplate

import (
	"encoding/json"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

type listResponse struct{ Value *ListResult }

func (decodedWire *listResponse) UnmarshalResponse(response *resty.Response) (err error) {
	fields, ok := object(response.Bytes())
	if !ok {
		decodedWire.Value = nil
		return client.ErrDecode
	}
	items := []TemplateSummary{}
	if json.Unmarshal(fields["value"], &items) != nil || items == nil {
		decodedWire.Value = nil
		return client.ErrDecode
	}
	diagnostics := response.Header().Values("X-Teams-TemplateSvc-Diagnostics")
	incomplete := false
	for _, value := range diagnostics {
		if strings.Contains(strings.ToLower(value), "templatesretrievalfailure") {
			incomplete = true
		}
	}
	decodedWire.Value = &ListResult{Items: items, IsIncomplete: incomplete, Diagnostics: diagnostics, RawFields: fields}
	return nil
}
