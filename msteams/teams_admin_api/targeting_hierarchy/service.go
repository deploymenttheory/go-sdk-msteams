package targetinghierarchy

import (
	"context"
	"errors"
	"net/http"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

// Service composes version selection and the v2 existence/create/import flow.
// Native primitives remain independently accessible without implicit preparation.
type Service struct {
	session *client.Session
	v1      *V1Service
	v2      *V2Service
}

// NewService binds both known profiles locally. An unavailable cloud map is
// rejected before credentials when that profile is used, not at root construction.
func NewService(session *client.Session) (*Service, error) {
	v1, err := client.NewScope(client.Targeting, session)
	if err != nil {
		return nil, err
	}
	v2, err := client.NewScope(client.Hierarchy, session)
	if err != nil {
		return nil, err
	}
	return &Service{session: session, v1: NewV1Service(v1), v2: NewV2Service(v2)}, nil
}

func (s *Service) NativeV1() *V1Service {
	if s == nil {
		return nil
	}
	return s.v1
}
func (s *Service) NativeV2() *V2Service {
	if s == nil {
		return nil
	}
	return s.v2
}

func (s *Service) begin(ctx context.Context) (context.Context, context.CancelFunc, error) {
	if err := client.CheckContext(ctx); err != nil {
		return nil, nil, err
	}
	if s == nil || s.session == nil {
		return nil, nil, client.ErrClosed
	}
	return s.session.Begin(ctx)
}

func selectedVersion(value Version) (Version, error) {
	if value == "" {
		value = V1
	}
	if value != V1 && value != V2 {
		return value, ErrVersion
	}
	return value, nil
}

// Delete dispatches Remove-TeamTargetingHierarchy to one native singleton delete.
// Version zero selects v1. It does not require a preceding read or accept a caller
// tenant ID, and never restores the tenant's prior hierarchy automatically.
func (s *Service) Delete(ctx context.Context, version Version) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	ctx, stop, err := s.begin(ctx)
	if err != nil {
		return nil, err
	}
	defer stop()
	version, err = selectedVersion(version)
	if err != nil {
		return nil, err
	}
	if version == V1 {
		return s.v1.Delete(ctx)
	}
	return s.v2.Delete(ctx)
}

// UploadCSV explicitly checks for a v2 hierarchy, creates it after a 404,
// then submits the CSV once. It returns the native import receipt and last response.
// The caller owns any follow-up status reads or recovery after partial failure.
func (s *Service) UploadCSV(ctx context.Context, input CSV, version Version) (*ImportResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	callCtx, stop, err := s.begin(ctx)
	if err != nil {
		return nil, nil, rejectCSV(ctx, input, err)
	}
	defer stop()
	version, err = selectedVersion(version)
	if err != nil {
		return nil, nil, rejectCSV(callCtx, input, err)
	}
	if _, err := csvPart(input); err != nil {
		return nil, nil, rejectCSV(callCtx, input, err)
	}
	if version == V1 {
		return s.v1.ImportCSV(callCtx, input)
	}
	response, err := s.v2.GetHierarchy(callCtx)
	var apiError *client.APIError
	if errors.As(err, &apiError) && apiError.StatusCode == http.StatusNotFound {
		response, err = s.v2.CreateHierarchy(callCtx)
	}
	if err != nil {
		return nil, response, rejectCSV(callCtx, input, err)
	}
	return s.v2.ImportCSV(callCtx, input)
}

// GetOperationById reads one native operation from the selected protocol.
func (s *Service) GetOperationById(ctx context.Context, requestID string, version Version) (*Operation, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	ctx, stop, err := s.begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer stop()
	version, err = selectedVersion(version)
	if err != nil {
		return nil, nil, err
	}
	if version == V1 {
		value, response, err := s.v1.GetOperationById(ctx, requestID)
		if value == nil {
			return nil, response, err
		}
		return &Operation{Retail: value}, response, err
	}
	value, response, err := s.v2.GetOperationById(ctx, requestID)
	if value == nil {
		return nil, response, err
	}
	return &Operation{Hierarchy: value}, response, err
}
