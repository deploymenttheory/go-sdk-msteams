package appcatalog

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/go-resty/resty/v2"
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
	if err := s.ready(ctx); err != nil {
		return nil, nil, err
	}
	if !validID(id) || value.Package == nil {
		return nil, nil, ErrInput
	}
	if err := s.delegatedVersionMode(); err != nil {
		return nil, nil, err
	}
	review := false
	request := client.Request{Method: http.MethodPost, Path: path(id, "appDefinitions"), Header: headers(), Replay: client.ReplayNever}
	if value.RequiresReview != nil {
		review = *value.RequiresReview
		request.Query = url.Values{"requiresReview": {strconv.FormatBool(review)}}
	}
	response, err := s.scope.Upload(ctx, request, io.NopCloser(bytes.NewReader(value.Package)), zipType, int64(max(1, len(value.Package))), nil)
	if err != nil {
		return nil, response, err
	}
	expected := http.StatusNoContent
	if review {
		expected = http.StatusCreated
	}
	if response.StatusCode() != expected {
		return nil, response, ErrResponse
	}
	if !review {
		return nil, response, nil
	}
	var definition *AppDefinition
	if json.Unmarshal(response.Body(), &definition) != nil || definition == nil {
		return nil, response, client.ErrDecode
	}
	if definition.ID == nil || strings.TrimSpace(*definition.ID) == "" {
		return definition, response, client.ErrDecode
	}
	return definition, response, nil
}

func (s *Service) delegatedVersionMode() error {
	info, err := s.scope.Session().Info()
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
	if err := s.ready(ctx); err != nil {
		return nil, err
	}
	if !validID(id) || !validID(definitionID) {
		return nil, ErrInput
	}
	if err := s.delegatedVersionMode(); err != nil {
		return nil, err
	}
	response, err := s.scope.Do(ctx, client.Request{Method: http.MethodDelete, Path: path(id, "appDefinitions", definitionID), Header: headers(), Replay: client.ReplayNever}, nil)
	if err != nil {
		return response, err
	}
	if response.StatusCode() != http.StatusNoContent {
		return response, ErrResponse
	}
	return response, nil
}
