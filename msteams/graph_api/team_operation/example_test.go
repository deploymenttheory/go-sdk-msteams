package teamoperation_test

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	operation "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team_operation"
)

// Compile-only: the application supplies its configured client and observed IDs.
func ExampleService_GetById() {
	read := func(ctx context.Context, sdk *msteams.Client, teamID, operationID string) (*operation.Operation, error) {
		value, _, err := sdk.GraphAPI.TeamOperations.GetById(ctx, teamID, operationID)
		return value, err // A failed remote operation is still a readable resource.
	}
	_ = read
}
