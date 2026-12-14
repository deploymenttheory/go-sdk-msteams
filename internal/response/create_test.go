package response

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

func TestUnitReadCreatedUsesMatchedIdentity(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	receipt := &resty.Response{RawResponse: &http.Response{StatusCode: http.StatusCreated}, Request: &resty.Request{IsResponseDoNotParse: true}}
	type policy struct{ description string }
	detail := &policy{description: "saved settings"}
	calls := 0
	got, returned, err := ReadCreated(ctx, nil, receipt, nil, "Example",
		func(ctx context.Context) ([]string, *resty.Response, error) {
			calls++
			return []string{"Global", "Tag:Example 2", "", "tag:EXAMPLE"}, nil, ctx.Err()
		},
		func(id string) string { return id },
		func(ctx context.Context, id string) (*policy, *resty.Response, error) {
			if calls != 1 || id != "tag:EXAMPLE" {
				t.Fatalf("GET followed %d list calls and used %q", calls, id)
			}
			return detail, &resty.Response{RawResponse: &http.Response{StatusCode: http.StatusOK}}, ctx.Err()
		},
	)
	if got != detail || returned != receipt || err != nil {
		t.Fatalf("create did not return the detail and original receipt: %v", err)
	}
}

func TestUnitReadCreatedPreservesAcceptedReceiptOnReadFailure(t *testing.T) {
	t.Parallel()
	denied := &client.APIError{Backend: client.TeamsAdmin, StatusCode: http.StatusForbidden}
	cases := []struct {
		name     string
		items    []string
		listErr  error
		getErr   error
		wantText string
	}{
		{name: "missing", items: []string{"Global", "Tag:Example-suffix"}, wantText: "missing from the list"},
		{name: "ambiguous", items: []string{"Example", "Tag:Example"}, wantText: "multiple listed identities"},
		{name: "list denied", listErr: denied, wantText: "listing"},
		{name: "detail denied", items: []string{"Tag:Example"}, getErr: denied, wantText: "reading"},
		{name: "empty detail", items: []string{"Tag:Example"}, wantText: "returned no resource"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			receipt := &resty.Response{RawResponse: &http.Response{StatusCode: http.StatusCreated}, Request: &resty.Request{IsResponseDoNotParse: true}}
			got, returned, err := ReadCreated(t.Context(), nil, receipt, nil, "Example",
				func(context.Context) ([]string, *resty.Response, error) {
					return tc.items, nil, tc.listErr
				},
				func(id string) string { return id },
				func(context.Context, string) (*string, *resty.Response, error) {
					return nil, nil, tc.getErr
				},
			)
			if got != nil || returned != receipt || err == nil || !strings.Contains(err.Error(), tc.wantText) {
				t.Fatalf("read-back failure lost its accepted create receipt: %v", err)
			}
			if cause := errors.Join(tc.listErr, tc.getErr); cause != nil && !errors.Is(err, denied) {
				t.Fatalf("read-back failure lost its API error: %v", err)
			}
		})
	}
}
