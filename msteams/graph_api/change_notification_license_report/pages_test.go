package licensereport_test

import (
	"context"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	report "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/change_notification_license_report"
)

func TestUnitNativeActivityPageDoesNotComposeTheReport(t *testing.T) {
	t.Parallel()
	next := activityURL("D7") + "&$skiptoken=next"
	run(t, testutil.Case{Name: "native-activity-page", Steps: []testutil.Exchange{wire("GET", activityURL("D7"), "", 200, `{"value":[`+activity+`],"@odata.nextLink":"`+next+`"}`)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		value, response, err := sdk.GraphAPI.ChangeNotificationLicenseReports.ListActivity(ctx, report.Period7Days)
		if err == nil && (value == nil || len(value.Items) != 1 || value.NextLink != next) {
			t.Fatal("activity page lost")
		}
		return testutil.Observation{Response: response, Err: err}
	}, Want: testutil.Expected{Status: 200}})
}
