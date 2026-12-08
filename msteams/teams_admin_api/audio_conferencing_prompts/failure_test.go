package audioconferencingprompts_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/audio_conferencing_prompts"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

func TestUnitPromptsPatchPreservesStatusAndNeverReplays(t *testing.T) {
	t.Parallel()

	for _, status := range []int{400, 401, 403, 429, 503} {
		run(t, testutil.Case{Name: fmt.Sprintf("patch-error-%d", status), Steps: []testutil.Exchange{wire("PATCH", item, setCommand, json.RawMessage(`{"Identity":"Global","Prompts":[]}`), status, `{"Message":"fixture-private"}`)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			_, r, e := sdk.TeamsAdminAPI.AudioConferencingCustomPrompts.UpdateById(ctx, "Global", resource.UpdateRequest{Settings: resource.Settings{Prompts: policy.Set[[]*resource.Prompt](nil)}})
			var api *client.APIError
			if !errors.As(e, &api) || api.StatusCode != status || strings.Contains(fmt.Sprint(e), "fixture-private") {
				return testutil.Observation{Err: errors.New("status/redaction changed")}
			}
			return testutil.Observation{Response: r}
		}})
	}
}
