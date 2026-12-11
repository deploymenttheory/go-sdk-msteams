package aiagents

import (
	"context"
	"encoding/json"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/serviceprofile"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"net/http"
	"net/url"
	"resty.dev/v3"
	"strconv"
	"strings"
)

type queryPlatformAgentsResponse struct{ Value *QueryResult }

func (decodedWire *queryPlatformAgentsResponse) UnmarshalResponse(response *resty.Response) (err error) {
	fields, err := generatedNode(response.Bytes())
	if err != nil {
		decodedWire.Value = nil
		return err
	}
	if fields == nil {
		decodedWire.Value = nil
		return nil
	}
	var value QueryResult
	if json.Unmarshal(response.Bytes(), &value) != nil {
		decodedWire.Value = nil
		return client.ErrDecode
	}
	decodedWire.Value = &value
	return nil
}
