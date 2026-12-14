package policyrp

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/response"
	"resty.dev/v3"
)

// Create submits the compiled POST and reads the policy back on an empty success.
func (s *Resource[T]) Create(
	ctx context.Context,
	name, command string,
	body map[string]json.RawMessage,
	list func(context.Context) ([]*T, *resty.Response, error),
	getByID func(context.Context, string) (*T, *resty.Response, error),
) (*T, *resty.Response, error) {
	var result *T
	receipt, err := s.NewRequest(ctx).SetHeader("X-MS-CmdletName", command).SetBody(body).SetResult(&result).Execute(http.MethodPost, name)
	if err != nil {
		result = nil
	}
	return response.ReadCreated(ctx, result, receipt, err, name, list, s.listIdentity, getByID)
}

func (s *Resource[T]) listIdentity(value *T) string {
	if value != nil {
		if id := s.identity(value); id != nil {
			return *id
		}
	}
	return ""
}
