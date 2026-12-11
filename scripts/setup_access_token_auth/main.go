// Command setup_access_token_auth prepares and verifies app-only Teams lab access.
package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"strings"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
)

const graphScope = auth.GraphAudience + "/.default"

var uuid = regexp.MustCompile(`(?i)^[0-9a-f]{8}-(?:[0-9a-f]{4}-){3}[0-9a-f]{12}$`)

// main reports command failures and returns a nonzero exit status after cleanup.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run validates the requested mode, provisions access when requested, and verifies both tokens.
// It tracks only the password it creates and reports cleanup failures alongside the original error.
func run() (err error) {
	tenant := flag.String("tenant", "", "lab tenant ID (required)")
	appID := flag.String("app-id", "", "client ID of an existing lab app")
	name := flag.String("create", "", "create a new single-tenant lab app with this display name")
	grant := flag.Bool("grant", false, "configure Teams Reader and the required Graph permissions on the lab app")
	cliRBAC := flag.Bool("azure-cli-rbac", false, "use the signed-in Azure CLI identity for Teams Reader assignment")
	flag.Parse()
	if !uuid.MatchString(*tenant) || (*appID == "") == (*name == "") || (*appID != "" && !uuid.MatchString(*appID)) {
		return errors.New("supply a tenant GUID and exactly one of -app-id or -create")
	}
	if (*name != "" && (strings.TrimSpace(*name) == "" || !*grant)) || (*cliRBAC && !*grant) {
		return errors.New("-create requires a nonempty name and -grant; -azure-cli-rbac requires -grant")
	}
	tenantID := strings.ToLower(*tenant)
	process, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(process, 5*time.Minute)
	defer cancel()
	secret := os.Getenv("MSTEAMS_TEST_CLIENT_SECRET")
	if *name != "" && secret != "" {
		return errors.New("unset MSTEAMS_TEST_CLIENT_SECRET when creating a new app")
	}
	clientID := *appID
	temporary := false
	if *grant {
		admin, err := managementCredential(tenantID)
		if err != nil {
			return err
		}
		graph, err := newGraph(ctx, admin, tenantID)
		if err != nil {
			return err
		}
		rbac := graph
		if *cliRBAC {
			operator, err := azidentity.NewAzureCLICredential(&azidentity.AzureCLICredentialOptions{TenantID: tenantID})
			if err != nil {
				return errors.New("initialize Azure CLI credential")
			}
			rbac, err = newGraph(ctx, operator, tenantID)
			if err != nil {
				return err
			}
		}
		app, err := setup(ctx, graph, rbac, clientID, *name)
		if err != nil {
			return err
		}
		clientID = app.AppID
		if secret == "" {
			credential, err := createPassword(ctx, graph, app.ID)
			if err != nil {
				return err
			}
			secret = credential.SecretText
			temporary = true
			defer func() {
				cleanup, cancel := context.WithTimeout(context.Background(), time.Minute)
				defer cancel()
				if e := removePassword(cleanup, graph, app.ID, credential.KeyID); e != nil {
					err = errors.Join(err, fmt.Errorf("remove temporary credential %s from application %s: %w", credential.KeyID, app.ID, e))
				}
			}()
		}
	}
	if secret == "" {
		return errors.New("set MSTEAMS_TEST_CLIENT_SECRET or use -grant to create a temporary credential")
	}
	tokens, err := verify(ctx, tenantID, clientID, secret, *grant, temporary)
	if err != nil || flag.NArg() == 0 {
		return err
	}
	return runChild(process, flag.Args(), tenantID, clientID, tokens)
}

// managementCredential uses the configured management app or the signed-in Azure CLI account.
// Both modes request the management token for the selected tenant.
func managementCredential(tenant string) (tokenCredential, error) {
	id, secret := os.Getenv("MSTEAMS_SETUP_ADMIN_CLIENT_ID"), os.Getenv("MSTEAMS_SETUP_ADMIN_CLIENT_SECRET")
	if id == "" && secret == "" {
		return azidentity.NewAzureCLICredential(&azidentity.AzureCLICredentialOptions{TenantID: tenant})
	}
	if !uuid.MatchString(id) || secret == "" {
		return nil, errors.New("set both management application ID and secret")
	}
	credential, err := azidentity.NewClientSecretCredential(tenant, id, secret, nil)
	if err != nil {
		return nil, errors.New("initialize management application credential")
	}
	return credential, nil
}

// tenantMatches checks the tenant claim of a token already obtained from Azure Identity.
// It is a tenant guard for that credential flow.
func tenantMatches(token, tenant string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return false
	}
	data, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	var claims struct {
		Tenant string `json:"tid"`
	}
	return json.Unmarshal(data, &claims) == nil && strings.EqualFold(claims.Tenant, tenant)
}

// verify retries reads while new grants propagate. With a temporary password it
// also allows a short window for Entra to begin accepting that password.
func verify(ctx context.Context, tenant, clientID, secret string, waitingForGrant, temporary bool) (map[string]auth.Token, error) {
	passwordDeadline := time.Now().Add(time.Minute)
	for {
		// A fresh credential avoids reusing cached claims while grants propagate.
		credential, err := azidentity.NewClientSecretCredential(tenant, clientID, secret, nil)
		if err != nil {
			return nil, errors.New("initialize lab application credential")
		}
		tokens, err := acquireTokens(ctx, credential, tenant)
		if err != nil {
			if !temporary || !errors.Is(err, errPasswordPropagation) || !time.Now().Before(passwordDeadline) {
				return nil, err
			}
		} else {
			err = probe(ctx, tenant, clientID, tokens)
			if err == nil || !waitingForGrant || !errors.Is(err, auth.ErrForbidden) {
				return tokens, err
			}
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("lab app access did not become effective before the deadline: %w", err)
		case <-time.After(10 * time.Second):
		}
	}
}

var errPasswordPropagation = errors.New("identity provider has not accepted the client secret")

// acquireTokens requests Graph and Teams Admin tokens separately, checks their
// tenant, and retains their provider-reported expiration times.
func acquireTokens(ctx context.Context, credential tokenCredential, tenant string) (map[string]auth.Token, error) {
	tokens := make(map[string]auth.Token, 2)
	for _, audience := range []string{auth.GraphAudience, auth.TeamsAdminAudience} {
		token, err := credential.GetToken(ctx, policy.TokenRequestOptions{Scopes: []string{audience + "/.default"}})
		if err != nil {
			// Entra can reject a just-created password until replication completes.
			if strings.Contains(err.Error(), "AADSTS7000215") {
				return nil, errPasswordPropagation
			}
			return nil, fmt.Errorf("could not acquire token for %s", audience)
		}
		if !tenantMatches(token.Token, tenant) {
			return nil, errors.New("lab token tenant mismatch")
		}
		tokens[audience] = auth.Token{AccessToken: token.Token, ExpiresAt: token.ExpiresOn}
	}
	return tokens, nil
}

// probe uses the SDK's supplied-token provider to read the Graph organization
// and verify that Teams Admin returns the Global messaging policy.
func probe(ctx context.Context, tenant, clientID string, tokens map[string]auth.Token) error {
	sdk, err := msteams.NewClient(&auth.Config{
		Method: auth.SuppliedTokens, TenantID: tenant, IdentityID: clientID,
		TokenMode: auth.Application, AccessTokens: tokens,
	})
	if err != nil {
		return err
	}
	defer func() { _ = sdk.Close() }()
	if _, err := sdk.GraphAPI.Scope().NewRequest(ctx).SetPathSegments("v1.0", "organization").SetQueryParam("$select", "id").Get(""); err != nil {
		return fmt.Errorf("verify Graph organization access: %w", err)
	}
	result, _, err := sdk.TeamsAdminAPI.TeamsMessagingPolicies.GetById(ctx, "Global")
	if err != nil {
		return fmt.Errorf("verify Teams Admin policy access: %w", err)
	}
	if result == nil || result.Identity == nil || *result.Identity != "Global" {
		return errors.New("Teams Admin returned an unexpected policy identity")
	}
	fmt.Println("Verified Graph organization and Teams Admin Global messaging policy reads.")
	return nil
}

// runChild passes the token pair and app identity in the child process environment.
// It excludes the setup and test app passwords from the inherited environment.
func runChild(ctx context.Context, args []string, tenant, clientID string, tokens map[string]auth.Token) error {
	//nolint:gosec // The operator explicitly selects the program and arguments after --.
	child := exec.CommandContext(ctx, args[0], args[1:]...)
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(key) {
		case "MSTEAMS_SETUP_ADMIN_CLIENT_SECRET", "MSTEAMS_TEST_CLIENT_SECRET",
			"MSTEAMS_TENANT_ID", "MSTEAMS_CLIENT_ID", "MSTEAMS_GRAPH_ACCESS_TOKEN", "MSTEAMS_ADMIN_ACCESS_TOKEN":
			continue
		}
		child.Env = append(child.Env, entry)
	}
	child.Env = append(child.Env, "MSTEAMS_TENANT_ID="+tenant, "MSTEAMS_CLIENT_ID="+clientID,
		"MSTEAMS_GRAPH_ACCESS_TOKEN="+tokens[auth.GraphAudience].AccessToken,
		"MSTEAMS_ADMIN_ACCESS_TOKEN="+tokens[auth.TeamsAdminAudience].AccessToken)
	child.Stdin, child.Stdout, child.Stderr = os.Stdin, os.Stdout, os.Stderr
	return child.Run()
}
