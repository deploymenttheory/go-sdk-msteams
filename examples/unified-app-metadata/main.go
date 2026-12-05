// Command unified-app-metadata reads a JSON unified-app array from standard input
// and prints its expanded manifest names. It makes no network requests.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	unifiedapps "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/unified_apps"
)

func main() {
	var apps []unifiedapps.App
	if err := json.NewDecoder(os.Stdin).Decode(&apps); err != nil {
		log.Fatal(err)
	}
	for _, app := range apps {
		if app.Metadata != nil && app.Metadata.AppName != nil {
			fmt.Println(*app.Metadata.AppName)
		}
	}
}
