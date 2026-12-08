// Run from the repository root: go run ./examples/teams_admin_api/provisioning_diagnostics/SetUserSetting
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
	tenantID, userID, name := "REPLACE_TENANT_ID", "REPLACE_USER_ID", "REPLACE_SETTING_NAME"
	body := json.RawMessage(`{"REPLACE_PROPERTY":"REPLACE_VALUE"}`)
	result, _, callErr := sdk.TeamsAdminAPI.ProvisioningDiagnostics.SetUserSetting(ctx, tenantID, userID, name, body)
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
