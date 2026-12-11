package teammanagement

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	directoryuser "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/directory_user"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/group"
)

var ErrFilterUnavailable = errors.New("team resource lacks a requested filter property")

// ListOptions selects the explicit management discovery and hydration workflow.
// A nil User discovers tenant teams; an empty User selects the delegated user.
type ListOptions struct {
	User         *string
	DisplayName  string
	MailNickname string
	Visibility   string
	Archived     *bool
}

// ListAll discovers and hydrates teams within explicit paging bounds. A failed
// read returns the completed prefix and error. This workflow does not poll.
func (s *Service) ListAll(ctx context.Context, options ListOptions, limits client.PagingOptions) (client.ListResult[ManagedTeam], error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return client.ListResult[ManagedTeam]{}, err
	}

	result := client.ListResult[ManagedTeam]{Items: []ManagedTeam{}}
	ctx, stop, err := s.start(ctx)
	if err != nil {
		return result, err
	}
	defer stop()
	for _, value := range []string{options.DisplayName, options.MailNickname, options.Visibility} {
		if !utf8.ValidString(value) || strings.ContainsFunc(value, unicode.IsControl) {
			return result, client.ErrRequest
		}
	}
	var groups []group.Group
	if options.User != nil {
		user, response, err := s.users.Resolve(ctx, *options.User, directoryuser.ResolveOptions{AllowCurrent: true, MaxPages: limits.MaxPages})
		result.Response = response
		if err != nil {
			return result, err
		}
		joined, err := s.teams.ListJoinedAll(ctx, user.ID, limits)
		result.Response, result.Pages = joined.Response, joined.Pages
		if err != nil {
			return result, err
		}
		for _, value := range joined.Items {
			groups = append(groups, group.Group{ID: value.ID})
		}
	} else {
		searches := []string{""}
		if options.DisplayName != "" {
			searches = []string{strconv.Quote("displayName:" + options.DisplayName)}
		}
		if options.MailNickname != "" {
			if options.DisplayName == "" {
				searches = nil
			}
			searches = append(searches, strconv.Quote("mailNickname:"+options.MailNickname))
		}
		for index, search := range searches {
			count := true
			page, err := s.groups.ListAll(ctx, group.ListOptions{Version: group.Beta, Filter: "resourceProvisioningOptions/Any(x:x eq 'Team')", Search: search, Top: 999, Count: &count, EventualConsistency: true}, limits)
			result.Response, result.Pages = page.Response, result.Pages+page.Pages
			if err != nil {
				return result, err
			}
			if index == 0 {
				groups = page.Items
				continue
			}
			matches := make(map[string]bool, len(page.Items))
			for _, value := range page.Items {
				matches[strings.ToLower(value.ID)] = true
			}
			intersection := make([]group.Group, 0, len(groups))
			for _, value := range groups {
				if matches[strings.ToLower(value.ID)] {
					intersection = append(intersection, value)
				}
			}
			groups = intersection
		}
	}
	seen := make(map[string]bool, len(groups))
	for _, value := range groups {
		key := strings.ToLower(value.ID)
		if seen[key] {
			continue
		}
		seen[key] = true
		managed, response, err := s.GetById(ctx, value.ID)
		result.Response = response
		if err != nil {
			return result, err
		}
		matched, err := matches(managed, options)
		if err != nil {
			return result, err
		}
		if matched {
			result.Items = append(result.Items, *managed)
		}
	}
	return result, nil
}

func matches(value *ManagedTeam, options ListOptions) (bool, error) {
	if options.User != nil {
		if options.DisplayName != "" {
			if value.Group.DisplayName == nil {
				return false, ErrFilterUnavailable
			}
			if *value.Group.DisplayName != options.DisplayName {
				return false, nil
			}
		}
		if options.MailNickname != "" {
			if value.Group.MailNickname == nil {
				return false, ErrFilterUnavailable
			}
			if !strings.EqualFold(*value.Group.MailNickname, options.MailNickname) {
				return false, nil
			}
		}
	}
	if options.Visibility != "" {
		if value.Group.Visibility == nil {
			return false, ErrFilterUnavailable
		}
		if !strings.EqualFold(string(*value.Group.Visibility), options.Visibility) {
			return false, nil
		}
	}
	if options.Archived != nil {
		if value.Team.IsArchived == nil {
			return false, ErrFilterUnavailable
		}
		if *value.Team.IsArchived != *options.Archived {
			return false, nil
		}
	}
	return true, nil
}
