package licensereport

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	graphbatch "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/batch"
	"resty.dev/v3"
)

// GetOptions bounds each collection and the number of distinct license subjects.
// MaxUsers defaults to 10,000; limits are client budgets, not schema restrictions.
type GetOptions struct {
	Activity, Users, Licenses ListOptions
	MaxUsers                  int
}

// Get reads a native report with complete activity/user traversal before resolving
// license subjects. License reads use documented directory IDs, not source UPN
// concatenation. Its delegated-only license mode is explicit and never replaced
// by an automatic identity fallback. Missing or denied data yields partial error.
func (s *Service) Get(ctx context.Context, period Period, options GetOptions) (*ReportResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	result := &ReportResult{}
	var response *resty.Response
	if e := s.licenseMode(ctx); e != nil {
		return result, response, e
	}
	if !validPeriod(period) {
		return result, response, ErrInput
	}
	if options.MaxUsers == 0 {
		options.MaxUsers = 10000
	}
	if options.MaxUsers < 1 {
		return result, response, ErrInput
	}
	activity, e := s.ListActivityAll(ctx, period, options.Activity)
	if activity != nil {
		result.Activity, response = activity.Items, activity.Response
	}
	if e != nil {
		return result, response, errors.Join(ErrPartial, e)
	}
	if len(result.Activity) == 0 {
		result.Rows = make([]Row, 0)
		return result, response, nil
	}
	result.Rows = make([]Row, len(result.Activity))
	for i, a := range result.Activity {
		result.Rows[i].Activity = a
		result.Rows[i].MessageCount, result.Rows[i].Err = total(a)
	}
	users, e := s.ListUsersAll(ctx, options.Users)
	if users != nil {
		result.Users, response = users.Items, users.Response
	}
	if e != nil {
		return result, response, errors.Join(ErrPartial, e)
	}
	byID := make(map[string][]*DirectoryUser)
	byUPN := make(map[string][]*DirectoryUser)
	for i := range result.Users {
		u := &result.Users[i]
		key := u.ID
		byID[key] = append(byID[key], u)
		if u.UserPrincipalName != nil {
			byUPN[*u.UserPrincipalName] = append(byUPN[*u.UserPrincipalName], u)
		}
	}
	unique := make(map[string]int)
	var ids []string
	var outcome error
	for i := range result.Rows {
		row := &result.Rows[i]
		user, e := resolveUser(row.Activity, byID, byUPN)
		if e != nil {
			row.Err = errors.Join(row.Err, e)
			outcome = errors.Join(outcome, e)
			continue
		}
		row.DirectoryUser = user
		row.DirectoryUserID = user.ID
		key := user.ID
		if _, found := unique[key]; !found {
			unique[key] = len(ids)
			ids = append(ids, user.ID)
		}
	}
	if len(ids) > options.MaxUsers {
		return result, response, errors.Join(ErrPartial, client.ErrItemLimit)
	}
	var licenseResponse *resty.Response
	result.Licenses, licenseResponse, e = s.readLicenseBatches(ctx, ids, options.Licenses)
	if licenseResponse != nil {
		response = licenseResponse
	}
	outcome = errors.Join(outcome, e)
	for i := range result.Rows {
		row := &result.Rows[i]
		if row.DirectoryUserID == "" {
			continue
		}
		index := unique[row.DirectoryUserID]
		if index >= len(result.Licenses) {
			row.Err = errors.Join(row.Err, ErrPartial)
			outcome = errors.Join(outcome, ErrPartial)
			continue
		}
		license := &result.Licenses[index]
		row.Err = errors.Join(row.Err, license.Err)
		row.HasMatchingSourcePlan = license.HasMatchingSourcePlan
		if row.Err != nil {
			outcome = errors.Join(outcome, row.Err)
		}
	}
	if outcome != nil {
		return result, response, errors.Join(ErrPartial, outcome)
	}
	return result, response, nil
}

func resolveUser(activity Activity, byID, byUPN map[string][]*DirectoryUser) (*DirectoryUser, error) {
	var values []*DirectoryUser
	if activity.UserID != nil && *activity.UserID != "" {
		// A declared directory ID is authoritative across renamed/reused UPNs.
		// Do not fall back to a different UPN owner when that ID cannot be resolved.
		values = byID[*activity.UserID]
	} else if activity.UserPrincipalName != nil {
		values = byUPN[*activity.UserPrincipalName]
	}
	if len(values) != 1 {
		return nil, ErrIdentity
	}
	return values[0], nil
}

func (s *Service) readLicenseBatches(ctx context.Context, ids []string, options ListOptions) ([]LicenseOutcome, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	results := make([]LicenseOutcome, len(ids))
	for i, id := range ids {
		results[i].DirectoryUserID = id
	}
	var combined error
	var lastResponse *resty.Response
	for start := 0; start < len(ids); start += 20 {
		if e := ctx.Err(); e != nil {
			for i := start; i < len(ids); i++ {
				results[i].Err = e
			}
			return results, lastResponse, errors.Join(combined, e)
		}
		end := min(start+20, len(ids))
		requests := make([]graphbatch.Request, 0, end-start)
		for i := start; i < end; i++ {
			requests = append(requests, graphbatch.Request{ID: strconv.Itoa(i - start), Method: http.MethodGet, URL: "/users/" + url.PathEscape(ids[i]) + "/licenseDetails"})
		}
		replies, response, e := graphbatch.Execute(ctx, s.scope, "v1.0", requests)
		if response != nil {
			lastResponse = response
		}
		if responseStatus(response) != http.StatusOK && e == nil {
			e = client.ErrPageStatus
		}
		seen := make(map[int]bool)
		for _, reply := range replies {
			offset, parseErr := strconv.Atoi(reply.ID)
			if parseErr != nil || offset < 0 || offset >= end-start {
				combined = errors.Join(combined, graphbatch.ErrResponse)
				continue
			}
			index := start + offset
			seen[index] = true
			result := &results[index]
			if reply.Status != http.StatusOK {
				headers := make(http.Header)
				for key, value := range reply.Headers {
					headers.Set(key, value)
				}
				result.Err = client.NewAPIError(client.Graph, reply.Status, headers, reply.Body)
				combined = errors.Join(combined, result.Err)
				continue
			}
			var tailResponse *resty.Response
			result.Items, tailResponse, result.Err = s.licenseBody(ctx, ids[index], reply.Body, options)
			if tailResponse != nil {
				lastResponse = tailResponse
			}
			if result.Err == nil {
				result.HasMatchingSourcePlan, result.Err = matchingPlan(result.Items)
			}
			combined = errors.Join(combined, result.Err)
		}
		for i := start; i < end; i++ {
			if !seen[i] {
				results[i].Err = errors.Join(e, graphbatch.ErrResponse)
				combined = errors.Join(combined, results[i].Err)
			}
		}
		// Preserve valid individual outcomes on mixed failures. A whole-envelope
		// failure stops subsequent batches; neither denied items nor batches replay.
		combined = errors.Join(combined, e)
		if len(replies) == 0 && e != nil {
			for i := end; i < len(ids); i++ {
				results[i].Err = e
			}
			return results, lastResponse, combined
		}
	}
	return results, lastResponse, combined
}

func (s *Service) licenseBody(ctx context.Context, id string, body []byte, options ListOptions) ([]LicenseDetail, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	page, e := client.DecodeCollection[LicenseDetail](body, "value", "@odata.nextLink")
	if e != nil {
		return nil, nil, e
	}
	maxPages, maxItems := options.MaxPages, options.MaxItems
	if maxPages == 0 {
		maxPages = 1000
	}
	if maxItems == 0 {
		maxItems = 100000
	}
	if maxPages < 1 || maxItems < 1 {
		return nil, nil, client.ErrPagination
	}
	if len(page.Items) > maxItems {
		return nil, nil, client.ErrItemLimit
	}
	items := append([]LicenseDetail{}, page.Items...)
	if page.Next == "" {
		return items, nil, nil
	}
	guard, guardErr := s.licenseContinuation(id)
	if guardErr != nil {
		return items, nil, guardErr
	}
	if guardErr = guard(page.Next); guardErr != nil {
		return items, nil, guardErr
	}
	nextURL, parseErr := url.Parse(page.Next)
	if parseErr == nil && nextURL.RawQuery == "" {
		return items, nil, client.ErrContinuationLoop
	}
	if maxPages == 1 {
		return items, nil, client.ErrPageLimit
	}
	if len(items) == maxItems {
		return items, nil, client.ErrItemLimit
	}
	tail, e := s.continueLicenses(ctx, id, page.Next, ListOptions{MaxPages: maxPages - 1, MaxItems: maxItems - len(items)})
	var response *resty.Response
	if tail != nil {
		items = append(items, tail.Items...)
		response = tail.Response
	}
	return items, response, e
}

// Matching is explicitly the pinned source's ordinal string rule. Unknown plan
// data can establish neither a negative match nor entitlement/authorization.
func matchingPlan(items []LicenseDetail) (*bool, error) {
	known := true
	found := false
	for _, license := range items {
		if license.ServicePlans == nil {
			known = false
			continue
		}
		for _, plan := range license.ServicePlans {
			if plan == nil || plan.ID == nil || !identifier.UUID(*plan.ID) {
				known = false
				continue
			}
			if *plan.ID == SourcePlanID {
				found = true
			}
		}
	}
	if found {
		if !known {
			return &found, client.ErrDecode
		}
		return &found, nil
	}
	if !known {
		return nil, client.ErrDecode
	}
	return &found, nil
}
