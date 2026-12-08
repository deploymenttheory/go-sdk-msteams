package targetinghierarchy_test

import (
	"context"
	"io"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	hierarchy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/targeting_hierarchy"
	"github.com/go-resty/resty/v2"
)

func ExampleService_UploadCSV() {
	upload := func(ctx context.Context, sdk *msteams.Client, body io.ReadCloser) (*hierarchy.ImportResult, *resty.Response, error) {
		return sdk.TeamsAdminAPI.TargetingHierarchy.UploadCSV(ctx, hierarchy.CSV{Filename: "hierarchy.csv", Body: body, MaxBytes: 16 << 20}, hierarchy.V2)
	}
	_ = upload
}

func ExampleService_GetOperationById() {
	read := func(ctx context.Context, sdk *msteams.Client, id string) (*hierarchy.Operation, *resty.Response, error) {
		return sdk.TeamsAdminAPI.TargetingHierarchy.GetOperationById(ctx, id, hierarchy.V2)
	}
	_ = read
}
