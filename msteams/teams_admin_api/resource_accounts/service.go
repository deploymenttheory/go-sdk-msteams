// Package resourceaccounts manages Teams resource accounts (application
// instances): the accounts that give auto attendants and call queues their
// identity, and their associations with those configurations.
//
// Resource accounts are created with New-CsOnlineApplicationInstance and are
// Entra ID users; the module has no remove cmdlet, so deletion is a directory
// operation outside this package.
package resourceaccounts

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"unicode"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"
	wire "github.com/deploymenttheory/go-sdk-msteams/msteams/internal/response"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"resty.dev/v3"
)

const (
	platform     = "Teams.PlatformService"
	voiceApps    = "Teams.VoiceApps"
	instances    = "ApplicationInstances"
	associations = "applicationinstanceassociations"
)

// Service composes the bound ConfigAPI backend with lazy forest discovery.
type Service struct{ client client.ServiceClient }

// NewService performs no I/O. Pass the backend bound to ConfigAPI's audience.
func NewService(base client.Client) *Service {
	base = client.Ensure(base)
	return &Service{client: client.NewServiceClient(configapi.New(base))}
}

// guid parses the forms .NET Guid accepts for these parameters (32 digits,
// optionally hyphenated and braced) and returns the lowercase hyphenated form
// the module sends after binding a System.Guid.
func guid(value string) (string, bool) {

	text := strings.TrimSuffix(strings.TrimPrefix(value, "{"), "}")
	if len(text) != len(value) && len(text) != len(value)-2 {
		return "", false
	}
	if len(text) == 36 {
		if text[8] != '-' || text[13] != '-' || text[18] != '-' || text[23] != '-' {
			return "", false
		}
		text = strings.ReplaceAll(text, "-", "")
	}
	if len(text) != 32 {
		return "", false
	}
	if _, err := hex.DecodeString(text); err != nil {
		return "", false
	}
	text = strings.ToLower(text)
	return text[:8] + "-" + text[8:12] + "-" + text[12:16] + "-" + text[16:20] + "-" + text[20:], true
}

// optionalGUID normalizes a non-nil GUID pointer.
func optionalGUID(value *string) (*string, bool) {
	if value == nil {
		return nil, true
	}
	normalized, ok := guid(*value)
	return &normalized, ok
}

// encodeSipURI mirrors the module's EncodeSipUri helper used for association
// path identities.
func encodeSipURI(value string) string {
	return strings.NewReplacer(":", "[COLON]", ".", "[DOT]").Replace(value)
}

func decodeInstance(response []byte,

) (*ApplicationInstance, error) {
	var value ApplicationInstance
	if json.Unmarshal([]byte(response),

		&value) != nil {
		return nil, client.ErrDecode
	}
	return &value, nil
}

func decodeInstances(raw []byte) ([]*ApplicationInstance, error) {
	var values []*ApplicationInstance
	if json.Unmarshal(raw, &values) != nil || values == nil {
		return nil, client.ErrDecode
	}
	for _, value := range values {
		if value == nil {
			return nil, client.ErrDecode
		}
	}
	return values, nil
}

// envelope decodes a required object property from a voice apps response.
func envelope(raw []byte, name string, out any) error {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields == nil {
		return client.ErrDecode
	}
	value, ok := fields[name]
	if !ok || json.Unmarshal(value, out) != nil {
		return client.ErrDecode
	}
	return nil
}

func decodeResults(raw []byte) ([]*AssociationOperationResult, error) {
	var values []*AssociationOperationResult
	if envelope(raw, "AssociationOperationResults", &values) != nil || values == nil {
		return nil, client.ErrDecode
	}
	for _, value := range values {
		if value == nil {
			return nil, client.ErrDecode
		}
	}
	return values, nil
}

func pageQuery(options *ListOptions) url.Values {
	query := url.Values{}
	if options == nil {
		return query
	}
	if options.ResultSize != nil {
		query.Set("resultSize", strconv.FormatInt(int64(*options.ResultSize), 10))
	}
	if options.Skip != nil {
		query.Set("skip", strconv.FormatInt(int64(*options.Skip), 10))
	}
	return query
}

// List reads resource accounts (Get-CsOnlineApplicationInstance without
// Identity). Nil options read the service's default page.
func (s *Service) List(ctx context.Context, options *ListOptions) ([]*ApplicationInstance, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var decodedResponse7 requestDecodedDecodeInstances
	response, err := s.client.NewRequest(ctx).SetPathSegments([]string{platform, "v2", "Legacy", instances}...).SetQueryValues(pageQuery(options)).SetHeaders(configapi.CommandHeaders("Get-CsOnlineApplicationInstance")).SetResult(&decodedResponse7).Get("")
	if err != nil {
		return nil, response, err
	}
	values := decodedResponse7.Value
	if err != nil {
		return nil, response, err
	}
	return values, response, nil
}

// GetById reads one resource account by object ID or user principal name
// (Get-CsOnlineApplicationInstance -Identity). A missing account is an HTTP
// 404 API error. The service may answer with the account or a one-item array;
// both are accepted.
func (s *Service) GetById(ctx context.Context, identity string) (*ApplicationInstance, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Text(identity) {
		return nil, nil, ErrInput
	}

	var result instanceDetail
	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments([]string{platform,
		"v2", "Legacy",
		instances,
	}...).SetQueryValues(url.Values{"identity": {identity}}).SetHeaders(configapi.
		CommandHeaders("Get-CsOnlineApplicationInstance")).SetResult(&result).
		Get("")
	if err != nil {
		return nil, response, err
	}
	return (*ApplicationInstance)(&result), response, nil
}

// Search finds resource accounts by name (Find-CsOnlineApplicationInstance).
// No match is a non-nil empty slice.
func (s *Service) Search(ctx context.Context, request SearchRequest) ([]*SearchResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Text(request.SearchQuery) || (request.MaxResults != nil && *request.MaxResults < 0) {
		return nil, nil, ErrInput
	}
	query := url.Values{"SearchQuery": {request.SearchQuery}}
	if request.MaxResults != nil {
		query.Set("MaxResults", strconv.FormatInt(int64(*request.MaxResults), 10))
	}
	for name, value := range map[string]*bool{"ExactMatchOnly": request.ExactMatchOnly, "AssociatedOnly": request.AssociatedOnly, "UnAssociatedOnly": request.UnAssociatedOnly} {
		if value != nil {
			// .NET Boolean.ToString spelling.
			query.Set(name, map[bool]string{true: "True", false: "False"}[*value])
		}
	}
	decodedProperty1 := wire.Property[[]*SearchResult]{Name: "ApplicationInstances"}
	response, err := s.client.NewRequest(ctx).SetPathSegments([]string{voiceApps, "applicationinstances"}...).SetQueryValues(query).SetHeaders(configapi.CommandHeaders("Find-CsOnlineApplicationInstance")).SetResult(&decodedProperty1).Get("")
	if err != nil {
		return nil, response, err
	}
	values := decodedProperty1.Value
	if values == nil {
		return nil, response, client.ErrDecode
	}
	for _, value := range values {
		if value == nil {
			return nil, response, client.ErrDecode
		}
	}
	return values, response, nil
}

// Create creates a resource account (New-CsOnlineApplicationInstance). It is
// never replayed automatically; reconcile a lost response with GetById on the
// user principal name. The service rejects application (app-only) callers
// without directory write rights with HTTP 401.
func (s *Service) Create(ctx context.Context, request CreateRequest) (*ApplicationInstance, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	app, ok := optionalGUID(request.ApplicationID)
	if !ok || !identifier.Text(request.UserPrincipalName) || (request.DisplayName != nil && strings.ContainsFunc(*request.DisplayName, unicode.IsControl)) {
		return nil, nil, ErrInput
	}
	body := map[string]any{"userPrincipalName": request.UserPrincipalName}
	if app != nil {
		body["applicationId"] = *app
	}
	if request.DisplayName != nil {
		body["displayName"] = *request.DisplayName
	}
	var decodedResult33 decodeInstanceResult

	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments([]string{platform,
		"v2", instances,
	}...).SetHeaders(configapi.CommandHeaders("New-CsOnlineApplicationInstance")).
		SetBody(body).SetResult(&decodedResult33).
		Post("")
	return wire.ReadCreatedWith(ctx, decodedResult33.Value, response, err, func(ctx context.Context) (*ApplicationInstance, error) {
		account, _, err := s.GetById(ctx, request.UserPrincipalName)
		return account, err
	})
}

// optionalResult decodes an account when the service returned a body.
func optionalResult(response []byte,

) (*ApplicationInstance, error) {
	if len(strings.TrimSpace(string([]byte(response)))) == 0 {
		return nil, nil
	}
	return decodeInstance([]byte(response))
}

// UpdateById changes a resource account (Set-CsOnlineApplicationInstance).
// identity is the object ID or user principal name. The result is nil when the
// service returns no body.
func (s *Service) UpdateById(ctx context.Context, identity string, request UpdateRequest) (*ApplicationInstance, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	app, appOK := optionalGUID(request.ApplicationID)
	acs, acsOK := optionalGUID(request.AcsResourceID)
	if !appOK || !acsOK || !identifier.Segment(identity) {
		return nil, nil, ErrInput
	}
	body := map[string]string{}
	if app != nil {
		body["applicationId"] = *app
	}
	if request.DisplayName != nil {
		body["displayName"] = *request.DisplayName
	}
	if request.OnpremPhoneNumber != nil {
		body["onpremPhoneNumber"] = *request.OnpremPhoneNumber
	}
	if acs != nil {
		body["acsResourceId"] = *acs
	}
	var decodedResult34 optionalResultResult

	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments([]string{platform,
		"v2", instances,
		identity,
	}...).SetHeaders(configapi.CommandHeaders("Set-CsOnlineApplicationInstance")).SetBody(body).SetResult(&decodedResult34).
		Patch("")
	if err != nil {
		return nil, response, err
	}
	value := decodedResult34.Value

	if err != nil {
		return nil, response, err
	}
	return value, response, nil
}

// UpdateTelephoneNumberById is Set-CsOnlineVoiceApplicationInstance. A nil
// telephoneNumber omits the property. The service now rejects this operation
// as deprecated in favour of phone number assignment; the method exists for
// parity and surfaces that HTTP 400 as an API error.
func (s *Service) UpdateTelephoneNumberById(ctx context.Context, identity string, telephoneNumber *string) (*ApplicationInstance, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Segment(identity) {
		return nil, nil, ErrInput
	}
	body := map[string]string{}
	if telephoneNumber != nil {
		body["telephoneNumber"] = *telephoneNumber
	}
	var decodedResult35 optionalResultResult

	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments([]string{platform,
		"v2", instances,
		identity,

		"telephoneNumber"}...).SetHeaders(configapi.CommandHeaders("Set-CsOnlineVoiceApplicationInstance")).SetBody(body).SetResult(&decodedResult35).
		Patch("")
	if err != nil {
		return nil, response, err
	}
	value := decodedResult35.Value

	if err != nil {
		return nil, response, err
	}
	return value, response, nil
}

// SyncById asks the service to synchronize a resource account from the
// directory into the voice platform (Sync-CsOnlineApplicationInstance).
// objectID is the account's object ID GUID.
func (s *Service) SyncById(ctx context.Context, objectID string, request SyncRequest) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	id, idOK := guid(objectID)
	app, appOK := optionalGUID(request.ApplicationID)
	acs, acsOK := optionalGUID(request.AcsResourceID)
	if !idOK || !appOK || !acsOK {
		return nil, ErrInput
	}
	query := url.Values{}
	if app != nil {
		query.Set("applicationId", *app)
	}
	if acs != nil {
		query.Set("acsResourceId", *acs)
	}
	return s.client.NewRequest(ctx).SetPathSegments([]string{platform, "v2", instances, id, "sync"}...).SetQueryValues(query).SetHeaders(configapi.CommandHeaders("Sync-CsOnlineApplicationInstance")).Post("")
}

// GetAssociationById reads the association of one resource account
// (Get-CsOnlineApplicationInstanceAssociation). A resource account without an
// association is an HTTP 404 API error.
func (s *Service) GetAssociationById(ctx context.Context, identity string) (*Association, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Segment(identity) {
		return nil, nil, ErrInput
	}
	decodedProperty2 := wire.Property[*Association]{Name: "ApplicationInstanceAssociation"}
	response, err := s.client.NewRequest(ctx).SetPathSegments([]string{voiceApps, associations, encodeSipURI(identity)}...).SetHeaders(configapi.CommandHeaders("Get-CsOnlineApplicationInstanceAssociation")).SetResult(&decodedProperty2).Get("")
	if err != nil {
		return nil, response, err
	}
	value := decodedProperty2.Value
	if value == nil {
		return nil, response, client.ErrDecode
	}
	return value, response, nil
}

// GetAssociationStatusById reads the provisioning status of a resource
// account's association (Get-CsOnlineApplicationInstanceAssociationStatus).
// An unknown account is reported by the service as HTTP 200 with a failed
// StatusRecord, not as an HTTP error.
func (s *Service) GetAssociationStatusById(ctx context.Context, identity string) (*StatusRecord, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Segment(identity) {
		return nil, nil, ErrInput
	}
	decodedProperty3 := wire.Property[*StatusRecord]{Name: "StatusRecord"}
	response, err := s.client.NewRequest(ctx).SetPathSegments([]string{voiceApps, associations, identity, "status"}...).SetHeaders(configapi.CommandHeaders("Get-CsOnlineApplicationInstanceAssociationStatus")).SetResult(&decodedProperty3).Get("")
	if err != nil {
		return nil, response, err
	}
	value := decodedProperty3.Value
	if value == nil {
		return nil, response, client.ErrDecode
	}
	return value, response, nil
}

// CreateAssociations associates resource accounts with an auto attendant or
// call queue (New-CsOnlineApplicationInstanceAssociation). It returns one result
// per account; per-account failures are reported in each StatusRecord with
// HTTP 200, not as an error. It is never replayed automatically.
func (s *Service) CreateAssociations(ctx context.Context, request AssociationRequest) ([]*AssociationOperationResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if len(request.EndpointIDs) == 0 || !identifier.Text(request.ConfigurationID) || !identifier.Text(request.ConfigurationType) ||
		(request.CallPriority != nil && (*request.CallPriority < 0 || *request.CallPriority > 5)) {
		return nil, nil, ErrInput
	}
	for _, id := range request.EndpointIDs {
		if !identifier.Text(id) {
			return nil, nil, ErrInput
		}
	}
	body := map[string]any{"EndpointsIds": request.EndpointIDs, "ConfigurationId": request.ConfigurationID, "ConfigurationType": request.ConfigurationType}
	if request.CallPriority != nil {
		body["CallPriority"] = int32(*request.CallPriority)
	}
	var decodedResponse8 requestDecodedDecodeResults
	response, err := s.client.NewRequest(ctx).SetPathSegments([]string{voiceApps, associations}...).SetHeaders(configapi.CommandHeaders("New-CsOnlineApplicationInstanceAssociation")).SetBody(body).SetResult(&decodedResponse8).Post("")
	if err != nil {
		return nil, response, err
	}
	values := decodedResponse8.Value
	if err != nil {
		return nil, response, err
	}
	return values, response, nil
}

// DeleteAssociationById removes one resource account's association. The
// module's Remove-CsOnlineApplicationInstanceAssociation sends one such request
// per identity. A missing association is reported in the StatusRecord with
// HTTP 200.
func (s *Service) DeleteAssociationById(ctx context.Context, identity string) ([]*AssociationOperationResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Segment(identity) {
		return nil, nil, ErrInput
	}
	var decodedResponse9 requestDecodedDecodeResults
	response, err := s.client.NewRequest(ctx).SetPathSegments([]string{voiceApps, associations, encodeSipURI(identity)}...).SetHeaders(configapi.CommandHeaders("Remove-CsOnlineApplicationInstanceAssociation")).SetResult(&decodedResponse9).Delete("")
	if err != nil {
		return nil, response, err
	}
	values := decodedResponse9.Value
	if err != nil {
		return nil, response, err
	}
	return values, response, nil
}
