package autoattendants

import (
	"context"
	"net/http"
	"strings"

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

	result := client.ListResult[*AutoAttendant]{Items: []*AutoAttendant{}}

	if limits.Style != 0 && limits.Style != client.OffsetPaging || limits.Parameter != "" || limits.ExpectedStatus != 0 && limits.ExpectedStatus != http.StatusOK || limits.MaxPages < 0 || limits.MaxItems < 0 {
		return result, client.ErrPagination
	}
	if limits.MaxPages == 0 {
		limits.MaxPages = 1000
	}
	if limits.MaxItems == 0 {
		limits.MaxItems = 100000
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
	if first <= 0 || skip < 0 {
		return result, ErrInput
	}
	pageOptions.First, pageOptions.Skip = &first, &skip
	seen := map[string]bool{}
	for {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		if result.Pages >= limits.MaxPages {
			return result, client.ErrPageLimit
		}
		items, response, err := s.List(ctx, &pageOptions)
		if response != nil {
			result.Response = response
		}
		if err != nil {
			return result, err
		}
		// Reject a repeated identity rather than reporting duplicated or moving
		// offset pages as a complete inventory. Identity comparison is case-insensitive.
		pageIDs := map[string]bool{}
		for _, item := range items {
			if item.ID == nil || strings.TrimSpace(*item.ID) == "" {
				return result, client.ErrDecode
			}
			id := strings.ToLower(*item.ID)
			if seen[id] || pageIDs[id] {
				return result, client.ErrContinuationLoop
			}
			pageIDs[id] = true
		}
		result.Pages++
		if len(items) > limits.MaxItems-len(result.Items) {
			return result, client.ErrItemLimit
		}
		result.Items = append(result.Items, items...)
		if len(items) == 0 {
			return result, nil
		}
		for id := range pageIDs {
			seen[id] = true
		}
		next := int64(skip) + int64(len(items))
		if next < 0 || next > 1<<31-1 {
			return result, client.ErrPagination
		}
		skip = int32(next)
	}
}
