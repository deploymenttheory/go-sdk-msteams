package privatechannelmigrationacc

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

// Public identities are documented by Microsoft; tenant-local object IDs never
// leave this probe. Sources:
// https://learn.microsoft.com/entra/identity/role-based-access-control/permissions-reference
// https://learn.microsoft.com/powershell/module/microsoftteams/connect-microsoftteams
const teamsAdministratorRole = "69091246-20e8-4a56-aa4d-066075b2a7a8"
const skypeAdminResourceApp = "48ac35b8-9aa8-4d74-927d-1f4a14a0b239"

// https://learn.microsoft.com/graph/permissions-reference#organizationreadall
// https://learn.microsoft.com/graph/traverse-the-graph
const graphResourceApp = "00000003-0000-0000-c000-000000000000"
const organizationReadAllAppRole = "498476ce-e0fe-48b0-b801-37ba7e2685c6"

type identityInventory struct {
	Method                         string `json:"method"`
	MetadataStatus                 int    `json:"metadata_status"`
	MetadataAvailable              bool   `json:"metadata_available"`
	AccountEnabled                 bool   `json:"account_enabled"`
	DirectoryRolesStatus           int    `json:"directory_roles_status"`
	DirectoryRolesAvailable        bool   `json:"directory_roles_available"`
	TeamsAdministratorPresent      bool   `json:"teams_administrator_present"`
	TeamsAdministratorTenantWide   bool   `json:"teams_administrator_tenant_wide"`
	AppRolesStatus                 int    `json:"app_roles_status"`
	AppRolesAvailable              bool   `json:"app_roles_available"`
	SkypeResourceStatus            int    `json:"skype_resource_status"`
	SkypeResourceAvailable         bool   `json:"skype_resource_available"`
	SkypeAssignmentKnown           bool   `json:"skype_assignment_known"`
	SkypeAppRolePresent            bool   `json:"skype_app_role_present"`
	DelegatedGrantsStatus          int    `json:"delegated_grants_status"`
	DelegatedGrantsAvailable       bool   `json:"delegated_grants_available"`
	SkypeDelegatedGrantKnown       bool   `json:"skype_delegated_grant_known"`
	SkypeDelegatedGrantPresent     bool   `json:"skype_delegated_grant_present"`
	GraphResourceStatus            int    `json:"graph_resource_status"`
	GraphResourceAvailable         bool   `json:"graph_resource_available"`
	OrganizationReadAllKnown       bool   `json:"organization_read_all_known"`
	OrganizationReadAllPresent     bool   `json:"organization_read_all_present"`
	ApplicationManifestStatus      int    `json:"application_manifest_status"`
	ApplicationManifestAvailable   bool   `json:"application_manifest_available"`
	ConfiguredSkypeResourcePresent bool   `json:"configured_skype_resource_present"`
}

func inventoryRequest(ctx context.Context, scope *client.Scope, path []string, query url.Values) ([]byte, int, bool) {
	response, err := scope.Do(ctx, client.Request{Method: http.MethodGet, Path: path, Query: query, Header: http.Header{"Accept": {"application/json"}}, Replay: client.ReplaySafe}, nil)
	if response == nil {
		return nil, 0, false
	}
	status := response.StatusCode()
	if err != nil || status != 200 || len(response.Body()) > 128<<10 {
		return nil, status, false
	}
	return response.Body(), status, true
}

func principalByApp(ctx context.Context, scope *client.Scope, app string, own bool) (string, bool, int, bool) {
	if !labkit.DirectoryID.MatchString(app) {
		return "", false, 0, false
	}
	selectFields := "id,appId"
	if own {
		selectFields += ",accountEnabled"
	}
	raw, status, ok := inventoryRequest(ctx, scope, []string{"v1.0", "servicePrincipals(appId='" + app + "')"}, url.Values{"$select": {selectFields}})
	if !ok {
		return "", false, status, false
	}
	var value struct {
		ID      string `json:"id"`
		AppID   string `json:"appId"`
		Enabled *bool  `json:"accountEnabled"`
	}
	if json.Unmarshal(raw, &value) != nil || !labkit.DirectoryID.MatchString(value.ID) || !strings.EqualFold(value.AppID, app) || own && value.Enabled == nil {
		return "", false, status, false
	}
	enabled := value.Enabled != nil && *value.Enabled
	return value.ID, enabled, status, true
}

// Only the initial scoped query and continuations of that same scoped query may
// run. Repeated/foreign cursors, extra selectors, oversized pages and incomplete
// collections are unavailable metadata, never evidence of an absent assignment.
func inventoryPages(ctx context.Context, scope *client.Scope, path []string, query url.Values, consume func(json.RawMessage) bool) (int, bool) {
	seen := map[string]bool{}
	for page := 0; page < 8; page++ {
		key := query.Encode()
		if seen[key] {
			return 0, false
		}
		seen[key] = true
		raw, status, ok := inventoryRequest(ctx, scope, path, query)
		if !ok {
			return status, false
		}
		var reply struct {
			Values []json.RawMessage `json:"value"`
			Next   string            `json:"@odata.nextLink"`
		}
		if json.Unmarshal(raw, &reply) != nil || reply.Values == nil || len(reply.Values) > 128 {
			return status, false
		}
		for _, item := range reply.Values {
			if !consume(item) {
				return status, false
			}
		}
		if reply.Next == "" {
			return status, true
		}
		next, err := url.Parse(reply.Next)
		if err != nil || next.Scheme != "https" || next.Host != "graph.microsoft.com" || next.User != nil || next.Fragment != "" || next.Path != "/"+strings.Join(path, "/") {
			return status, false
		}
		values, err := url.ParseQuery(next.RawQuery)
		if err != nil || values.Get("$skiptoken") == "" {
			return status, false
		}
		for name, value := range values {
			if len(value) != 1 || name != "$skiptoken" && (name != "$select" && name != "$filter" || value[0] != query.Get(name)) {
				return status, false
			}
		}
		for _, name := range []string{"$select", "$filter"} {
			if values.Get(name) != query.Get(name) {
				return status, false
			}
		}
		query = values
	}
	return 0, false
}

func collectIdentityInventory(ctx context.Context, scope *client.Scope, app string) identityInventory {
	var result identityInventory
	principal, enabled, status, available := principalByApp(ctx, scope, app, true)
	result.MetadataStatus, result.MetadataAvailable = status, available
	if !available {
		return result
	}
	result.AccountEnabled = enabled
	foundRole, tenantWide := false, false
	result.DirectoryRolesStatus, result.DirectoryRolesAvailable = inventoryPages(ctx, scope, []string{"v1.0", "roleManagement", "directory", "roleAssignments"}, url.Values{"$filter": {"principalId eq '" + principal + "'"}, "$select": {"principalId,roleDefinitionId,directoryScopeId"}}, func(raw json.RawMessage) bool {
		var role struct {
			Principal  string `json:"principalId"`
			Definition string `json:"roleDefinitionId"`
			Scope      string `json:"directoryScopeId"`
		}
		if json.Unmarshal(raw, &role) != nil || !strings.EqualFold(role.Principal, principal) || !labkit.DirectoryID.MatchString(role.Definition) || role.Scope == "" {
			return false
		}
		if strings.EqualFold(role.Definition, teamsAdministratorRole) {
			foundRole = true
			tenantWide = tenantWide || role.Scope == "/"
		}
		return true
	})
	result.TeamsAdministratorPresent = result.DirectoryRolesAvailable && foundRole
	result.TeamsAdministratorTenantWide = result.DirectoryRolesAvailable && tenantWide
	// One fixed public resource lookup maps its app ID to this tenant's object ID;
	// no arbitrary resource or tenant-wide principal inventory is requested.
	skypePrincipal, _, resourceStatus, resourceAvailable := principalByApp(ctx, scope, skypeAdminResourceApp, false)
	result.SkypeResourceStatus, result.SkypeResourceAvailable = resourceStatus, resourceAvailable
	foundSkype := false
	organizationResources := map[string]bool{}
	result.AppRolesStatus, result.AppRolesAvailable = inventoryPages(ctx, scope, []string{"v1.0", "servicePrincipals", principal, "appRoleAssignments"}, url.Values{"$select": {"principalId,resourceId,appRoleId"}}, func(raw json.RawMessage) bool {
		var assignment struct {
			Principal string `json:"principalId"`
			Resource  string `json:"resourceId"`
			Role      string `json:"appRoleId"`
		}
		if json.Unmarshal(raw, &assignment) != nil || !strings.EqualFold(assignment.Principal, principal) || !labkit.DirectoryID.MatchString(assignment.Resource) || !labkit.DirectoryID.MatchString(assignment.Role) {
			return false
		}
		foundSkype = foundSkype || resourceAvailable && strings.EqualFold(assignment.Resource, skypePrincipal)
		if strings.EqualFold(assignment.Role, organizationReadAllAppRole) {
			organizationResources[strings.ToLower(assignment.Resource)] = true
		}
		return true
	})
	result.SkypeAssignmentKnown = result.SkypeResourceAvailable && result.AppRolesAvailable
	result.SkypeAppRolePresent = result.SkypeAssignmentKnown && foundSkype
	foundDelegated := false
	result.DelegatedGrantsStatus, result.DelegatedGrantsAvailable = inventoryPages(ctx, scope, []string{"v1.0", "servicePrincipals", principal, "oauth2PermissionGrants"}, url.Values{"$select": {"clientId,resourceId"}}, func(raw json.RawMessage) bool {
		var grant struct {
			Client   string `json:"clientId"`
			Resource string `json:"resourceId"`
		}
		if json.Unmarshal(raw, &grant) != nil || !strings.EqualFold(grant.Client, principal) || !labkit.DirectoryID.MatchString(grant.Resource) {
			return false
		}
		foundDelegated = foundDelegated || resourceAvailable && strings.EqualFold(grant.Resource, skypePrincipal)
		return true
	})
	result.SkypeDelegatedGrantKnown = result.SkypeResourceAvailable && result.DelegatedGrantsAvailable
	result.SkypeDelegatedGrantPresent = result.SkypeDelegatedGrantKnown && foundDelegated
	graphPrincipal, _, graphStatus, graphAvailable := principalByApp(ctx, scope, graphResourceApp, false)
	result.GraphResourceStatus, result.GraphResourceAvailable = graphStatus, graphAvailable
	result.OrganizationReadAllKnown = graphAvailable && result.AppRolesAvailable
	result.OrganizationReadAllPresent = result.OrganizationReadAllKnown && organizationResources[strings.ToLower(graphPrincipal)]
	raw, manifestStatus, manifestAvailable := inventoryRequest(ctx, scope, []string{"v1.0", "applications(appId='" + app + "')"}, url.Values{"$select": {"appId,requiredResourceAccess"}})
	result.ApplicationManifestStatus = manifestStatus
	if manifestAvailable {
		var manifest struct {
			AppID     string `json:"appId"`
			Resources []struct {
				AppID string `json:"resourceAppId"`
			} `json:"requiredResourceAccess"`
		}
		if json.Unmarshal(raw, &manifest) == nil && strings.EqualFold(manifest.AppID, app) && manifest.Resources != nil && len(manifest.Resources) <= 128 {
			valid, found := true, false
			for _, resource := range manifest.Resources {
				valid = valid && labkit.DirectoryID.MatchString(resource.AppID)
				found = found || strings.EqualFold(resource.AppID, skypeAdminResourceApp)
			}
			result.ApplicationManifestAvailable = valid
			result.ConfiguredSkypeResourcePresent = valid && found
		}
	}
	return result
}

func logIdentityInventory(parent context.Context, t *testing.T, sdk *msteams.Client, app string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(parent, 20*time.Second)
	defer cancel()
	value := collectIdentityInventory(ctx, sdk.GraphAPI.Scope(), app)
	value.Method = os.Getenv("MSTEAMS_LAB_AUTH_METHOD")
	if value.Method == "" {
		value.Method = "certificate"
	}
	if raw, err := json.Marshal(value); err == nil {
		t.Logf("[DEBUG-migration366-inventory] %s", raw)
	}
}
