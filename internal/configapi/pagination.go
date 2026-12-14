package configapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

// CollectOffsetPages traverses ConfigAPI First/Skip inventories. It retains
// partial results and detects repeated identities when a collection shifts.
func CollectOffsetPages[T any](ctx context.Context, first, skip int32, limits client.PagingOptions, inputError error, read func(context.Context, int32, int32) ([]T, *resty.Response, error), identity func(T) *string) (client.ListResult[T], error) {
	result := client.ListResult[T]{Items: []T{}}
	if limits.Style != 0 && limits.Style != client.OffsetPaging || limits.Parameter != "" || limits.ExpectedStatus != 0 && limits.ExpectedStatus != http.StatusOK || limits.MaxPages < 0 || limits.MaxItems < 0 {
		return result, client.ErrPagination
	}
	if limits.MaxPages == 0 {
		limits.MaxPages = 1000
	}
	if limits.MaxItems == 0 {
		limits.MaxItems = 100000
	}
	if first <= 0 || skip < 0 {
		return result, inputError
	}
	if err := client.CheckContext(ctx); err != nil {
		return result, err
	}
	seen := map[string]bool{}
	for {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		if result.Pages >= limits.MaxPages {
			return result, client.ErrPageLimit
		}
		items, response, err := read(ctx, first, skip)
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
			key := identity(item)
			if key == nil || strings.TrimSpace(*key) == "" {
				return result, client.ErrDecode
			}
			id := strings.ToLower(*key)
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
