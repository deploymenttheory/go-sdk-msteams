package appinstallation

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"unicode"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	wire "github.com/deploymenttheory/go-sdk-msteams/msteams/internal/response"
	"resty.dev/v3"
)

// Service owns no credentials and uses only the bound Graph backend.
type Service struct{ scope *client.Scope }

// NewService constructs a lazy resource without network activity.
func NewService(scope *client.Scope) *Service {
	scope = scope.Bind(client.Graph)

	return &Service{scope: scope}
}

func validID(value string) bool {
	return strings.TrimSpace(value) != "" && value != "." && value != ".." && !strings.ContainsAny(value, `/\`) && !strings.ContainsFunc(value, unicode.IsControl)
}

func (target Target) path(extra ...string) ([]string, error) {
	var segments []string
	switch {
	case validID(target.TeamID) && target.UserID == "":
		segments = []string{"v1.0", "teams", target.TeamID, "installedApps"}
	case validID(target.UserID) && target.TeamID == "":
		segments = []string{"v1.0", "users", target.UserID, "teamwork", "installedApps"}
	default:
		return nil, ErrInput
	}
	return append(segments, extra...), nil
}
func headers() http.Header { return http.Header{"Accept": {"application/json"}} }

// NewPager builds a lazy Get-TeamsAppInstallation collection traversal. CatalogID
// filters teamsAppDefinition/teamsAppId; quotes are doubled for OData.
func (s *Service) NewPager(target Target, options ListOptions) (*client.Pager[Installation], error) {

	path, err := target.path()
	if err != nil {
		return nil, err
	}
	if options.CatalogID != "" && !validID(options.CatalogID) {
		return nil, ErrInput
	}
	bounds := options.Paging
	if bounds.Style != 0 && bounds.Style != client.LinkPaging || bounds.Parameter != "" || bounds.ExpectedStatus != 0 && bounds.ExpectedStatus != http.StatusOK {
		return nil, client.ErrPagination
	}
	bounds.Style, bounds.ExpectedStatus = client.LinkPaging, http.StatusOK
	query := url.Values{"$expand": {"teamsAppDefinition"}}
	if options.CatalogID != "" {
		query.Set("$filter", "teamsAppDefinition/teamsAppId eq '"+strings.ReplaceAll(options.CatalogID, "'", "''")+"'")
	}
	return client.NewGraphPager[Installation](s.scope, client.Request{Method: http.MethodGet, Path: path, Query: query, Header: headers()}, bounds)
}

// ListAll collects every page, retaining partial items and the last response on
// failure. App IDs must never be substituted for installation IDs.
func (s *Service) ListAll(ctx context.Context, target Target, options ListOptions) (client.ListResult[Installation], error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return client.ListResult[Installation]{}, err
	}

	pager, err := s.NewPager(target, options)
	if err != nil {
		return client.ListResult[Installation]{}, err
	}
	return pager.Collect(ctx)
}

// GetById reads one installation and its expanded app definition.
func (s *Service) GetById(ctx context.Context, target Target, id string) (*Installation, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !validID(id) {
		return nil, nil, ErrInput
	}
	path, err := target.path(id)
	if err != nil {
		return nil, nil, err
	}
	var value Installation
	response, err := s.scope.NewRequest(ctx).SetPathSegments(path...).SetQueryValues(url.Values{"$expand": {"teamsAppDefinition"}}).SetHeaders(headers()).SetResult(&value).Get("")
	if err != nil {
		return nil, response, err
	}

	return &value, response, nil
}

// Create adds an existing catalog app and reads the installation back by its
// installation ID when Graph returns an empty success response.
func (s *Service) Create(ctx context.Context, target Target, input CreateRequest) (*Installation, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !validID(input.CatalogID) {
		return nil, nil, ErrInput
	}
	// Resolve the bound cloud's Graph origin instead of hardcoding commercial.
	environment, err := s.scope.Environment()
	if err != nil {
		return nil, nil, err
	}
	graph := environment.Endpoints.Graph
	body := struct {
		App     string         `json:"teamsApp@odata.bind"`
		Consent *PermissionSet `json:"consentedPermissionSet,omitempty"`
	}{App: strings.TrimRight(graph, "/") + "/v1.0/appCatalogs/teamsApps/" + url.PathEscape(input.CatalogID), Consent: input.Consent}
	if !validConsent(input.Consent) {
		return nil, nil, ErrInput
	}
	path, err := target.path()
	if err != nil {
		return nil, nil, err
	}
	var result *Installation
	response, err := s.scope.NewRequest(ctx).SetPathSegments(path...).
		SetHeaders(headers()).SetBody(body).SetResult(&result).Post("")
	if err != nil {
		return nil, response, err
	}
	return wire.ReadCreatedWith(ctx, result, response, err, func(ctx context.Context) (*Installation, error) {
		id, _, _, err := s.resolve(ctx, target, input.CatalogID)
		if err != nil {
			return nil, err
		}
		value, _, err := s.GetById(ctx, target, id)
		return value, err
	})
}

// UpgradeById upgrades one installation. Optional permissions use the
// native Graph v1.0 consent schema; no automatic replay occurs.
func (s *Service) UpgradeById(ctx context.Context, target Target, id string, consent *PermissionSet) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !validID(id) {
		return nil, ErrInput
	}
	if !validConsent(consent) {
		return nil, ErrInput
	}
	path, err := target.path(id, "upgrade")
	if err != nil {
		return nil, err
	}
	return s.scope.NewRequest(ctx).SetPathSegments(path...).SetHeaders(headers()).SetBody(struct {
		Consent *PermissionSet `json:"consentedPermissionSet,omitempty"`
	}{consent}).Post("")
}

// DeleteById removes one installation, never the catalog app.
func (s *Service) DeleteById(ctx context.Context, target Target, id string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !validID(id) {
		return nil, ErrInput
	}
	path, err := target.path(id)
	if err != nil {
		return nil, err
	}
	return s.scope.NewRequest(ctx).SetPathSegments(path...).SetHeaders(headers()).Delete("")
}

func validConsent(consent *PermissionSet) bool {
	if consent == nil {
		return true
	}
	if consent.ResourceSpecificPermissions == nil {
		return false
	}
	for _, permission := range consent.ResourceSpecificPermissions {
		if strings.TrimSpace(permission.PermissionValue) == "" || strings.ContainsFunc(permission.PermissionValue, unicode.IsControl) || permission.PermissionType != "application" && permission.PermissionType != "delegated" {
			return false
		}
	}
	return true
}

func (s *Service) resolve(ctx context.Context, target Target, catalogID string) (string, *resty.Response, bool, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return "", nil, false, err
	}

	if !validID(catalogID) {
		return "", nil, false, ErrInput
	}
	result, err := s.ListAll(ctx, target, ListOptions{CatalogID: catalogID})
	if err != nil {
		return "", result.Response, false, err
	}
	if len(result.Items) == 0 {
		return "", result.Response, true, ErrNotFound
	}
	if len(result.Items) != 1 {
		return "", result.Response, true, ErrAmbiguous
	}
	value := result.Items[0]
	if value.AppDefinition != nil && value.AppDefinition.TeamsAppID != nil && *value.AppDefinition.TeamsAppID != catalogID {
		return "", result.Response, true, ErrIdentityMismatch
	}
	return value.ID, result.Response, true, nil
}

// DeleteByCatalogId resolves exactly one installation before deletion. The
// result retains its ID when a cancellation or ambiguous write loses a response.
func (s *Service) DeleteByCatalogId(ctx context.Context, target Target, catalogID string) (*CatalogMutationResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.mutateByCatalogId(ctx, target, catalogID, nil, false)
}

// UpgradeByCatalogId resolves exactly one installation before upgrading. Partial
// or duplicate lookup results never trigger a write; action failures retain ID.
func (s *Service) UpgradeByCatalogId(ctx context.Context, target Target, catalogID string, consent *PermissionSet) (*CatalogMutationResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !validConsent(consent) {
		return nil, nil, ErrInput
	}
	return s.mutateByCatalogId(ctx, target, catalogID, consent, true)
}

func (s *Service) mutateByCatalogId(ctx context.Context, target Target, catalogID string, consent *PermissionSet, upgrade bool) (*CatalogMutationResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	result := &CatalogMutationResult{CatalogID: catalogID}
	id, response, _, err := s.resolve(ctx, target, catalogID)
	if err != nil {
		return result, response, err
	}
	result.InstallationID = id
	if upgrade {
		response, err = s.UpgradeById(ctx, target, id, consent)
	} else {
		response, err = s.DeleteById(ctx, target, id)
	}
	return result, response, err
}
