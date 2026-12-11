package graphapi

import (
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
)

// NewPager traverses a Graph value/@odata.nextLink collection. The complete next
// URL remains opaque and original custom headers are retained on every page. Graph
// scope validation prevents a continuation from switching authority or credentials.
func NewPager[T any](scope *client.Scope, request client.Request, options client.PagingOptions) (*client.Pager[T], error) {
	return client.NewGraphPager[T](scope, request, options)
}
