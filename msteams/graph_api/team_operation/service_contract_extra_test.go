package teamoperation_test

import (
	"context"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	operation "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team_operation"
)

func TestUnitConfiguredGraphCloudAndModeOwnTheBetaRequest(t *testing.T) {
	t.Parallel()
	for _, cloud := range []string{"commercial", "gcch", "china"} {
		for _, mode := range []auth.Mode{auth.Application, auth.Delegated} {
			t.Run(cloud+"/"+string(mode), func(t *testing.T) {
				env, err := auth.ResolveEnvironment(cloud, nil)
				if err != nil {
					t.Fatal(err)
				}
				step := wire(200, body("succeeded"))
				step.Request.URL = env.Endpoints.Graph + path()
				step.Request.Audience = env.Endpoints.Graph
				run(t, testutil.Case{Name: "configured-cloud", Cloud: cloud, Mode: mode, Steps: []testutil.Exchange{step}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
					v, r, e := sdk.GraphAPI.TeamOperations.GetById(ctx, teamID, operationID)

					return testutil.Observation{Value: v, Response: r, Err: e}
				}, Want: testutil.Expected{Status: 200}})
			})
		}
	}
}

func TestUnitClosedWrongBackendAndInvalidTeamAreLocal(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"closed", "wrong-backend", "nil-service", "invalid-team"} {
		t.Run(name, func(t *testing.T) {
			expected := client.ErrClosed
			if name == "wrong-backend" {
				expected = client.ErrDestination
			}
			if name == "invalid-team" {
				expected = client.ErrRequest
			}
			run(t, testutil.Case{Name: name, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				s := sdk.GraphAPI.TeamOperations
				id := teamID
				switch name {
				case "closed":
					if e := sdk.Close(); e != nil {
						return testutil.Observation{Err: e}
					}
				case "wrong-backend":
					s = operation.NewService(sdk.TeamsAdminAPI.Scope())
				case "nil-service":
					s = nil
				case "invalid-team":
					id = "../team"
				}
				v, r, e := s.GetById(ctx, id, operationID)
				return testutil.Observation{Value: v, Response: r, Err: e}
			}, Want: testutil.Expected{Error: expected}})
		})
	}
}
