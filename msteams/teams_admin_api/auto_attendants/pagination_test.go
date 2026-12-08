package autoattendants_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	aa "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/auto_attendants"
)

func TestUnitAutoAttendantListAllPreservesPartialInventoryAndBounds(t *testing.T) {
	t.Parallel()
	first := readFile(t, "testdata/list.json")
	// Later pages are synthetic variants of the captured page. Only the attendant
	// identity changes; the original successful response remains byte-identical.
	second := []byte(strings.ReplaceAll(string(first), attendantID, "00000000-0000-4000-8000-000000000009"))
	page := func(skip string, status int, body []byte) testutil.Exchange {
		return wire("GET", attendants+"?First=2&Skip="+skip, "Get-CsAutoAttendant", nil, status, body)
	}
	for _, tc := range []struct {
		name                 string
		steps                []testutil.Exchange
		limits               client.PagingOptions
		want                 error
		items, pages, status int
	}{
		{name: "short-pages-continue", steps: []testutil.Exchange{page("0", 200, first), page("1", 200, second), page("2", 200, []byte(`{"AutoAttendants":[]}`))}, items: 2, pages: 3, status: 200},
		{name: "denied-second-page", steps: []testutil.Exchange{page("0", 200, first), page("1", 403, []byte(`{"code":"Forbidden"}`))}, want: auth.ErrForbidden, items: 1, pages: 1, status: 403},
		{name: "malformed-second-page", steps: []testutil.Exchange{page("0", 200, first), page("1", 200, []byte(`{"AutoAttendants":null}`))}, want: client.ErrDecode, items: 1, pages: 1, status: 200},
		{name: "repeated-page", steps: []testutil.Exchange{page("0", 200, first), page("1", 200, first)}, want: client.ErrContinuationLoop, items: 1, pages: 1, status: 200},
		{name: "item-limit", steps: []testutil.Exchange{page("0", 200, first), page("1", 200, second)}, limits: client.PagingOptions{MaxItems: 1}, want: client.ErrItemLimit, items: 1, pages: 2, status: 200},
		{name: "page-limit", steps: []testutil.Exchange{page("0", 200, first)}, limits: client.PagingOptions{MaxPages: 1}, want: client.ErrPageLimit, items: 1, pages: 1, status: 200},
		{name: "case-insensitive-duplicate", steps: []testutil.Exchange{page("0", 200, []byte(`{"AutoAttendants":[{"Id":"ABC"},{"Id":"abc"}]}`))}, want: client.ErrContinuationLoop, pages: 0, status: 200},
		{name: "null-item", steps: []testutil.Exchange{page("0", 200, []byte(`{"AutoAttendants":[null]}`))}, want: client.ErrDecode, pages: 0, status: 200},
		{name: "missing-identity", steps: []testutil.Exchange{page("0", 200, []byte(`{"AutoAttendants":[{"Name":"Unknown"}]}`))}, want: client.ErrDecode, pages: 0, status: 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run(t, testutil.Case{Name: tc.name, Steps: append([]testutil.Exchange{discovery(t)}, tc.steps...), Want: testutil.Expected{Status: tc.status, Error: tc.want}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				first := int32(2)
				result, err := sdk.TeamsAdminAPI.AutoAttendants.ListAll(ctx, &aa.ListOptions{First: &first}, tc.limits)
				if len(result.Items) != tc.items || result.Pages != tc.pages {
					t.Fatalf("incomplete page prefix/count lost: items=%d pages=%d", len(result.Items), result.Pages)
				}
				if len(result.Items) > 0 && (result.Items[0].ID == nil || *result.Items[0].ID != attendantID || result.Items[0].RawFields["TenantId"] == nil) {
					t.Fatal("captured attendant identity or original fields lost")
				}
				return testutil.Observation{Response: result.Response, Err: err}
			}})
		})
	}
}

func TestUnitAutoAttendantListAllRetainsOptionsWithoutChangingCaller(t *testing.T) {
	t.Parallel()
	first, skip := int32(2), int32(7)
	filter, sort, off := "Support", "Name", false
	options := &aa.ListOptions{First: &first, Skip: &skip, ExcludeContent: &off, NameFilter: &filter, SortBy: &sort, Descending: &off, IncludeStatus: &off}
	query := "?Descending=False&ExcludeContent=False&First=2&IncludeStatus=False&NameFilter=Support&Skip=7&SortBy=Name"
	run(t, testutil.Case{Name: "preserved-list-options", Steps: []testutil.Exchange{discovery(t), wire("GET", attendants+query, "Get-CsAutoAttendant", nil, 200, []byte(`{"AutoAttendants":[]}`))}, Want: testutil.Expected{Status: 200}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		result, err := sdk.TeamsAdminAPI.AutoAttendants.ListAll(ctx, options, client.PagingOptions{})
		if result.Items == nil || len(result.Items) != 0 || result.Pages != 1 || first != 2 || skip != 7 || filter != "Support" || sort != "Name" || off {
			t.Fatal("empty inventory or caller list options changed")
		}
		return testutil.Observation{Response: result.Response, Err: err}
	}})
}

func TestUnitAutoAttendantListAllDefaultsAndOffsetOverflow(t *testing.T) {
	t.Parallel()
	run(t, testutil.Case{Name: "default-page-size", Steps: []testutil.Exchange{discovery(t), wire("GET", attendants+"?First=25&Skip=0", "Get-CsAutoAttendant", nil, 200, []byte(`{"AutoAttendants":[]}`))}, Want: testutil.Expected{Status: 200}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		result, err := sdk.TeamsAdminAPI.AutoAttendants.ListAll(ctx, nil, client.PagingOptions{})
		return testutil.Observation{Response: result.Response, Err: err}
	}})
	first, skip := int32(2), int32(1<<31-1)
	run(t, testutil.Case{Name: "offset-overflow", Steps: []testutil.Exchange{discovery(t), wire("GET", attendants+"?First=2&Skip=2147483647", "Get-CsAutoAttendant", nil, 200, readFile(t, "testdata/list.json"))}, Want: testutil.Expected{Status: 200, Error: client.ErrPagination}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		result, err := sdk.TeamsAdminAPI.AutoAttendants.ListAll(ctx, &aa.ListOptions{First: &first, Skip: &skip}, client.PagingOptions{})
		if len(result.Items) != 1 || result.Pages != 1 || skip != 1<<31-1 {
			t.Fatal("offset overflow lost observed prefix or changed caller offset")
		}
		return testutil.Observation{Response: result.Response, Err: err}
	}})
}

func TestUnitAutoAttendantListAllInvalidInputsAndCancellationStayLocal(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		options *aa.ListOptions
		limits  client.PagingOptions
		want    error
	}{
		{options: &aa.ListOptions{First: ptr(int32(0))}, want: aa.ErrInput},
		{options: &aa.ListOptions{Skip: ptr(int32(-1))}, want: aa.ErrInput},
		{limits: client.PagingOptions{MaxPages: -1}, want: client.ErrPagination},
		{limits: client.PagingOptions{MaxItems: -1}, want: client.ErrPagination},
		{limits: client.PagingOptions{Style: client.LinkPaging}, want: client.ErrPagination},
		{limits: client.PagingOptions{Parameter: "skip"}, want: client.ErrPagination},
		{limits: client.PagingOptions{ExpectedStatus: 202}, want: client.ErrPagination},
	} {
		run(t, testutil.Case{Name: "local-invalid-list-all", Want: testutil.Expected{Error: tc.want}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			result, err := sdk.TeamsAdminAPI.AutoAttendants.ListAll(ctx, tc.options, tc.limits)
			return testutil.Observation{Response: result.Response, Err: err}
		}})
	}
	var service *aa.Service
	//nolint:staticcheck // A nil context is the guarded input.
	if _, err := service.ListAll(nil, nil, client.PagingOptions{}); !errors.Is(err, client.ErrNilContext) {
		t.Fatal("nil context accepted")
	}
	if _, err := service.ListAll(t.Context(), nil, client.PagingOptions{}); !errors.Is(err, client.ErrClosed) {
		t.Fatal("nil service accepted")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := service.ListAll(ctx, nil, client.PagingOptions{}); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled traversal did not stop locally")
	}
}
