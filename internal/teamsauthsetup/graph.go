package teamsauthsetup

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
)

const graphAppID = "00000003-0000-0000-c000-000000000000"

type tokenCredential interface {
	GetToken(context.Context, policy.TokenRequestOptions) (azcore.AccessToken, error)
}

type graphClient struct {
	http  *http.Client
	token string
}

// newGraph binds a Graph management client to the requested tenant and disables
// HTTP redirects so the management token stays on the Graph origin.
func newGraph(ctx context.Context, credential tokenCredential, tenant string) (*graphClient, error) {
	token, err := credential.GetToken(ctx, policy.TokenRequestOptions{Scopes: []string{graphScope}})
	if err != nil || !tenantMatches(token.Token, tenant) {
		return nil, errors.New("could not verify a management Graph token for the lab tenant")
	}
	return &graphClient{http: &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}, token: token.Token}, nil
}

type graphStatus int

// Error reports the HTTP status without including the Graph response body.
func (s graphStatus) Error() string { return fmt.Sprintf("HTTP %d", s) }

// call sends a relative Graph v1.0 request and optionally decodes its JSON result.
// Callers receive status codes for HTTP failures and add their own operation context.
func (c *graphClient) call(ctx context.Context, method, route string, body, out any) error {
	var source io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return errors.New("encode Graph request")
		}
		source = bytes.NewReader(data)
	}
	r, err := http.NewRequestWithContext(ctx, method, "https://graph.microsoft.com/v1.0/"+route, source)
	if err != nil {
		return errors.New("construct Graph request")
	}
	r.Header.Set("Authorization", "Bearer "+c.token)
	if source != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(r)
	if err != nil {
		return errors.New("send Graph request")
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return graphStatus(resp.StatusCode)
	}
	if out != nil && json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(out) != nil {
		return errors.New("decode Graph response")
	}
	return nil
}

// postAfterPropagation retries an explicit 404 while a newly created directory
// object becomes visible to the endpoint accepting the write.
func (c *graphClient) postAfterPropagation(ctx context.Context, route string, body, out any) error {
	for attempt := 1; ; attempt++ {
		err := c.call(ctx, "POST", route, body, out)
		if attempt >= 6 || !errors.Is(err, graphStatus(http.StatusNotFound)) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Second):
		}
	}
}

type application struct {
	ID             string `json:"id"`
	AppID          string `json:"appId"`
	SignInAudience string `json:"signInAudience"`
}

type collection[T any] struct {
	Value []T    `json:"value"`
	Next  string `json:"@odata.nextLink"`
}

// lookup follows Graph collection next links within the same HTTPS v1.0 origin.
// It returns a complete result or an error when the page limit is reached.
func lookup[T any](ctx context.Context, graph *graphClient, route string) ([]T, error) {
	var result []T
	for i := 0; i < 100; i++ {
		var page collection[T]
		if err := graph.call(ctx, "GET", route, nil, &page); err != nil {
			return nil, err
		}
		result = append(result, page.Value...)
		if page.Next == "" {
			return result, nil
		}
		next, err := url.Parse(page.Next)
		if err != nil || next.Scheme != "https" || next.Host != "graph.microsoft.com" || next.User != nil || !strings.HasPrefix(next.Path, "/v1.0/") || next.Fragment != "" {
			return nil, errors.New("unexpected Graph continuation")
		}
		route = strings.TrimPrefix(next.RequestURI(), "/v1.0/")
	}
	return nil, errors.New("page limit exceeded for Graph collection")
}

// filter encodes an OData expression for a route without existing query parameters.
func filter(route, expression string) string {
	return route + "?" + url.Values{"$filter": {expression}}.Encode()
}

// setup creates a single-tenant app or verifies the selected registration, then
// checks its service principal, Graph grants, and Teams Reader assignment.
func setup(ctx context.Context, graph, rbac *graphClient, clientID, name string) (application, error) {
	var app application
	if name != "" {
		matches, err := lookup[application](ctx, graph, filter("applications", "displayName eq '"+strings.ReplaceAll(name, "'", "''")+"'"))
		if err != nil {
			return app, fmt.Errorf("check lab application name: %w", err)
		}
		if len(matches) != 0 {
			return app, errors.New("application name already exists; use the intended registration's client ID with -app-id")
		}
		if err := graph.call(ctx, "POST", "applications", map[string]string{"displayName": name, "signInAudience": "AzureADMyOrg"}, &app); err != nil {
			return app, fmt.Errorf("create lab application: %w", err)
		}
		fmt.Printf("Created lab application %s. Reuse it with -app-id %s.\n", app.AppID, app.AppID)
	} else if err := graph.call(ctx, "GET", "applications(appId='"+clientID+"')?$select=id,appId,signInAudience", nil, &app); err != nil {
		return app, fmt.Errorf("read lab application: %w", err)
	}
	if !uuid.MatchString(app.ID) || !uuid.MatchString(app.AppID) || app.SignInAudience != "AzureADMyOrg" || (clientID != "" && !strings.EqualFold(app.AppID, clientID)) {
		return app, errors.New("expected the selected single-tenant application in the lab")
	}
	principal, err := ensurePrincipal(ctx, graph, app.AppID)
	if err != nil {
		return app, err
	}
	if err := ensureGraphPermissions(ctx, graph, principal); err != nil {
		return app, err
	}
	if err := ensureTeamsReader(ctx, rbac, principal); err != nil {
		return app, err
	}
	fmt.Printf("Configured lab application %s with Teams Reader, Team.ReadBasic.All, and Organization.Read.All.\n", app.AppID)
	return app, nil
}

type servicePrincipal struct {
	ID    string `json:"id"`
	AppID string `json:"appId"`
}

// ensurePrincipal returns the lab app's service principal object ID, creating
// the principal if Graph reports that it is missing.
func ensurePrincipal(ctx context.Context, graph *graphClient, clientID string) (string, error) {
	var principal servicePrincipal
	err := graph.call(ctx, "GET", "servicePrincipals(appId='"+clientID+"')?$select=id,appId", nil, &principal)
	if errors.Is(err, graphStatus(http.StatusNotFound)) {
		err = graph.postAfterPropagation(ctx, "servicePrincipals", map[string]string{"appId": clientID}, &principal)
	}
	if err != nil {
		return "", fmt.Errorf("ensure lab service principal: %w", err)
	}
	if !uuid.MatchString(principal.ID) || !strings.EqualFold(principal.AppID, clientID) {
		return "", errors.New("service principal did not match the lab app")
	}
	return principal.ID, nil
}

type appRole struct {
	ID                 string   `json:"id"`
	Value              string   `json:"value"`
	Enabled            bool     `json:"isEnabled"`
	AllowedMemberTypes []string `json:"allowedMemberTypes"`
}

// ensureGraphPermissions resolves the two read permissions from Microsoft's
// service principal and grants only those missing from the lab app.
func ensureGraphPermissions(ctx context.Context, graph *graphClient, principal string) error {
	var resource struct {
		ID    string    `json:"id"`
		Roles []appRole `json:"appRoles"`
	}
	if err := graph.call(ctx, "GET", "servicePrincipals(appId='"+graphAppID+"')?$select=id,appRoles", nil, &resource); err != nil {
		return fmt.Errorf("resolve Microsoft Graph service principal: %w", err)
	}
	if !uuid.MatchString(resource.ID) {
		return errors.New("invalid service principal ID in Microsoft Graph response")
	}
	type assignment struct {
		ResourceID string `json:"resourceId"`
		RoleID     string `json:"appRoleId"`
	}
	assignments, err := lookup[assignment](ctx, graph, "servicePrincipals/"+principal+"/appRoleAssignments")
	if err != nil {
		return fmt.Errorf("list existing Graph grants: %w", err)
	}
	for _, name := range []string{"Team.ReadBasic.All", "Organization.Read.All"} {
		id := ""
		for _, role := range resource.Roles {
			for _, memberType := range role.AllowedMemberTypes {
				if role.Enabled && role.Value == name && memberType == "Application" {
					id = role.ID
				}
			}
		}
		if !uuid.MatchString(id) {
			return fmt.Errorf("could not resolve Graph application permission %s", name)
		}
		present := false
		for _, a := range assignments {
			if a.ResourceID == resource.ID && a.RoleID == id {
				present = true
				break
			}
		}
		if !present {
			body := map[string]string{"principalId": principal, "resourceId": resource.ID, "appRoleId": id}
			if err := graph.postAfterPropagation(ctx, "servicePrincipals/"+resource.ID+"/appRoleAssignedTo", body, nil); err != nil {
				return fmt.Errorf("grant %s: %w", name, err)
			}
		}
	}
	return nil
}

// ensureTeamsReader assigns the built-in read-only Teams role at tenant scope
// when the lab service principal does not already have that assignment.
func ensureTeamsReader(ctx context.Context, graph *graphClient, principal string) error {
	type definition struct {
		ID      string `json:"id"`
		BuiltIn bool   `json:"isBuiltIn"`
		Enabled bool   `json:"isEnabled"`
	}
	roles, err := lookup[definition](ctx, graph, filter("roleManagement/directory/roleDefinitions", "displayName eq 'Teams Reader'"))
	if err != nil {
		return fmt.Errorf("look up Teams Reader: %w", err)
	}
	if len(roles) != 1 || !roles[0].BuiltIn || !roles[0].Enabled || !uuid.MatchString(roles[0].ID) {
		return errors.New("expected one enabled built-in Teams Reader role")
	}
	const route = "roleManagement/directory/roleAssignments"
	type assignment struct {
		RoleID string `json:"roleDefinitionId"`
		Scope  string `json:"directoryScopeId"`
	}
	assignments, err := lookup[assignment](ctx, graph, filter(route, "principalId eq '"+principal+"'"))
	if err != nil {
		return fmt.Errorf("list Teams role assignments: %w", err)
	}
	for _, item := range assignments {
		if item.RoleID == roles[0].ID && item.Scope == "/" {
			return nil
		}
	}
	if err := graph.postAfterPropagation(ctx, route, map[string]string{"principalId": principal, "roleDefinitionId": roles[0].ID, "directoryScopeId": "/"}, nil); err != nil {
		return fmt.Errorf("assign Teams Reader: %w", err)
	}
	return nil
}

type password struct {
	KeyID      string `json:"keyId"`
	SecretText string `json:"secretText"`
}

// createPassword obtains a one-hour app password and its key ID for cleanup.
func createPassword(ctx context.Context, graph *graphClient, id string) (password, error) {
	var result password
	body := map[string]any{"passwordCredential": map[string]string{
		"displayName": "Teams access-token setup temporary credential",
		"endDateTime": time.Now().UTC().Add(time.Hour).Format(time.RFC3339),
	}}
	if err := graph.call(ctx, "POST", "applications/"+id+"/addPassword", body, &result); err != nil {
		return result, fmt.Errorf("create temporary lab credential: %w", err)
	}
	if !uuid.MatchString(result.KeyID) || result.SecretText == "" {
		return result, errors.New("usable temporary credential missing from Graph response")
	}
	return result, nil
}

// removePassword deletes the password identified by keyID and waits for Graph
// to reflect its removal on the app registration.
func removePassword(ctx context.Context, graph *graphClient, appID, keyID string) error {
	path := "applications/" + appID
	if err := graph.call(ctx, "POST", path+"/removePassword", map[string]string{"keyId": keyID}, nil); err != nil {
		return err
	}
	for {
		var result struct {
			Credentials []struct {
				KeyID string `json:"keyId"`
			} `json:"passwordCredentials"`
		}
		if err := graph.call(ctx, "GET", path+"?$select=passwordCredentials", nil, &result); err != nil {
			return fmt.Errorf("verify deletion: %w", err)
		}
		present := false
		for _, credential := range result.Credentials {
			if strings.EqualFold(credential.KeyID, keyID) {
				present = true
				break
			}
		}
		if !present {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("temporary password still listed in Graph: %w", ctx.Err())
		case <-time.After(3 * time.Second):
		}
	}
}
