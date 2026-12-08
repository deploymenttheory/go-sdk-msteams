// Run from the repository root: go run ./examples/teams_admin_api/sip_devices_gateway/CreateDeviceTaggingRequest
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/sip_devices_gateway"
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
	result, _, callErr := sdk.TeamsAdminAPI.SIPDevicesGateway.CreateDeviceTaggingRequest(ctx, "REPLACE_TARGET_REGION", resource.DeviceTaggingRequest{
		OCEUserName: new("device@contoso.com"),
		HardwareID:  new("REPLACE_HARDWARE_ID"),
		TenantID:    new("REPLACE_TENANT_ID"),
		SdhRegion:   new("REPLACE_REGION"),
		IcmID:       new("REPLACE_INCIDENT_ID"),
	})
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
