// Run from the repository root: go run ./examples/graph_api/app_catalog/UpdateById
package main

import (
	"context"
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

	packageBytes, err := os.ReadFile("REPLACE_APP_PACKAGE.zip")
	if err != nil {
		return err
	}
	response, callErr := sdk.GraphAPI.AppCatalog.UpdateById(ctx, "REPLACE_CATALOG_APP_ID", packageBytes)
	if response != nil {
		fmt.Println("HTTP", response.StatusCode())
	}
	return callErr
}
