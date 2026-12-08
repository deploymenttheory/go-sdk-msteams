package teamsmeetingconfiguration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_meeting_configuration"
)

// The own pinned helper/serializer probe supplies these authored wire branches;
// none is a captured service acceptance or a tenant persistence claim.
func TestUnitContextTypedWriterDropsRawFieldsAndPreservesReadView(t *testing.T) {
	t.Parallel()
	raw := []byte(`{"Id":"c1","PublishedName":37,"Published":1,"Future":true}`)
	var item resource.PublishedEntraAuthenticationContext
	if json.Unmarshal(raw, &item) != nil {
		t.Fatal("own accepted read was rejected")
	}
	body := json.RawMessage(`{"Identity":"Global","PublishedEntraAuthenticationContexts":[{"Identity":null,"Id":"c1","PublishedName":"37","PublishedDescription":null,"EntraName":null,"EntraDescription":null,"Published":true},null]}`)
	run(t, testutil.Case{Name: "typed-context-write", Steps: []testutil.Exchange{compiledWire("PATCH", selected, set, body, 204, "")}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		value, response, err := sdk.TeamsAdminAPI.TeamsMeetingConfigurations.UpdateById(ctx, "Global", resource.UpdateRequest{Settings: resource.Settings{PublishedEntraAuthenticationContexts: policy.Set([]*resource.PublishedEntraAuthenticationContext{&item, nil})}})
		if err == nil && (value != nil || !bytes.Equal(item.RawJSON, raw)) {
			t.Fatal("typed wire mutated raw read view or invented a204model")
		}
		return testutil.Observation{Response: response, Err: err}
	}})
}
