package privatechannelmigrationacc

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
)

func TestUnitIdentityInventory(t *testing.T) {
	const app = "00000000-0000-0000-0000-000000000001"
	const principal = "00000000-0000-0000-0000-000000000002"
	const resource = "00000000-0000-0000-0000-000000000003"
	const role = "00000000-0000-0000-0000-000000000004"
	const graphPrincipal = "00000000-0000-0000-0000-000000000005"
	ownURL := "https://graph.microsoft.com/v1.0/" + url.PathEscape("servicePrincipals(appId='"+app+"')") + "?$select=id,appId,accountEnabled"
	rolesURL := "https://graph.microsoft.com/v1.0/roleManagement/directory/roleAssignments?" + url.Values{"$filter": {"principalId eq '" + principal + "'"}, "$select": {"principalId,roleDefinitionId,directoryScopeId"}}.Encode()
	resourceURL := "https://graph.microsoft.com/v1.0/" + url.PathEscape("servicePrincipals(appId='"+skypeAdminResourceApp+"')") + "?$select=id,appId"
	assignmentsURL := "https://graph.microsoft.com/v1.0/servicePrincipals/" + principal + "/appRoleAssignments?$select=principalId,resourceId,appRoleId"
	delegatedURL := "https://graph.microsoft.com/v1.0/servicePrincipals/" + principal + "/oauth2PermissionGrants?$select=clientId,resourceId"
	step := func(endpoint string, status int, body string) testutil.Exchange {
		return testutil.Exchange{Request: testutil.WireRequest{Method: http.MethodGet, URL: endpoint, Audience: "https://graph.microsoft.com"}, Reply: testutil.Reply{Status: status, Body: []byte(body)}}
	}
	own := step(ownURL, 200, `{"id":"`+principal+`","appId":"`+app+`","accountEnabled":false}`)
	resourceReply := step(resourceURL, 200, `{"id":"`+resource+`","appId":"`+skypeAdminResourceApp+`"}`)
	graphURL := "https://graph.microsoft.com/v1.0/" + url.PathEscape("servicePrincipals(appId='"+graphResourceApp+"')") + "?$select=id,appId"
	graphReply := step(graphURL, 200, `{"id":"`+graphPrincipal+`","appId":"`+graphResourceApp+`"}`)
	manifestURL := "https://graph.microsoft.com/v1.0/" + url.PathEscape("applications(appId='"+app+"')") + "?$select=appId,requiredResourceAccess"
	manifestReply := step(manifestURL, 200, `{"appId":"`+app+`","requiredResourceAccess":[]}`)
	roleReply := `{"value":[{"principalId":"` + principal + `","roleDefinitionId":"` + teamsAdministratorRole + `","directoryScopeId":"/"}]}`
	assignmentReply := `{"value":[{"principalId":"` + principal + `","resourceId":"` + resource + `","appRoleId":"` + role + `"}]}`
	for _, tc := range []struct {
		name  string
		steps []testutil.Exchange
		check func(identityInventory) bool
	}{
		{"metadata forbidden", []testutil.Exchange{step(ownURL, 403, `{}`)}, func(v identityInventory) bool {
			return v.MetadataStatus == 403 && !v.MetadataAvailable && !v.SkypeAssignmentKnown
		}},
		{"foreign metadata", []testutil.Exchange{step(ownURL, 200, `{"id":"`+principal+`","appId":"`+resource+`","accountEnabled":true}`)}, func(v identityInventory) bool { return !v.MetadataAvailable }},
		{"confirmed grants disabled account", []testutil.Exchange{own, step(rolesURL, 200, roleReply), resourceReply, step(assignmentsURL, 200, assignmentReply)}, func(v identityInventory) bool {
			return v.MetadataAvailable && !v.AccountEnabled && v.DirectoryRolesAvailable && v.TeamsAdministratorTenantWide && v.TeamsAdministratorPresent && v.SkypeAssignmentKnown && v.SkypeAppRolePresent
		}},
		{"confirmed absent grants", []testutil.Exchange{own, step(rolesURL, 200, `{"value":[]}`), resourceReply, step(assignmentsURL, 200, `{"value":[]}`)}, func(v identityInventory) bool {
			return v.DirectoryRolesAvailable && !v.TeamsAdministratorPresent && v.SkypeAssignmentKnown && !v.SkypeAppRolePresent
		}},
		{"forbidden grants unknown", []testutil.Exchange{own, step(rolesURL, 403, `{}`), step(resourceURL, 403, `{}`), step(assignmentsURL, 403, `{}`)}, func(v identityInventory) bool {
			return v.MetadataAvailable && !v.DirectoryRolesAvailable && !v.TeamsAdministratorPresent && !v.AppRolesAvailable && !v.SkypeAssignmentKnown
		}},
		{"foreign cursor never followed", []testutil.Exchange{own, step(rolesURL, 200, `{"value":[{"principalId":"`+principal+`","roleDefinitionId":"`+teamsAdministratorRole+`","directoryScopeId":"/"}],"@odata.nextLink":"https://graph.microsoft.com/v1.0/servicePrincipals?$skiptoken=x"}`), resourceReply, step(assignmentsURL, 200, `{"value":[]}`)}, func(v identityInventory) bool {
			return !v.DirectoryRolesAvailable && !v.TeamsAdministratorPresent && !v.TeamsAdministratorTenantWide
		}},
		{"foreign assignment rejected", []testutil.Exchange{own, step(rolesURL, 200, `{"value":[]}`), resourceReply, step(assignmentsURL, 200, `{"value":[{"principalId":"`+resource+`","resourceId":"`+resource+`","appRoleId":"`+role+`"}]}`)}, func(v identityInventory) bool {
			return !v.AppRolesAvailable && !v.SkypeAssignmentKnown && !v.SkypeAppRolePresent
		}},
		{"organization exact grant", []testutil.Exchange{own, step(rolesURL, 200, `{"value":[]}`), resourceReply, step(assignmentsURL, 200, `{"value":[{"principalId":"`+principal+`","resourceId":"`+graphPrincipal+`","appRoleId":"`+organizationReadAllAppRole+`"}]}`)}, func(v identityInventory) bool { return v.OrganizationReadAllKnown && v.OrganizationReadAllPresent }},
		{"organization wrong resource", []testutil.Exchange{own, step(rolesURL, 200, `{"value":[]}`), resourceReply, step(assignmentsURL, 200, `{"value":[{"principalId":"`+principal+`","resourceId":"`+resource+`","appRoleId":"`+organizationReadAllAppRole+`"}]}`)}, func(v identityInventory) bool { return v.OrganizationReadAllKnown && !v.OrganizationReadAllPresent }},
		{"manifest configured Skype", []testutil.Exchange{own, step(rolesURL, 200, `{"value":[]}`), resourceReply, step(assignmentsURL, 200, `{"value":[]}`)}, func(v identityInventory) bool {
			return v.ApplicationManifestAvailable && v.ConfiguredSkypeResourcePresent
		}},
		{"manifest foreign application", []testutil.Exchange{own, step(rolesURL, 200, `{"value":[]}`), resourceReply, step(assignmentsURL, 200, `{"value":[]}`)}, func(v identityInventory) bool {
			return !v.ApplicationManifestAvailable && !v.ConfiguredSkypeResourcePresent
		}},
		{"manifest forbidden", []testutil.Exchange{own, step(rolesURL, 200, `{"value":[]}`), resourceReply, step(assignmentsURL, 200, `{"value":[]}`)}, func(v identityInventory) bool {
			return v.ApplicationManifestStatus == 403 && !v.ApplicationManifestAvailable && !v.ConfiguredSkypeResourcePresent
		}},
		{"organization lookup forbidden", []testutil.Exchange{own, step(rolesURL, 200, `{"value":[]}`), resourceReply, step(assignmentsURL, 200, `{"value":[]}`)}, func(v identityInventory) bool {
			return !v.GraphResourceAvailable && !v.OrganizationReadAllKnown && !v.OrganizationReadAllPresent
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if len(tc.steps) > 1 {
				tc.steps = append(tc.steps, step(delegatedURL, 200, `{"value":[]}`))
				if tc.name == "organization lookup forbidden" {
					tc.steps = append(tc.steps, step(graphURL, 403, `{}`))
				} else {
					tc.steps = append(tc.steps, graphReply)
				}
			}
			if len(tc.steps) > 1 {
				switch tc.name {
				case "manifest configured Skype":
					tc.steps = append(tc.steps, step(manifestURL, 200, `{"appId":"`+app+`","requiredResourceAccess":[{"resourceAppId":"`+skypeAdminResourceApp+`"}]}`))
				case "manifest foreign application":
					tc.steps = append(tc.steps, step(manifestURL, 200, `{"appId":"`+resource+`","requiredResourceAccess":[]}`))
				case "manifest forbidden":
					tc.steps = append(tc.steps, step(manifestURL, 403, `{}`))
				default:
					tc.steps = append(tc.steps, manifestReply)
				}
			}
			result, err := testutil.Run(t.Context(), testutil.Case{Name: tc.name, Steps: tc.steps, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				value := collectIdentityInventory(ctx, sdk.GraphAPI.Scope(), app)
				if !tc.check(value) {
					t.Error("inventory availability or ownership invariant failed")
				}
				return testutil.Observation{}
			}})
			if err != nil || !result.Passed() {
				t.Fatalf("offline inventory requests failed: %v %v", err, result.Differences())
			}
		})
	}
	// A valid initial match is not proof if the bounded continuation fails.
	continuation := rolesURL + "&%24skiptoken=next"
	first := map[string]any{"value": []any{map[string]string{"principalId": principal, "roleDefinitionId": teamsAdministratorRole, "directoryScopeId": "/"}}, "@odata.nextLink": continuation}
	raw, err := json.Marshal(first)
	if err != nil {
		t.Fatal("synthetic page encoding failed")
	}
	result, err := testutil.Run(t.Context(), testutil.Case{Name: "incomplete directory roles", Steps: []testutil.Exchange{own, step(rolesURL, 200, string(raw)), step(continuation, 403, `{}`), resourceReply, step(assignmentsURL, 200, `{"value":[]}`), step(delegatedURL, 200, `{"value":[]}`), graphReply, manifestReply}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		value := collectIdentityInventory(ctx, sdk.GraphAPI.Scope(), app)
		if value.DirectoryRolesAvailable || value.TeamsAdministratorPresent || value.TeamsAdministratorTenantWide || value.DirectoryRolesStatus != 403 {
			t.Error("partial collection incorrectly used as role evidence")
		}
		return testutil.Observation{}
	}})
	if err != nil || !result.Passed() {
		t.Fatalf("offline continuation requests failed: %v %v", err, result.Differences())
	}
	for _, tc := range []struct {
		name           string
		body           string
		status         int
		known, present bool
	}{
		{"delegated present", `{"value":[{"clientId":"` + principal + `","resourceId":"` + resource + `"}]}`, 200, true, true},
		{"delegated foreign client", `{"value":[{"clientId":"` + resource + `","resourceId":"` + resource + `"}]}`, 200, false, false},
		{"delegated forbidden", `{}`, 403, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := testutil.Run(t.Context(), testutil.Case{Name: tc.name, Steps: []testutil.Exchange{own, step(rolesURL, 200, `{"value":[]}`), resourceReply, step(assignmentsURL, 200, `{"value":[]}`), step(delegatedURL, tc.status, tc.body), graphReply, manifestReply}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				v := collectIdentityInventory(ctx, sdk.GraphAPI.Scope(), app)
				if v.SkypeDelegatedGrantKnown != tc.known || v.SkypeDelegatedGrantPresent != tc.present {
					t.Error("delegated grant ownership or availability failed")
				}
				return testutil.Observation{}
			}})
			if err != nil || !result.Passed() {
				t.Fatalf("offline delegated requests failed: %v %v", err, result.Differences())
			}
		})
	}
}

func TestUnitInventoryPaginationBounds(t *testing.T) {
	const endpoint = "https://graph.microsoft.com/v1.0/roleManagement/directory/roleAssignments"
	for _, cycle := range []bool{false, true} {
		steps := []testutil.Exchange{}
		query := url.Values{"$select": {"principalId"}}
		limit := 8
		if cycle {
			limit = 2
		}
		for page := 0; page < limit; page++ {
			next := url.Values{"$select": {"principalId"}, "$skiptoken": {strconv.Itoa(page + 1)}}
			if cycle {
				next.Set("$skiptoken", "1")
			}
			body, err := json.Marshal(map[string]any{"value": []any{}, "@odata.nextLink": endpoint + "?" + next.Encode()})
			if err != nil {
				t.Fatal("synthetic cursor encoding failed")
			}
			steps = append(steps, testutil.Exchange{Request: testutil.WireRequest{Method: http.MethodGet, URL: endpoint + "?" + query.Encode(), Audience: "https://graph.microsoft.com"}, Reply: testutil.Reply{Status: 200, Body: body}})
			query = next
		}
		result, err := testutil.Run(t.Context(), testutil.Case{Name: "bounded paging", Steps: steps, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			_, available := inventoryPages(ctx, sdk.GraphAPI.Scope(), []string{"v1.0", "roleManagement", "directory", "roleAssignments"}, url.Values{"$select": {"principalId"}}, func(json.RawMessage) bool { return true })
			if available {
				t.Error("incomplete or cyclic collection reported available")
			}
			return testutil.Observation{}
		}})
		if err != nil || !result.Passed() {
			t.Fatalf("bounded offline requests failed: %v %v", err, result.Differences())
		}
	}
}
