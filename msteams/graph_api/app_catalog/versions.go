package appcatalog

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

// VersionRequest submits a new ZIP manifest for an existing organization app.
// RequiresReview nil leaves the query unset; a bound false is sent explicitly.
// The catalog-returned app ID is distinct from the manifest's external ID.
type VersionRequest struct {
	Package        []byte
	RequiresReview *bool
}

// AppDefinition is the version returned by a submission for review. A submitted
// publishing state is not approval. RawFields retains the complete response.
type AppDefinition struct {
	ID              *string                    `json:"id"`
	TeamsAppID      *string                    `json:"teamsAppId"`
	DisplayName     *string                    `json:"displayName"`
	Version         *string                    `json:"version"`
	PublishingState *string                    `json:"publishingState"`
	RawFields       map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the raw version properties alongside their typed values.
func (v *AppDefinition) UnmarshalJSON(raw []byte) error {
	type plain AppDefinition
	var value plain
	if json.Unmarshal(raw, &value) != nil || json.Unmarshal(raw, &value.RawFields) != nil || value.RawFields == nil {
		return client.ErrDecode
	}
	*v = AppDefinition(value)
	return nil
}

// SubmitVersion uploads to the documented Graph appDefinitions collection.
// It requires delegated organizational authentication; application mode fails
// before token acquisition. Graph remains authoritative for permissions/roles.
// A 204 returns a nil definition; a 201 decodes the submitted definition.
// Receipts survive unexpected statuses and decoding failures. No mutation is
// replayed, and no legacy PUT fallback or automatic polling is performed.
func (s *Service) SubmitVersion(ctx context.Context, id string, value VersionRequest) (*AppDefinition, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !validID(id) || value.Package == nil {
		return nil, nil, ErrInput
	}
	if err := s.delegatedVersionMode(); err != nil {
		return nil, nil, err
	}
	request := s.scope.NewRequest(ctx).SetPathSegments(path(id, "appDefinitions")...).SetHeaders(headers())
	if value.RequiresReview != nil {
		request.SetQueryParam("requiresReview", strconv.FormatBool(*value.RequiresReview))
	}
	var definition *AppDefinition
	review := value.RequiresReview != nil && *value.RequiresReview
	if review {
		request.SetResult(&definition)
	}
	response, err := request.Upload(http.MethodPost, "", io.NopCloser(bytes.NewReader(value.Package)), zipType, int64(max(1, len(value.Package))))
	if err != nil {
		return nil, response, err
	}

	if !review {
		return nil, response, nil
	}
	if definition == nil {
		return nil, response, client.ErrDecode
	}
	if definition.ID == nil || strings.TrimSpace(*definition.ID) == "" {
		return definition, response, client.ErrDecode
	}
	return definition, response, nil
}

// delegatedVersionMode checks that app version operations have a signed-in user.
func (s *Service) delegatedVersionMode() error {
	info, err := s.scope.Info()
	if err != nil {
		return err
	}
	if info.Mode != auth.Delegated {
		return auth.ErrUnsupportedOperationMode
	}
	return nil
}

// WithdrawVersion removes a submitted, not-yet-approved definition through the
// documented appDefinitions DELETE route. It never deletes the parent app as a
// fallback. Graph checks review state and authorization. Only HTTP 204 succeeds;
// the receipt survives failure, and the mutation is never replayed.
func (s *Service) WithdrawVersion(ctx context.Context, id, definitionID string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !validID(id) || !validID(definitionID) {
		return nil, ErrInput
	}
	if err := s.delegatedVersionMode(); err != nil {
		return nil, err
	}
	response, err := s.scope.NewRequest(ctx).SetPathSegments(path(id, "appDefinitions", definitionID)...).SetHeaders(headers()).Delete("")
	if err != nil {
		return response, err
	}

	return response, nil
}
