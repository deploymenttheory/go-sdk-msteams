// Package provisioningdiagnostics wraps the module's internal provisioning,
// directory-sync, user-settings and hosted-migration diagnostics. These are
// Microsoft support (SelfHost, Torus and OCE) operations: tenant
// administrator credentials are denied, and several actions resynchronize,
// rehome or move users. Callers must own the decision to send them.
package provisioningdiagnostics

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"resty.dev/v3"
)

const (
	tenantRoute   = "Teams.Tenant"
	internalRoute = "Teams.InternalSupport"
)

// Service composes the bound ConfigAPI backend with lazy forest discovery.
// OCE operations use the bound backend directly, without discovery.
type Service struct {
	client *configapi.Client
	base   client.ServiceClient
}

// NewService performs no I/O. Pass the backend bound to ConfigAPI's audience.
func NewService(base client.Client) *Service {
	base = client.Ensure(base)

	generated := configapi.New(base)
	return &Service{client: generated, base: client.NewServiceClient(generated.Base())}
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

// validBody accepts the JSON text the module forwards from its string Body
// parameters. The transport sends it compacted.
func validBody(body json.RawMessage) bool {
	return len(bytes.TrimSpace(body)) != 0 && json.Valid(body)
}

func accepted(response *resty.Response, statuses []int) bool {
	for _, status := range statuses {
		if response != nil && response.StatusCode() == status {
			return true
		}
	}
	return false
}

// decodeList decodes a JSON array of objects, rejecting null and null items.
func decodeList[T any](raw []byte) ([]*T, error) {
	var values []*T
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

func decodeObject[T any](raw []byte) (*T, error) {
	var value *T
	if json.Unmarshal(raw, &value) != nil || value == nil {
		return nil, client.ErrDecode
	}
	return value, nil
}

// GetDirectoryDiagnosticData reads Business Voice Directory table entities
// (Get-CsBusinessVoiceDirectoryDiagnosticData).
func (s *Service) GetDirectoryDiagnosticData(ctx context.Context, query DirectoryDiagnosticQuery) ([]*DirectoryDiagnosticEntity, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Segment(query.Table) || !identifier.Segment(query.Region) || !identifier.Segment(query.PartitionKey) || (query.RowKey != nil && !identifier.Text(*query.RowKey)) {
		return nil, nil, ErrInput
	}
	values := url.Values{}
	if query.RowKey != nil {
		values.Set("rowKey", *query.RowKey)
	}
	if query.ResultSize != nil {
		values.Set("resultSize", strconv.FormatInt(int64(*query.ResultSize), 10))
	}
	var decodedResult2 decodeListResult[DirectoryDiagnosticEntity]

	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments([]string{"Teams.Cpc",
		"bvdDiagnosticData",

		query.
			Table, query.Region, query.PartitionKey}...).SetQueryValues(
		values,
	).SetHeaders(configapi.CommandHeaders("Get-CsBusinessVoiceDirectoryDiagnosticData")).SetResult(&decodedResult2).
		Execute(http.MethodGet, "")

	if err != nil {
		return nil, response, err
	}
	entities := decodedResult2.Value

	if err != nil {
		return nil, response, err
	}
	return entities, response, nil
}

func optionalQuery(values url.Values, name, value string) bool {
	if value == "" {
		return true
	}
	values.Set(name, value)
	return identifier.Text(value)
}

// ListObjectChangelog reads MAS object change history
// (Get-CsMasObjectChangelog).
func (s *Service) ListObjectChangelog(ctx context.Context, query ObjectChangelogQuery) ([]*ChangelogItem, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	values := url.Values{}
	if !optionalQuery(values, "Identity", query.Identity) || !optionalQuery(values, "SchemaNames", query.SchemaName) || !optionalQuery(values, "Versions", query.Version) {
		return nil, nil, ErrInput
	}
	var decodedResult3 decodeListResult[ChangelogItem]

	response, err := s.client.NewRequest(ctx).SetPathSegments([]string{tenantRoute, "GetMASObjectChangelog"}...).
		SetQueryValues(values).
		SetHeaders(configapi.
			CommandHeaders("Get-CsMasObjectChangelog")).
		SetResult(&decodedResult3).
		Execute(http.MethodGet, "")

	if err != nil {
		return nil, response, err
	}
	items := decodedResult3.Value

	if err != nil {
		return nil, response, err
	}
	return items, response, nil
}

// ListVersionedSchemaData reads versioned MAS schema documents
// (Get-CsMasVersionedSchemaData). Each item keeps every service field, as the
// module outputs each item's properties unchanged.
func (s *Service) ListVersionedSchemaData(ctx context.Context, query VersionedSchemaQuery) ([]map[string]json.RawMessage, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	values := url.Values{}
	if !identifier.Text(query.SchemaName) || !optionalQuery(values, "SchemaName", query.SchemaName) || !optionalQuery(values, "Identity", query.Identity) || !optionalQuery(values, "Versions", query.Version) {
		return nil, nil, ErrInput
	}
	var decodedWire0 listVersionedSchemaDataResponse
	response, err := s.client.NewRequest(ctx).SetPathSegments([]string{tenantRoute,
		"GetSchemaDataFromMAS",
	}...).SetQueryValues(values).SetHeaders(configapi.CommandHeaders("Get-CsMasVersionedSchemaData")).SetResult(&decodedWire0).Execute(http.MethodGet, "")

	return decodedWire0.Value, response, err
}

func settingPath(tenantID, userID string, name ...string) ([]string, bool) {
	if !identifier.Segment(tenantID) || !identifier.Segment(userID) {
		return nil, false
	}
	return append([]string{"Teams.UserSettings", "api", "v1", "tenant", tenantID, "user", userID, "setting"}, name...), true
}

// GetUserSetting reads one user setting from the user settings service
// (Get-CsUssUserSettings) and returns the response text.
func (s *Service) GetUserSetting(ctx context.Context, tenantID, userID, name string) (string, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return "", nil, err
	}

	path, ok := settingPath(tenantID, userID)
	if !ok || !identifier.Text(name) {
		return "", nil, ErrInput
	}
	var result string
	response, err := s.client.NewRequest(ctx).SetPathSegments(path...).SetQueryValues(url.Values{
		"name": {name}}).SetHeaders(configapi.CommandHeaders("Get-CsUssUserSettings")).SetResult(&result).Execute(http.MethodGet, "")

	return result, response, err
}

// SetUserSetting patches one user setting (Set-CsUssUserSettings) with a JSON
// body and returns the response text. It is never replayed automatically.
func (s *Service) SetUserSetting(ctx context.Context, tenantID, userID, name string, body json.RawMessage) (string, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return "", nil, err
	}

	path, ok := settingPath(tenantID, userID, name)
	if !ok || !identifier.Segment(name) || !validBody(body) {
		return "", nil, ErrInput
	}
	var result string
	response, err := s.client.NewRequest(ctx).SetPathSegments(path...).SetHeaders(configapi.
		CommandHeaders("Set-CsUssUserSettings")).SetBody(body).SetResult(&result).Execute(http.
		MethodPatch,

		"")

	return result, response, err
}

// InvokeCustomHandlerCallback runs a management operation on a provisioning
// custom handler instance (Invoke-CsCustomHandlerCallBackNgtprov). The result
// keeps every service field.
func (s *Service) InvokeCustomHandlerCallback(ctx context.Context, request CustomHandlerCallbackRequest) (map[string]json.RawMessage, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	values := url.Values{"id": {request.ID}, "operation": {string(request.Operation)}}
	if !identifier.Text(request.ID) || !identifier.Text(string(request.Operation)) || !optionalQuery(values, "eventname", request.EventName) {
		return nil, nil, ErrInput
	}
	var decodedWire10 invokeCustomHandlerCallbackResponse
	response, err := s.client.NewRequest(ctx).SetPathSegments([]string{tenantRoute,
		"CustomHandlerCallback",
	}...).SetQueryValues(values).SetHeaders(configapi.CommandHeaders("Invoke-CsCustomHandlerCallBackNgtprov")).SetResult(&decodedWire10).Execute(http.MethodPost, "")

	return decodedWire10.Value, response, err
}

// InvokeCustomHandler starts a provisioning custom handler
// (Invoke-CsCustomHandlerNgtprov). It is never replayed automatically.
func (s *Service) InvokeCustomHandler(ctx context.Context, payload CustomHandlerPayload) (*CustomHandlerResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}
	var decodedResult4 decodeObjectResult[CustomHandlerResult]

	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments([]string{tenantRoute,
		"CustomHandler",
	}...).
		SetHeaders(configapi.CommandHeaders("Invoke-CsCustomHandlerNgtprov")).SetBody(payload).SetResult(&decodedResult4).
		Execute(http.MethodPost, "")

	if err != nil {
		return nil, response, err
	}
	result := decodedResult4.Value

	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// SyncDirectObjects asks provisioning to resynchronize directory objects
// (Invoke-CsDirectObjectSync). Set IsValidationRequest to validate without
// syncing. It is never replayed automatically.
func (s *Service) SyncDirectObjects(ctx context.Context, request DirectObjectSyncRequest) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	return s.client.NewRequest(ctx).SetPathSegments([]string{internalRoute,
		"ProvisioningOperations",

		"DsRequest"}...).SetHeaders(configapi.CommandHeaders("Invoke-CsDirectObjectSync")).SetBody(request).Execute(http.MethodPost, "")

}

// SyncMsodsObjects asks the tenant service to resynchronize objects from the
// directory (Invoke-CsMsodsSync). Set IsValidationRequest to validate without
// syncing. It is never replayed automatically.
func (s *Service) SyncMsodsObjects(ctx context.Context, request MsodsSyncRequest) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !identifier.Text(request.TenantID) || !identifier.Text(request.ObjectClass) {
		return nil, ErrInput
	}
	return s.client.NewRequest(ctx).SetPathSegments([]string{tenantRoute,
		"MsodsSync",
	}...,
	).SetHeaders(configapi.CommandHeaders("Invoke-CsMsodsSync")).
		SetBody(request).Execute(http.MethodPost, "")

}

// RehomeUser moves a user to another home (Invoke-CsRehomeuser) with the JSON
// body the caller supplies. It is never replayed automatically.
func (s *Service) RehomeUser(ctx context.Context, userID string, body json.RawMessage) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !identifier.Segment(userID) || !validBody(body) {
		return nil, ErrInput
	}
	return s.client.NewRequest(ctx).SetPathSegments([]string{"Teams.User",
		"RehomeUser",

		userID, "moveUser"}...).SetHeaders(configapi.CommandHeaders(
		"Invoke-CsRehomeuser",
	)).SetBody(body).Execute(http.MethodPost, "")

}

// SetTenantUserBackfill publishes a tenant user backfill operation
// (Set-CsTenantUserBackfill). It is never replayed automatically.
func (s *Service) SetTenantUserBackfill(ctx context.Context, operation string, body json.RawMessage) (*OperationResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Text(operation) || !validBody(body) {
		return nil, nil, ErrInput
	}
	var decodedResult5 decodeObjectResult[OperationResult]

	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments([]string{internalRoute,
		"SetBackfillToPubsub",
	}...).SetQueryValues(url.Values{"operation": {operation}}).SetHeaders(configapi.
		CommandHeaders("Set-CsTenantUserBackfill")).SetBody(body).SetResult(&decodedResult5).
		Execute(http.MethodPost, "")

	if err != nil {
		return nil, response, err
	}
	result := decodedResult5.Value

	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}
