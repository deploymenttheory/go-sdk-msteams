package sharedchannel_test

import (
	"context"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
)

func TestUnitAllowedMembersListReadsOnePage(t *testing.T) {
	t.Parallel()
	path := base() + "/" + targetID + "/allowedMembers"
	next := auth.GraphAudience + path + "?$skiptoken=next"
	run(t, testutil.Case{Name: "one-allowed-members-page", Steps: []testutil.Exchange{wire("GET", path, 200, `{"value":[{"id":"membership","roles":[]}],"@odata.nextLink":"`+next+`"}`)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		value, response, err := sdk.GraphAPI.ChannelShares.ListAllowedMembers(ctx, hostID, channelID, targetID, client.PagingOptions{})
		if err == nil && (value == nil || len(value.Items) != 1 || value.NextLink != next) {
			t.Fatal("allowed-members page lost")
		}
		return testutil.Observation{Response: response, Err: err}
	}, Want: testutil.Expected{Status: 200}})
}
