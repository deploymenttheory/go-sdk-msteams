package autoattendants

import (
	"context"

	"resty.dev/v3"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
)

func copyListOption[T any](value *T) *T {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

// ListAll explicitly traverses First/Skip pages through the same discovered
// ConfigAPI client as List. A short page is not completion: only an empty page
// ends traversal. Initial filters, sort options and Skip are preserved.
//
// A nil First selects 25 records per request; an explicit First must be positive.
// Only MaxPages and MaxItems configure traversal. Style must be zero/OffsetPaging,
// Parameter empty and ExpectedStatus zero/200. Zero limits select the shared SDK
// defaults of 1,000 pages and 100,000 items. Partial items and the last HTTP response
// survive failure; a non-nil error means the inventory is incomplete.
func (s *Service) ListAll(ctx context.Context, options *ListOptions, limits client.PagingOptions) (client.ListResult[*AutoAttendant], error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return client.ListResult[*AutoAttendant]{}, err
	}

	first, skip := int32(25), int32(0)
	var pageOptions ListOptions
	if options != nil {
		if options.First != nil {
			first = *options.First
		}
		if options.Skip != nil {
			skip = *options.Skip
		}
		pageOptions = ListOptions{ExcludeContent: copyListOption(options.ExcludeContent), NameFilter: copyListOption(options.NameFilter), SortBy: copyListOption(options.SortBy), Descending: copyListOption(options.Descending), IncludeStatus: copyListOption(options.IncludeStatus)}
	}
	return configapi.CollectOffsetPages(ctx, first, skip, limits, ErrInput,
		func(ctx context.Context, first, skip int32) ([]*AutoAttendant, *resty.Response, error) {
			pageOptions.First, pageOptions.Skip = &first, &skip
			return s.List(ctx, &pageOptions)
		}, func(item *AutoAttendant) *string {
			if item == nil {
				return nil
			}
			return item.ID
		})
}
