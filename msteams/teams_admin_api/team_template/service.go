package teamtemplate

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"unicode"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	wire "github.com/deploymenttheory/go-sdk-msteams/msteams/internal/response"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"resty.dev/v3"
)

// ErrResponse identifies an undeclared successful HTTP status. Error responses
// preserve their actual status through Error and the shared client.APIError.
var ErrResponse = client.ErrResponse

// Error adds the template error envelope to the shared classified HTTP error.
// Envelope is nil for an empty/malformed/non-object error body. Raw bytes remain
// in the returned Resty response; formatting this error never prints them.
type Error struct {
	APIError *client.APIError
	Envelope *ErrorEnvelope
}

func (e *Error) Error() string {
	if e == nil || e.APIError == nil {
		return "team template request failed"
	}
	return e.APIError.Error()
}

func (e *Error) Unwrap() error {
	if e == nil || e.APIError == nil {
		return nil
	}
	return e.APIError
}

// Value receivers also redact copied error values, as in client.APIError.
func (e Error) String() string   { return (&e).Error() }
func (e Error) GoString() string { return (&e).Error() }

// Service composes the bound ConfigAPI backend with lazy forest discovery.
type Service struct{ client client.ServiceClient }

// NewService performs no I/O. Pass the backend bound to ConfigAPI's audience.
// The root collection supplies a discovery adapter shared by its resources.
func NewService(base client.Client) *Service {
	base = client.Ensure(base)
	return &Service{client: client.NewServiceClient(&templateClient{base: configapi.New(base)})}
}

func validPart(value string) bool {

	if value == "" || strings.ContainsRune(value, '\\') || strings.ContainsFunc(value, unicode.IsControl) {
		return false
	}
	// Match the shared route guard before discovery can acquire credentials.
	for _, part := range strings.Split(value, "/") {
		if part == "." || part == ".." {
			return false
		}
	}
	return true
}

// GetById treats the returned @odata.id as opaque data and escapes it once as a
// complete path segment. It never follows a URL from the template object.
func (s *Service) GetById(ctx context.Context, odataID string) (*Template, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !validPart(odataID) {
		return nil, nil, ErrInput
	}
	result := wire.Property[*Template]{Name: "value"}
	response, err := s.client.NewRequest(ctx).
		SetPathSegments([]string{"Teams.Templates",

			odataID}...).SetHeaders(configapi.CommandHeaders("Get-CsTeamTemplate")).SetResult(&result).Execute(http.MethodGet, "")

	return result.Value, response, err
}

// List reads the immediate value envelope. Nil options/locale use en-US; an
// explicitly blank locale is invalid rather than silently replacing a bound key.
// Locale selects Microsoft templates; tenant custom templates remain included.
// Check IsIncomplete and Diagnostics before treating the collection as complete.
func (s *Service) List(ctx context.Context, options *ListOptions) (*ListResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	locale := "en-US"
	if options != nil && options.PublicTemplateLocale != nil {
		locale = *options.PublicTemplateLocale
	}
	if strings.TrimSpace(locale) == "" || !validPart(locale) {
		return nil, nil, ErrInput
	}
	var result ListResult
	response, err := s.client.NewRequest(ctx).
		SetPathSegments([]string{"Teams.Templates",

			"api", "TeamTemplates", "v1.0", locale}...).SetHeaders(configapi.CommandHeaders("Get-CsTeamTemplateList")).SetResult(&result).Execute(http.MethodGet, "")

	if err != nil {
		return nil, response, err
	}
	return &result, response, nil
}

// Create adds the General channel on a copy. An empty 201 triggers a list by
// locale and a detail read by the matching tenant template's OData ID.
func (s *Service) Create(ctx context.Context, locale string, definition Definition) (*TemplateSummary, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !validPart(locale) {
		return nil, nil, ErrInput
	}
	response, err := s.client.NewRequest(ctx).
		SetPathSegments([]string{"Teams.Templates",

			"api", "TeamTemplates", "v1.0", "Tenant", locale}...).SetHeaders(configapi.
		CommandHeaders("New-CsTeamTemplate")).SetBody(withGeneral(definition)).Execute(http.
		MethodPost, "")

	if err != nil {
		return nil, response, err
	}
	summary, receipt, err := decodeSummary(response)
	return wire.ReadCreatedFromList(ctx, summary, receipt, err,
		func(ctx context.Context) ([]TemplateSummary, error) {
			if definition.DisplayName == nil || *definition.DisplayName == "" {
				return nil, client.ErrDecode
			}
			list, _, err := s.List(ctx, &ListOptions{PublicTemplateLocale: &locale})
			if err != nil {
				return nil, err
			}
			if list.IsIncomplete {
				return nil, client.ErrDecode
			}
			return list.Items, nil
		},
		func(item TemplateSummary) string {
			if item.Name == nil || *item.Name != *definition.DisplayName || item.ODataID == nil ||
				item.Scope == nil || !strings.EqualFold(*item.Scope, "Tenant") ||
				(definition.TemplateID != nil && (item.ID == nil || *item.ID != *definition.TemplateID)) {
				return ""
			}
			return *item.ODataID
		},
		func(ctx context.Context, id string) (*TemplateSummary, *resty.Response, error) {
			value, detail, err := s.GetById(ctx, id)
			if err != nil {
				return nil, detail, err
			}
			if value == nil || value.DisplayName == nil || *value.DisplayName != *definition.DisplayName {
				return nil, detail, client.ErrDecode
			}
			return &TemplateSummary{ID: value.ID, Name: value.DisplayName, ODataID: &id, Description: value.Description,
				Template: value, RawFields: value.RawFields}, detail, nil
		},
	)
}

// UpdateById sends the supplied flat definition as PUT. It performs no General
// channel insertion and never implicitly retries the mutation or polls a task.
func (s *Service) UpdateById(ctx context.Context, odataID string, definition Definition) (*TemplateSummary, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !validPart(odataID) {
		return nil, nil, ErrInput
	}
	response, err := s.client.NewRequest(ctx).
		SetPathSegments([]string{"Teams.Templates",

			odataID}...).SetHeaders(configapi.CommandHeaders("Update-CsTeamTemplate")).
		SetBody(definition).Execute(http.MethodPut, "")

	if err != nil {
		return nil, response, err
	}
	return decodeSummary(response)
}

// DeleteById accepts 200/204. A nonempty 200 Any payload remains in response.Body;
// a genuinely empty 204 succeeds. Malformed nonempty JSON preserves metadata and
// returns ErrDecode. This method never replays a deletion automatically.
func (s *Service) DeleteById(ctx context.Context, odataID string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !validPart(odataID) {
		return nil, ErrInput
	}
	var result json.RawMessage
	response, err := s.client.NewRequest(ctx).
		SetPathSegments([]string{"Teams.Templates",

			odataID}...).SetHeaders(configapi.CommandHeaders("Remove-CsTeamTemplate")).SetResult(&result).
		Execute(http.MethodDelete, "")

	return response, err
}

func decodeSummary(response *resty.Response) (*TemplateSummary, *resty.Response, error) {
	var value TemplateSummary
	if json.Unmarshal(response.Bytes(), &value) != nil || value.RawFields == nil {
		return nil, response, client.ErrDecode
	}
	return &value, response, nil
}

func withGeneral(definition Definition) Definition {
	for _, channel := range definition.Channels {
		if channel != nil && channel.DisplayName != nil && strings.EqualFold(*channel.DisplayName, "General") {
			return definition
		}
	}
	name, favorite := "General", true
	channels := make([]*Channel, len(definition.Channels), len(definition.Channels)+1)
	copy(channels, definition.Channels)
	definition.Channels = append(channels, &Channel{ID: &name, DisplayName: &name, IsFavoriteByDefault: &favorite})
	return definition
}
