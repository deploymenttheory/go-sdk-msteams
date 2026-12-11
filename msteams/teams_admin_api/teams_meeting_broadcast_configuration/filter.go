package teamsmeetingbroadcastconfiguration

import (
	"context"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyfilter"
	"resty.dev/v3"
)

// ListFiltered composes the bare configuration list with the pinned wrapper's local
// Identity or Tag:Identity wildcard matching. It sends no Filter query and
// preserves the stable Global-first order. Blank input selects the full list.
// UTF-16 wildcard positions and portable case folding match the established
// SDK policy; locale-specific PowerShell collation remains separately qualified.
func (s *Service) ListFiltered(ctx context.Context, pattern string, options ReadOptions) ([]Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if strings.TrimSpace(pattern) == "" {
		return s.List(ctx, options)
	}
	plain, err := policyfilter.Compile(pattern)
	if err != nil {
		return nil, nil, ErrInput
	}
	tagged, err := policyfilter.Compile("Tag:" + pattern)
	if err != nil {
		return nil, nil, ErrInput
	}
	items, response, err := s.List(ctx, options)
	if err != nil {
		return nil, response, err
	}
	filtered := make([]Configuration, 0)
	for _, item := range items {
		if item.Identity == nil {
			continue
		}
		match, err := plain.Match(ctx, *item.Identity)
		if err != nil {
			return nil, response, err
		}
		if !match {
			match, err = tagged.Match(ctx, *item.Identity)
		}
		if err != nil {
			return nil, response, err
		}
		if match {
			filtered = append(filtered, item)
		}
	}
	return filtered, response, nil
}
