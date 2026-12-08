package msteams_test

import (
	"fmt"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
)

// Construction and Close are local: this runnable example never acquires a
// token, reads credentials from the environment or contacts a Microsoft service.
func ExampleNewClient() {
	sdk, err := msteams.NewClient(&auth.Config{
		Method:       auth.ClientSecret,
		TenantID:     "11111111-1111-4111-8111-111111111111",
		ClientID:     "22222222-2222-4222-8222-222222222222",
		ClientSecret: "synthetic-example-secret",
	})
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := sdk.Close(); err != nil {
			panic(err)
		}
	}()
	fmt.Println(sdk.GraphAPI.Scope().Backend(), sdk.TeamsAdminAPI.Scope().Backend())
	// Output: graph teams-admin
}
