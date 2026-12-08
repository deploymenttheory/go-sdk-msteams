// Run from the repository root: go run ./examples/teams_admin_api/policy_assignments/RefreshOCEGroupUsers
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy_assignments"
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
	// Select the target tenant and an environment matching your configured cloud.
	oce := resource.OCEContext{TenantID: "REPLACE_TARGET_TENANT_GUID", Environment: resource.OCEMultiTenant}
	region := resource.RegionEMEA

	result, _, callErr := sdk.TeamsAdminAPI.PolicyAssignments.RefreshOCEGroupUsers(ctx, oce, "REPLACE_GROUP_GUID", region, resource.OCERefreshOptions{UserID: new("REPLACE_USER_GUID"), PolicyType: new("TeamsMessagingPolicy")})
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
