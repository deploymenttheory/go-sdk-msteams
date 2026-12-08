package appcatalog_test

import (
	"context"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	ac "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/app_catalog"
)

func TestUnitCatalogListReadsOnePageAndPreservesNullRows(t *testing.T) {
	t.Parallel()
	next := route + "?$skiptoken=next"
	run(t, testutil.Case{Name: "one-catalog-page", Steps: []testutil.Exchange{get(route, 200, []byte(`{"value":[null,`+created+`],"@odata.nextLink":"`+next+`"}`))}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		value, response, err := sdk.GraphAPI.AppCatalog.List(ctx, ac.ListOptions{})
		if err == nil && (value == nil || len(value.Items) != 2 || value.Items[0] != nil || value.Items[1].ID == nil || *value.Items[1].ID != appID || value.NextLink != next) {
			t.Fatal("native catalog page changed")
		}
		return testutil.Observation{Response: response, Err: err}
	}, Want: testutil.Expected{Status: 200}})
}
