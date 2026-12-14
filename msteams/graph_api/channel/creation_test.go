package channel_test

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/channel"
)

func TestUnitSharedCreateReturnsReceiptWithoutStatusRead(t *testing.T) {
	t.Parallel()
	for _, header := range []string{"Location", "Content-Location"} {
		for _, location := range []string{
			"/teams('" + teamID + "')/operations('job')",
			"/beta/teams/" + teamID + "/operations/job",
			base + "/operations/job",
		} {
			step := wire("POST", base+"/channels", `{"displayName":"Fixture","membershipType":"shared"}`, 202, "")
			step.Reply.Headers.Set(header, location)
			run(t, testutil.Case{Name: "receipt", Steps: []testutil.Exchange{step},
				Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
					value, response, err := sdk.GraphAPI.Channels.Create(ctx, teamID, channel.CreateRequest{DisplayName: "Fixture", MembershipType: channel.Shared})
					if err != nil || value == nil || value.Channel != nil || value.Receipt == nil {
						t.Fatalf("shared submission did not return only a receipt: %v", err)
					}
					if value.Receipt.TeamID != teamID || value.Receipt.OperationID != "job" || value.Receipt.Location == "" {
						t.Fatal("receipt lost the server identifiers or location")
					}
					return testutil.Observation{Response: response, Err: err}
				}, Want: testutil.Expected{Status: 202}})
		}
	}
}

func TestUnitMalformedReceiptPreservesAcceptedResponse(t *testing.T) {
	t.Parallel()
	for i, location := range []string{
		"", "//foreign.invalid/beta/teams/x/operations/job",
		"https://foreign.invalid/beta/teams/" + teamID + "/operations/job",
		"/v1.0/teams/" + teamID + "/operations/job",
		"/beta/teams/" + userID + "/operations/job", "/beta/users/" + userID,
		"/beta/teams/" + teamID + "/operations/job?secret=x",
		"/beta/teams/" + teamID + "/operations/job#x",
	} {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			step := wire("POST", base+"/channels", `{"displayName":"Fixture","membershipType":"shared"}`, 202, "")
			step.Reply.Headers.Set("Location", location)
			if location != "" {
				// A present invalid Location must not be hidden by a valid fallback.
				step.Reply.Headers.Set("Content-Location", base+"/operations/job")
			}
			run(t, testutil.Case{Name: "invalid-receipt", Steps: []testutil.Exchange{step},
				Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
					value, response, err := sdk.GraphAPI.Channels.Create(ctx, teamID, channel.CreateRequest{DisplayName: "Fixture", MembershipType: channel.Shared})
					if value != nil {
						t.Fatal("malformed receipt fabricated a successful result")
					}
					return testutil.Observation{Response: response, Err: err}
				}, Want: testutil.Expected{Status: 202, Error: client.ErrOperation}})
		})
	}
}

func TestUnitSynchronousCreateReadsBackOnlyAnEmptyResponse(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, body string
		want       error
	}{
		{"created", `{"id":"created","membershipType":"standard"}`, nil},
		{"empty", "", nil},
		{"malformed", `{`, client.ErrDecode},
		{"null", `null`, client.ErrDecode},
		{"no-identity", `{}`, client.ErrDecode},
	} {
		t.Run(tc.name, func(t *testing.T) {
			steps := []testutil.Exchange{wire("POST", base+"/channels", `{"displayName":"Fixture","membershipType":"standard"}`, 201, tc.body)}
			if tc.name == "empty" {
				const saved = `{"id":"created","displayName":"Fixture","membershipType":"standard"}`
				steps = append(steps, wire("GET", base+"/channels", "", 200, `{"value":[`+saved+`]}`),
					wire("GET", base+"/channels/created", "", 200, saved))
			}
			run(t, testutil.Case{Name: tc.name,
				Steps: steps,
				Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
					value, response, err := sdk.GraphAPI.Channels.Create(ctx, teamID, channel.CreateRequest{DisplayName: "Fixture"})
					if tc.want != nil && value != nil {
						t.Fatal("failed decode returned a resource")
					}
					if tc.want == nil && (value == nil || value.Receipt != nil || value.Channel == nil || value.Channel.ID != "created") {
						t.Fatal("synchronous create did not expose its channel")
					}
					return testutil.Observation{Response: response, Err: err}
				}, Want: testutil.Expected{Status: 201, Body: []byte(tc.body), Error: tc.want}})
		})
	}
}

func TestUnitIncomingListReadsOnePageAndAggregateFollowsExplicitly(t *testing.T) {
	t.Parallel()
	next := base + "/incomingChannels?$skiptoken=next"
	first := wire("GET", base+"/incomingChannels", "", 200, `{"value":[{"id":"first"}],"@odata.nextLink":"`+next+`"}`)
	run(t, testutil.Case{Name: "one-incoming-page", Steps: []testutil.Exchange{first},
		Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			page, response, err := sdk.GraphAPI.Channels.ListIncoming(ctx, teamID, channel.ReadOptions{})
			if page == nil || page.NextLink != next {
				t.Fatal("single page lost continuation metadata")
			}
			return testutil.Observation{Value: page.Items, Response: response, Err: err}
		}, Want: testutil.Expected{Status: 200, JSON: json.RawMessage(`[{"id":"first"}]`)}})
	run(t, testutil.Case{Name: "all-incoming-pages", Steps: []testutil.Exchange{first, wire("GET", next, "", 200, `{"value":[{"id":"second"}]}`)},
		Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			listed, err := sdk.GraphAPI.Channels.ListIncomingAll(ctx, teamID, channel.ReadOptions{}, client.PagingOptions{MaxPages: 2})
			return testutil.Observation{Value: listed.Items, Response: listed.Response, Err: err}
		}, Want: testutil.Expected{Status: 200, JSON: json.RawMessage(`[{"id":"first"},{"id":"second"}]`)}})
}
