package shiftsconnections

import (
	"context"
	"encoding/json"
	"net/url"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

// The module's DateTime wire format ("yyyy-MM-ddTHH:mm:ss.fffffffK").
const scheduleDateLayout = "2006-01-02T15:04:05.0000000Z07:00"

func pathV1(parts ...string) []string { return append([]string{root, "api", "v1"}, parts...) }

// decodeEnvelope decodes the service's {"<key>":[...]} collection envelope.
func decodeEnvelope[T any](response []byte,

	key string) ([]*T, error) {
	var envelope map[string]json.RawMessage
	if json.Unmarshal([]byte(response),

		&envelope) != nil || envelope == nil {
		return nil, client.ErrDecode
	}
	var values []*T
	if json.Unmarshal(envelope[key], &values) != nil || values == nil {
		return nil, client.ErrDecode
	}
	for _, value := range values {
		if value == nil {
			return nil, client.ErrDecode
		}
	}
	return values, nil
}

func readList[T any](ctx context.Context, s *Service, command, key string, path []string, query url.Values) ([]*T, *resty.Response, error) {
	decodedResult6 := decodeEnvelopeResult[T]{Argument1: key}

	response, err := s.client.NewRequest(
		ctx).SetPathSegments(path...).SetQueryValues(
		query).SetHeaders(headers(command, nil)).SetResult(&decodedResult6).
		Get("")
	if err != nil {
		return nil, response, err
	}
	values := decodedResult6.Value

	if err != nil {
		return nil, response, err
	}
	return values, response, nil
}

func readOne[T any](ctx context.Context, s *Service, command string, path []string) (*T, *resty.Response, error) {
	var decodedResult7 decodeOneResult[T]

	response, err := s.client.NewRequest(
		ctx).SetPathSegments(path...).SetQueryValues(
		nil).SetHeaders(headers(command, nil)).SetResult(&decodedResult7).
		Get("")
	if err != nil {
		return nil, response, err
	}
	value := decodedResult7.Value

	if err != nil {
		return nil, response, err
	}
	return value, response, nil
}

func (s *Service) checkParts(ctx context.Context, parts ...string) error {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return err
	}

	for _, part := range parts {
		if !identifier.Segment(part) {
			return ErrInput
		}
	}
	return nil
}

// ListErrorReports reads Shifts connector synchronization errors
// (Get-CsTeamsShiftsConnectionErrorReport). Nil options read every report.
func (s *Service) ListErrorReports(ctx context.Context, options *ErrorReportListOptions) ([]*ErrorReport, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	query := url.Values{}
	if options != nil {
		for key, value := range map[string]*string{
			"activeness": options.Activeness, "connectorInstanceId": options.ConnectorInstanceID, "connectionId": options.ConnectionID,
			"teamId": options.TeamID, "operation": options.Operation, "procedure": options.Procedure, "code": options.Code,
			"before": options.Before, "after": options.After,
		} {
			if value == nil {
				continue
			}
			if !identifier.Text(*value) {
				return nil, nil, ErrInput
			}
			query.Set(key, *value)
		}
	}
	if len(query) == 0 {
		query = nil
	}
	return readList[ErrorReport](ctx, s, "Get-CsTeamsShiftsConnectionErrorReport", "errorReports", path("reports", "errors"), query)
}

// GetErrorReportById reads one synchronization error
// (Get-CsTeamsShiftsConnectionErrorReport -ErrorReportId).
func (s *Service) GetErrorReportById(ctx context.Context, id string) (*ErrorReport, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if err := s.checkParts(ctx, id); err != nil {
		return nil, nil, err
	}
	return readOne[ErrorReport](ctx, s, "Get-CsTeamsShiftsConnectionErrorReport", path("reports", "errors", id))
}

// GetOperationById reads an asynchronous connector operation, such as a
// batch team mapping (Get-CsTeamsShiftsConnectionOperation).
func (s *Service) GetOperationById(ctx context.Context, id string) (*Operation, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if err := s.checkParts(ctx, id); err != nil {
		return nil, nil, err
	}
	return readOne[Operation](ctx, s, "Get-CsTeamsShiftsConnectionOperation", pathV1("operations", id))
}

// GetSyncResult reads the user synchronization result of one team mapped by
// a connector instance (Get-CsTeamsShiftsConnectionSyncResult).
func (s *Service) GetSyncResult(ctx context.Context, instanceID, teamID string) (*SyncResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if err := s.checkParts(ctx, instanceID, teamID); err != nil {
		return nil, nil, err
	}
	return readOne[SyncResult](ctx, s, "Get-CsTeamsShiftsConnectionSyncResult", pathV1(instances, instanceID, "usersync", teamID))
}

// ListTeamMaps reads the team mappings of a connector instance
// (Get-CsTeamsShiftsConnectionTeamMap).
func (s *Service) ListTeamMaps(ctx context.Context, instanceID string) ([]*TeamMap, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if err := s.checkParts(ctx, instanceID); err != nil {
		return nil, nil, err
	}
	return readList[TeamMap](ctx, s, "Get-CsTeamsShiftsConnectionTeamMap", "teamConnects", pathV1(instances, instanceID, "teamconnects"), nil)
}

// ListInstanceWfmTeams reads the WFM teams a connector instance can map
// (Get-CsTeamsShiftsConnectionWfmTeam -ConnectorInstanceId).
func (s *Service) ListInstanceWfmTeams(ctx context.Context, instanceID string) ([]*WfmTeam, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if err := s.checkParts(ctx, instanceID); err != nil {
		return nil, nil, err
	}
	return readList[WfmTeam](ctx, s, "Get-CsTeamsShiftsConnectionWfmTeam", "wfmTeams", pathV1(instances, instanceID, "wfmteams"), nil)
}

// ListConnectionWfmTeams reads the WFM teams of a connection
// (Get-CsTeamsShiftsConnectionWfmTeam -ConnectionId).
func (s *Service) ListConnectionWfmTeams(ctx context.Context, connectionID string) ([]*WfmTeam, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if err := s.checkParts(ctx, connectionID); err != nil {
		return nil, nil, err
	}
	return readList[WfmTeam](ctx, s, "Get-CsTeamsShiftsConnectionWfmTeam", "wfmTeams", path(connections, connectionID, "wfmteams"), nil)
}

// ListWfmUsers reads the users of a WFM team through a connector instance
// (Get-CsTeamsShiftsConnectionWfmUser).
func (s *Service) ListWfmUsers(ctx context.Context, instanceID, wfmTeamID string) ([]*User, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if err := s.checkParts(ctx, instanceID, wfmTeamID); err != nil {
		return nil, nil, err
	}
	return readList[User](ctx, s, "Get-CsTeamsShiftsConnectionWfmUser", "wfmUsers", pathV1(instances, instanceID, "wfmteams", wfmTeamID), nil)
}

// MapTeams maps Teams teams to WFM teams for a connector instance
// (New-CsTeamsShiftsConnectionBatchTeamMap, PUT). The service accepts the
// batch with HTTP 202 and runs it asynchronously; poll the returned operation
// with GetOperationById. It is never replayed automatically.
func (s *Service) MapTeams(ctx context.Context, instanceID string, mappings []TeamMapping) (*TeamMapOperation, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if err := s.checkParts(ctx, instanceID); err != nil {
		return nil, nil, err
	}
	if len(mappings) == 0 {
		return nil, nil, ErrInput
	}
	for _, mapping := range mappings {
		if !identifier.Text(mapping.TeamID) || !identifier.Text(mapping.WfmTeamID) || !optionalText(mapping.TimeZone) {
			return nil, nil, ErrInput
		}
	}
	body := map[string]any{"teamMappings": mappings}
	var decodedResult6 decodeOneResult[TeamMapOperation]

	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments(pathV1(instances, instanceID,

		"teamconnects",
	)...).SetHeaders(headers("New-CsTeamsShiftsConnectionBatchTeamMap",

		nil)).
		SetBody(body).SetResult(&decodedResult6).
		Put("")
	if err != nil {
		return nil, response, err
	}
	value := decodedResult6.Value

	if err != nil {
		return nil, response, err
	}
	return value, response, nil
}

// DeleteTeamMap removes the mapping of one Teams team from a connector
// instance (Remove-CsTeamsShiftsConnectionTeamMap). The service accepts the
// removal with HTTP 202.
func (s *Service) DeleteTeamMap(ctx context.Context, instanceID, teamID string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if err := s.checkParts(ctx, instanceID, teamID); err != nil {
		return nil, err
	}
	return s.client.NewRequest(ctx).SetPathSegments(pathV1(instances, instanceID, "teamconnects", teamID)...).SetHeaders(headers("Remove-CsTeamsShiftsConnectionTeamMap", nil)).Delete("")
}

// ClearSchedule permanently deletes Shifts schedule records of the given
// entity types from a team (Remove-CsTeamsShiftsScheduleRecord, POST
// clearschedule/clear). It cannot be undone and is never replayed
// automatically.
func (s *Service) ClearSchedule(ctx context.Context, request ClearScheduleRequest) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !identifier.Text(request.TeamID) || len(request.EntityTypes) == 0 || !optionalText(request.DesignatedActorID) || !optionalText(request.TimeZone) {
		return nil, ErrInput
	}
	for _, entity := range request.EntityTypes {
		if !identifier.Text(entity) {
			return nil, ErrInput
		}
	}
	body := map[string]any{"teamId": request.TeamID, "clearSchedulingGroup": request.ClearSchedulingGroup, "entityTypes": request.EntityTypes}
	if request.StartDate != nil || request.EndDate != nil {
		dates := map[string]string{}
		if request.StartDate != nil {
			dates["startDate"] = request.StartDate.Format(scheduleDateLayout)
		}
		if request.EndDate != nil {
			dates["endDate"] = request.EndDate.Format(scheduleDateLayout)
		}
		body["dateRange"] = dates
	}
	if request.DesignatedActorID != nil {
		body["designatedActorId"] = *request.DesignatedActorID
	}
	if request.TimeZone != nil {
		body["timeZone"] = *request.TimeZone
	}
	return s.client.NewRequest(ctx).SetPathSegments(pathV1("clearschedule", "clear")...).SetHeaders(headers("Remove-CsTeamsShiftsScheduleRecord", nil)).SetBody(body).Post("")
}
