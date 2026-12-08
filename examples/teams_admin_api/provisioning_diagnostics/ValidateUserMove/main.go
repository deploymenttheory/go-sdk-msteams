// Run from the repository root: go run ./examples/teams_admin_api/provisioning_diagnostics/ValidateUserMove
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/provisioning_diagnostics"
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
	request := resource.ValidateUserMoveRequest{UserMove: resource.UserMove{TenantID: "REPLACE_TENANT_ID", UserSipURI: "sip:REPLACE_USER_UPN"}, CmdletVersion: "REPLACE_VERSION", LocalDeployment: resource.LocalDeployment{PresenceFqdn: "REPLACE_PRESENCE_FQDN", RegistrarFqdn: "REPLACE_REGISTRAR_FQDN"}, MoveToCloud: true}
	result, _, callErr := sdk.TeamsAdminAPI.ProvisioningDiagnostics.ValidateUserMove(ctx, request)
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
