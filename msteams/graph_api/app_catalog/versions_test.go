package appcatalog_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	ac "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/app_catalog"
)

func TestUnitAppVersionSubmissionPreservesReviewAndReceipts(t *testing.T) {
	t.Parallel()
	// Authored fixture based on the documented Graph response; not a live capture.
	submitted := readFile(t, "testdata/version_submitted.json")
	on, off := true, false
	for _, tc := range []struct {
		name       string
		review     *bool
		query      string
		status     int
		body       []byte
		want       error
		definition bool
	}{
		{name: "publish-missing-manifest", status: 204, want: client.ErrDecode},
		{name: "publish-explicit-missing-manifest", review: &off, query: "?requiresReview=false", status: 204, want: client.ErrDecode},
		{name: "review", review: &on, query: "?requiresReview=true", status: 201, body: submitted, definition: true},
		{name: "review-was-not-submitted", review: &on, query: "?requiresReview=true", status: 204, want: ac.ErrResponse},
		{name: "unexpected-review", status: 201, body: submitted, want: ac.ErrResponse},
		{name: "unauthorized-no-refresh", status: 401, body: []byte(`{"error":{"code":"InvalidAuthenticationToken"}}`), want: auth.ErrUnauthenticated},
		{name: "forbidden", status: 403, body: []byte(`{"error":{"code":"Forbidden"}}`), want: auth.ErrForbidden},
		{name: "throttled-no-replay", status: 429, body: []byte(`{"error":{"code":"TooManyRequests"}}`), want: &client.APIError{Backend: client.Graph, StatusCode: 429}},
		{name: "unavailable-no-replay", status: 503, body: []byte(`{"error":{"code":"ServiceUnavailable"}}`), want: &client.APIError{Backend: client.Graph, StatusCode: 503}},
		{name: "unexpected-ok", status: 200, body: submitted, want: ac.ErrResponse},
		{name: "unexpected-accepted", status: 202, want: ac.ErrResponse},
		{name: "malformed-created", review: &on, query: "?requiresReview=true", status: 201, body: []byte(`{`), want: client.ErrDecode},
		{name: "null-created", review: &on, query: "?requiresReview=true", status: 201, body: []byte(`null`), want: client.ErrDecode},
		{name: "empty-created", review: &on, query: "?requiresReview=true", status: 201, want: client.ErrDecode},
		{name: "missing-identity", review: &on, query: "?requiresReview=true", status: 201, body: []byte(`{"version":"1.0.1"}`), want: client.ErrDecode},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := testutil.Expected{Status: tc.status, Error: tc.want}
			// API errors compare diagnostics rather than pointer identity.
			var api *client.APIError
			if errors.As(tc.want, &api) {
				want.Error = nil
				want.APIError = api
				if tc.status == 429 {
					api.Codes = []string{"TooManyRequests"}
				} else {
					api.Codes = []string{"ServiceUnavailable"}
				}
			}
			run(t, testutil.Case{Name: tc.name, Mode: auth.Delegated,
				Steps: []testutil.Exchange{upload("POST", route+"/"+appID+"/appDefinitions"+tc.query, tc.status, tc.body)}, Want: want,
				Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
					definition, response, err := sdk.GraphAPI.AppCatalog.SubmitVersion(ctx, appID, ac.VersionRequest{Package: pkg, RequiresReview: tc.review})
					if tc.definition && (definition == nil || definition.ID == nil || *definition.ID != "fixture-definition-1" || definition.Version == nil || *definition.Version != "1.0.1" || definition.PublishingState == nil || *definition.PublishingState != "submitted" || string(definition.RawFields["futureFlag"]) != "false") {
						t.Fatal("submitted version or future fields lost")
					}
					if tc.name == "missing-identity" && (definition == nil || definition.Version == nil || *definition.Version != "1.0.1") {
						t.Fatal("partial accepted definition lost on missing ID")
					}
					if tc.status == 204 && definition != nil {
						t.Fatal("empty receipt fabricated a definition")
					}
					return testutil.Observation{Response: response, Err: err}
				}})
		})
	}
}

func TestUnitAppVersionValidationAndModeStayLocal(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		id   string
		pkg  []byte
		mode auth.Mode
		want error
	}{
		{"empty-id", "", pkg, auth.Delegated, ac.ErrInput},
		{"path-id", "a/b", pkg, auth.Delegated, ac.ErrInput},
		{"missing-package", appID, nil, auth.Delegated, ac.ErrInput},
		{"application-mode", appID, pkg, auth.Application, auth.ErrUnsupportedOperationMode},
	} {
		run(t, testutil.Case{Name: tc.name, Mode: tc.mode, Want: testutil.Expected{Error: tc.want},
			Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				_, response, err := sdk.GraphAPI.AppCatalog.SubmitVersion(ctx, tc.id, ac.VersionRequest{Package: tc.pkg})
				return testutil.Observation{Response: response, Err: err}
			}})
	}
	var service *ac.Service
	//nolint:staticcheck // Deliberately verify the nil-context guard.
	if _, _, err := service.SubmitVersion(nil, appID, ac.VersionRequest{Package: pkg}); !errors.Is(err, client.ErrNilContext) {
		t.Fatal("nil context accepted")
	}
	if _, _, err := service.SubmitVersion(t.Context(), appID, ac.VersionRequest{Package: pkg}); !errors.Is(err, client.ErrClosed) {
		t.Fatal("nil service accepted")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, err := service.SubmitVersion(ctx, appID, ac.VersionRequest{Package: pkg}); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled submission reached I/O")
	}
}

func TestUnitAppVersionWithdrawalNeverDeletesParentOrReplays(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		status int
		want   error
	}{
		{"withdraw-review", 204, nil},
		{"unexpected-ok", 200, ac.ErrResponse},
		{"throttled-no-replay", 429, nil},
		{"unavailable-no-replay", 503, nil},
		{"unauthorized", 401, auth.ErrUnauthenticated},
		{"forbidden", 403, auth.ErrForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := testutil.Expected{Status: tc.status, Error: tc.want}
			if tc.status == 429 || tc.status == 503 {
				want.APIError = &client.APIError{Backend: client.Graph, StatusCode: tc.status}
			}
			run(t, testutil.Case{Name: tc.name, Mode: auth.Delegated,
				Steps: []testutil.Exchange{{Request: testutil.WireRequest{
					Method: http.MethodDelete, URL: route + "/" + appID + "/appDefinitions/fixture-definition-1",
					Audience: auth.GraphAudience, Headers: http.Header{"Accept": {"application/json"}},
				}, Reply: reply(tc.status, nil)}},
				Want: want,
				Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
					response, err := sdk.GraphAPI.AppCatalog.WithdrawVersion(ctx, appID, "fixture-definition-1")
					return testutil.Observation{Response: response, Err: err}
				}})
		})
	}
	for _, tc := range []struct {
		name, id, definition string
		mode                 auth.Mode
		want                 error
	}{
		{"empty-app", "", "definition", auth.Delegated, ac.ErrInput},
		{"empty-definition", appID, "", auth.Delegated, ac.ErrInput},
		{"unsafe-definition", appID, "../definition", auth.Delegated, ac.ErrInput},
		{"application", appID, "definition", auth.Application, auth.ErrUnsupportedOperationMode},
	} {
		run(t, testutil.Case{Name: tc.name, Mode: tc.mode, Want: testutil.Expected{Error: tc.want},
			Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				response, err := sdk.GraphAPI.AppCatalog.WithdrawVersion(ctx, tc.id, tc.definition)
				return testutil.Observation{Response: response, Err: err}
			}})
	}
}

func TestUnitEmptyAppVersionSubmissionReadsThePublishedVersion(t *testing.T) {
	t.Parallel()
	archive := packageWithManifest(t)
	version := readFile(t, "testdata/version_submitted.json")
	query := url.Values{"$filter": {(ac.ListOptions{ID: appID}).Filter()}, "$expand": {"appDefinitions"}}
	post := upload(http.MethodPost, route+"/"+appID+"/appDefinitions", 204, nil)
	post.Request.Binary = archive
	list := `{"value":[{"id":"` + appID + `","appDefinitions":[{"id":"older","version":"1.0.0"},` + string(version) + `]}]}`
	run(t, testutil.Case{Name: "version-read-back", Mode: auth.Delegated,
		Steps: []testutil.Exchange{post, get(route+"?"+query.Encode(), 200, []byte(list))},
		Want:  testutil.Expected{Status: 204},
		Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			value, receipt, err := sdk.GraphAPI.AppCatalog.SubmitVersion(ctx, appID, ac.VersionRequest{Package: archive})
			if err == nil && (value == nil || value.ID == nil || *value.ID != "fixture-definition-1" || string(value.RawFields["futureFlag"]) != "false") {
				t.Fatal("create lost the matching app definition")
			}
			return testutil.Observation{Response: receipt, Err: err}
		},
	})
}
