package policyassignments

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

func selectedRegions(call *oceCall, region *Region) ([]Region, error) {
	if region == nil {
		return call.profile.regions, nil
	}
	selected, ok := normalizeRegion(*region)
	if !ok {
		return nil, ErrInput
	}
	return []Region{selected}, nil
}

func regionalLookup[T any](ctx context.Context, call *oceCall, id, kind string, region *Region, annotate func(*T, Region)) (*T, *resty.Response, error) {
	regions, err := selectedRegions(call, region)
	if err != nil {
		return nil, nil, err
	}
	var result *T
	var last *resty.Response
	var failures []error
	for _, selected := range regions {
		if err := ctx.Err(); err != nil {
			return result, last, errors.Join(errors.Join(failures...), err)
		}
		r, e := call.do(ctx, http.MethodGet, []string{"Skype.Policy", "assignments", "operations", kind, id}, url.Values{"region": {string(selected)}}, http.StatusOK)
		if r != nil {
			last = r
		}
		if e != nil {
			failures = append(failures, e)
			continue
		}
		value, e := object[T](r.Bytes())
		if e != nil {
			return result, last, errors.Join(errors.Join(failures...), e)
		}
		annotate(value, selected)
		result = value
		return result, r, nil
	}
	return result, last, errors.Join(failures...)
}

// GetOCEBatchStatus reads the separate regional LROS status protocol. A nil region
// searches the environment's ordered regions and stops at the first HTTP 200.
// Decode errors
// on a successful response stop the search; they do not become a different job.
func (s *Service) getOCEBatchStatus(ctx context.Context, input OCEContext, id string, region *Region) (*OCEBatchStatus, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	identity, ok := canonicalGUID(id)
	if !ok {
		return nil, nil, ErrInput
	}
	call, err := s.prepareOCE(ctx, input)
	if err != nil {
		return nil, nil, err
	}
	return regionalLookup(ctx, call, identity, "status", region, func(v *OCEBatchStatus, r Region) { v.Region = r })
}

func (s *Service) getOCEBatchDefinition(ctx context.Context, input OCEContext, id string, region *Region) (*OCEBatchDefinition, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	identity, ok := canonicalGUID(id)
	if !ok {
		return nil, nil, ErrInput
	}
	call, err := s.prepareOCE(ctx, input)
	if err != nil {
		return nil, nil, err
	}
	return regionalLookup(ctx, call, identity, "definition", region, func(v *OCEBatchDefinition, r Region) { v.Region = r })
}

// ListOCEBatchStatuses gathers all selected regions in order. Successful results
// survive failures elsewhere; errors are joined.
// Nil region selects the complete environment region list, not a single default.
func (s *Service) listOCEBatchStatuses(ctx context.Context, input OCEContext, region *Region) ([]*OCEBatchStatus, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	call, err := s.prepareOCE(ctx, input)
	if err != nil {
		return nil, nil, err
	}
	regions, err := selectedRegions(call, region)
	if err != nil {
		return nil, nil, err
	}
	result := []*OCEBatchStatus{}
	var last *resty.Response
	var failures []error
	for _, selected := range regions {
		if err := ctx.Err(); err != nil {
			return result, last, errors.Join(errors.Join(failures...), err)
		}
		r, e := call.do(ctx, http.MethodGet, []string{"Skype.Policy", "assignments", "operations", "status"}, url.Values{"region": {string(selected)}}, http.StatusOK)
		if r != nil {
			last = r
		}
		if e != nil {
			failures = append(failures, e)
			continue
		}
		values, e := array[OCEBatchStatus](r.Bytes())
		if e == nil {
			for _, value := range values {
				if value == nil {
					e = client.ErrDecode
					break
				}
				value.Region = selected
			}
		}
		if e != nil {
			return result, last, errors.Join(errors.Join(failures...), e)
		}
		result = append(result, values...)
	}
	return result, last, errors.Join(failures...)
}

// ReprocessOCEBatch submits once to an explicit region. HTTP 202 and the returned
// Guid do not imply completed processing, user success or effective convergence.
func (s *Service) ReprocessOCEBatch(ctx context.Context, input OCEContext, id string, region Region) (*OCEBatchReprocessResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	identity, validID := canonicalGUID(id)
	selected, validRegion := normalizeRegion(region)
	if !validID || !validRegion {
		return nil, nil, ErrInput
	}
	call, err := s.prepareOCE(ctx, input)
	if err != nil {
		return nil, nil, err
	}
	r, err := call.do(ctx, http.MethodPost, []string{"Skype.Policy", "assignments", "operations", "reprocess", identity}, url.Values{"region": {string(selected)}}, http.StatusAccepted)
	if err != nil {
		return nil, r, err
	}
	result := &OCEBatchReprocessResult{}
	// The pinned command trims surrounding quotes before Guid construction,
	// accepting a bare canonical Guid as well as the usual JSON string reply.
	body := strings.Trim(string(r.Bytes()), `"`)
	value, ok := canonicalGUID(strings.TrimSpace(body))
	if !ok {
		return result, r, client.ErrDecode
	}
	result.OperationID = &value
	return result, r, nil
}

// GetOCEBatchStatusById reads one batch in the caller-selected region.
func (s *Service) GetOCEBatchStatusById(ctx context.Context, input OCEContext, id string, region Region) (*OCEBatchStatus, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.getOCEBatchStatus(ctx, input, id, &region)
}

// FindOCEBatchStatus searches the environment's regions, stopping at the first successful read.
func (s *Service) FindOCEBatchStatus(ctx context.Context, input OCEContext, id string) (*OCEBatchStatus, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.getOCEBatchStatus(ctx, input, id, nil)
}

// GetOCEBatchDefinitionById reads one batch in the caller-selected region.
func (s *Service) GetOCEBatchDefinitionById(ctx context.Context, input OCEContext, id string, region Region) (*OCEBatchDefinition, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.getOCEBatchDefinition(ctx, input, id, &region)
}

// FindOCEBatchDefinition searches the environment's regions, stopping at the first successful read.
func (s *Service) FindOCEBatchDefinition(ctx context.Context, input OCEContext, id string) (*OCEBatchDefinition, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.getOCEBatchDefinition(ctx, input, id, nil)
}

// ListOCEBatchStatuses reads the batch statuses from one region.
func (s *Service) ListOCEBatchStatuses(ctx context.Context, input OCEContext, region Region) ([]*OCEBatchStatus, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.listOCEBatchStatuses(ctx, input, &region)
}

// ListOCEBatchStatusesAllRegions explicitly aggregates the environment's regions.
func (s *Service) ListOCEBatchStatusesAllRegions(ctx context.Context, input OCEContext) ([]*OCEBatchStatus, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.listOCEBatchStatuses(ctx, input, nil)
}
