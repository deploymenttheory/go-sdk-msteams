// Run from the repository root: go run ./examples/teams_admin_api/policy_assignments/MoveOCENgtProvInstance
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
	// This action changes service-wide provisioning traffic between both sides.

	result, _, callErr := sdk.TeamsAdminAPI.PolicyAssignments.MoveOCENgtProvInstance(ctx, oce, region, 50, 50)
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
