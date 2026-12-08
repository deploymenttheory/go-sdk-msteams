package team_test

import (
	"errors"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team"
	"github.com/go-resty/resty/v2"
)

func TestUnitJoinedTeamsRequestHasNoInitialODataOnDenial(t *testing.T) {
	t.Parallel()
	sdk, _, calls := fixture(t, "commercial", auth.Application, exchange{method: "GET", path: "/v1.0/users/" + userID + "/joinedTeams", status: 403, body: `{"error":{"code":"UnitRequestDenied"}}`})
	result, err := sdk.GraphAPI.Teams.ListJoinedAll(t.Context(), userID, client.PagingOptions{})
	if !errors.Is(err, auth.ErrForbidden) || *calls != 1 || result.Pages != 0 || len(result.Items) != 0 {
		t.Fatal("denied joined-team read fabricated projections or pagination")
	}
}

func TestUnitJoinedTeamsRejectInvalidBoundsAndSuccessfulNon200(t *testing.T) {
	t.Parallel()
	sdk, provider, _ := fixture(t, "commercial", auth.Application)
	if _, err := sdk.GraphAPI.Teams.NewJoinedPager("../private", client.PagingOptions{}); !errors.Is(err, client.ErrRequest) {
		t.Fatal("invalid directory user ID accepted")
	}
	if _, err := sdk.GraphAPI.Teams.NewJoinedPager(userID, client.PagingOptions{MaxPages: -1}); !errors.Is(err, client.ErrPagination) {
		t.Fatal("invalid paging bounds accepted")
	}
	if provider.calls != 0 {
		t.Fatal("joined pager construction acquired credentials")
	}
	for _, status := range []int{202, 206} {
		sdk, _, _ := fixture(t, "commercial", auth.Application, exchange{method: "GET", path: "/v1.0/users/" + userID + "/joinedTeams", status: status, body: `{"value":[]}`})
		result, err := sdk.GraphAPI.Teams.ListJoinedAll(t.Context(), userID, client.PagingOptions{})
		if !errors.Is(err, client.ErrPageStatus) || len(result.Items) != 0 || result.Response == nil || result.Response.StatusCode() != status {
			t.Fatal("unexpected success established a complete joined collection")
		}
	}
}

func TestUnitListsReturnOnePageWithoutFollowingContinuation(t *testing.T) {
	for _, joined := range []bool{false, true} {
		path := "/v1.0/teams"
		if joined {
			path = "/v1.0/users/" + userID + "/joinedTeams"
		}
		next := "https://graph.microsoft.com" + path + "?$skiptoken=opaque"
		sdk, _, calls := fixture(t, "commercial", auth.Application, exchange{method: "GET", path: path, protocolSource: "https://learn.microsoft.com/en-us/graph/api/teams-list?view=graph-rest-1.0; https://learn.microsoft.com/en-us/graph/api/user-list-joinedteams?view=graph-rest-1.0", status: 200, body: `{"value":[{"id":"` + teamID + `"}],"@odata.nextLink":"` + next + `"}`})
		var page *team.ListPage
		var err error
		if joined {
			page, _, err = sdk.GraphAPI.Teams.ListJoined(t.Context(), userID)
		} else {
			page, _, err = sdk.GraphAPI.Teams.List(t.Context(), team.ListOptions{})
		}
		if err != nil || page == nil || len(page.Items) != 1 || page.NextLink != next || *calls != 1 {
			t.Fatalf("single page: %v", err)
		}
	}
}

func TestUnitExplicitListAllFollowsContinuation(t *testing.T) {
	next := "https://graph.microsoft.com/v1.0/teams?$skiptoken=opaque"
	sdk, _, calls := fixture(t, "commercial", auth.Application,
		exchange{method: "GET", path: "/v1.0/teams", protocolSource: "https://learn.microsoft.com/en-us/graph/api/teams-list?view=graph-rest-1.0; https://learn.microsoft.com/en-us/graph/api/user-list-joinedteams?view=graph-rest-1.0", status: 200, body: `{"value":[{"id":"` + teamID + `"}],"@odata.nextLink":"` + next + `"}`},
		exchange{method: "GET", path: "/v1.0/teams", query: map[string][]string{"$skiptoken": {"opaque"}}, protocolSource: "https://learn.microsoft.com/en-us/graph/api/teams-list?view=graph-rest-1.0; https://learn.microsoft.com/en-us/graph/api/user-list-joinedteams?view=graph-rest-1.0", status: 200, body: `{"value":[]}`},
	)
	result, err := sdk.GraphAPI.Teams.ListAll(t.Context(), team.ListOptions{MaxPages: 2})
	if err != nil || len(result.Items) != 1 || result.Pages != 2 || *calls != 2 {
		t.Fatalf("aggregate: %v", err)
	}
}

func TestUnitSinglePageErrorsRetainResponse(t *testing.T) {
	for _, joined := range []bool{false, true} {
		path := "/v1.0/teams"
		if joined {
			path = "/v1.0/users/" + userID + "/joinedTeams"
		}
		for _, tc := range []struct {
			status int
			body   string
			want   error
		}{
			{200, `{"value":null}`, client.ErrDecode},
			{202, `{"value":[]}`, team.ErrUnexpectedStatus},
			{403, `{"error":{"code":"Denied"}}`, auth.ErrForbidden},
		} {
			sdk, _, calls := fixture(t, "commercial", auth.Application, exchange{method: "GET", path: path, status: tc.status, body: tc.body})
			var page *team.ListPage
			var response *resty.Response
			var err error
			if joined {
				page, response, err = sdk.GraphAPI.Teams.ListJoined(t.Context(), userID)
			} else {
				page, response, err = sdk.GraphAPI.Teams.List(t.Context(), team.ListOptions{})
			}
			if !errors.Is(err, tc.want) || page != nil || response == nil || response.StatusCode() != tc.status || *calls != 1 {
				t.Fatalf("page error lost response or followed continuation: %v", err)
			}
		}
	}
}
