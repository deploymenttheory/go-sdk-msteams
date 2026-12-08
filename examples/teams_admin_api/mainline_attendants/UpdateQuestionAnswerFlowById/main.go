// Run from the repository root: go run ./examples/teams_admin_api/mainline_attendants/UpdateQuestionAnswerFlowById
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/mainline_attendants"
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
	// EncodeKnowledgeBase only formats caller input; it makes no HTTP request.
	knowledgeBase, err := resource.EncodeKnowledgeBase(resource.KnowledgeBase{URLs: []resource.KnowledgeBaseURL{{URL: "https://contoso.com/support", Description: "Customer support information"}}})
	if err != nil {
		return err
	}
	request := resource.UpdateQuestionAnswerFlowRequest{
		Name: new("Manual SDK answers"), Description: new("Answer support questions"), KnowledgeBase: &knowledgeBase,
		RelatedConfigurationIDs: []resource.RelatedConfiguration{{ID: new("REPLACE_AUTO_ATTENDANT_ID")}},
	}
	result, _, callErr := sdk.TeamsAdminAPI.MainlineAttendants.UpdateQuestionAnswerFlowById(ctx, "REPLACE_RESOURCE_ID", request)
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return callErr
}
