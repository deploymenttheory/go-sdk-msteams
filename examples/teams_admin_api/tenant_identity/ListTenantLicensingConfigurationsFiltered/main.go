// Run from the repository root: go run ./examples/teams_admin_api/tenant_identity/ListTenantLicensingConfigurationsFiltered
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
)

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run() error {
	authConfig, err := msteams.LoadAuthConfigFromFile("examples/config.local.json")
	if err != nil {
		return err
	}
	sdk, err := msteams.NewClient(authConfig)
	if err != nil {
		return err
	}
	defer func() { _ = sdk.Close() }()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	pattern := "*"
	configurations, _, callErr := sdk.TeamsAdminAPI.TenantIdentity.ListTenantLicensingConfigurationsFiltered(ctx, pattern)
	// Configuration settings are retained in RawFields; no HTTP request/response is serialized.
	result := make([]map[string]json.RawMessage, 0, len(configurations))
	for _, configuration := range configurations {
		if configuration != nil {
			result = append(result, configuration.RawFields)
		}
	}
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
