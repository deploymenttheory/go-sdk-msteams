// Package shiftsconnections manages Teams Shifts connector connections to
// workforce management (WFM) systems and the connector instances that
// synchronize them with Shifts, through the Teams.ShiftsConnector service.
package shiftsconnections

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"unicode"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	wire "github.com/deploymenttheory/go-sdk-msteams/msteams/internal/response"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"resty.dev/v3"
)

const (
	root        = "Teams.ShiftsConnector"
	connections = "connections"
	instances   = "connectorinstances"
)

// Service composes the bound ConfigAPI backend with lazy forest discovery.
type Service struct{ client client.ServiceClient }

// NewService performs no I/O. Pass the backend bound to ConfigAPI's audience.
func NewService(base client.Client) *Service {
	base = client.Ensure(base)
	return &Service{client: client.NewServiceClient(configapi.New(base))}
}

func optionalText(value *string) bool {

	return value == nil || !strings.ContainsFunc(*value, unicode.IsControl)
}

func headers(command string, ifMatch *string) http.Header {
	h := configapi.CommandHeaders(command)
	if ifMatch != nil {
		h.Set("If-Match", *ifMatch)
	}
	return h
}

func path(parts ...string) []string { return append([]string{root, "api", "v2"}, parts...) }

// decodeOne decodes a non-null JSON object into a new T.
func decodeOne[T any](response []byte,

) (*T, error) {
	var value *T
	if json.Unmarshal([]byte(response),

		&value) != nil || value == nil {
		return nil, client.ErrDecode
	}
	return value, nil
}

// decodeList decodes the service's {"value":[...]} collection envelope.
func decodeList[T any](response []byte,

) ([]*T, error) {
	var envelope struct {
		Value []*T `json:"value"`
	}
	if json.Unmarshal([]byte(response),

		&envelope) != nil || envelope.Value == nil {
		return nil, client.ErrDecode
	}
	for _, value := range envelope.Value {
		if value == nil {
			return nil, client.ErrDecode
		}
	}
	return envelope.Value, nil
}

// ListConnectors reads the supported WFM connectors
// (Get-CsTeamsShiftsConnectionConnector).
func (s *Service) ListConnectors(ctx context.Context) ([]*Connector, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}
	var decodedResult8 decodeListResult[Connector]

	response, err := s.client.NewRequest(
		ctx).SetPathSegments(path([]string{
		"connectors",
	}...)...).
		SetHeaders(headers("Get-CsTeamsShiftsConnectionConnector", nil)).
		SetResult(&decodedResult8).
		Get("")
	if err != nil {
		return nil, response, err
	}
	values := decodedResult8.Value

	if err != nil {
		return nil, response, err
	}
	return values, response, nil
}

// ListConnections reads every WFM connection (Get-CsTeamsShiftsConnection).
func (s *Service) ListConnections(ctx context.Context) ([]*Connection, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}
	var decodedResult9 decodeListResult[Connection]

	response, err := s.client.NewRequest(
		ctx).SetPathSegments(path([]string{
		connections,
	}...)...).
		SetHeaders(headers("Get-CsTeamsShiftsConnection", nil)).SetResult(&decodedResult9).
		Get("")
	if err != nil {
		return nil, response, err
	}
	values := decodedResult9.Value

	if err != nil {
		return nil, response, err
	}
	return values, response, nil
}

// GetConnectionById reads one WFM connection
// (Get-CsTeamsShiftsConnection -ConnectionId).
func (s *Service) GetConnectionById(ctx context.Context, id string) (*Connection, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Segment(id) {
		return nil, nil, ErrInput
	}
	var decodedResult10 decodeOneResult[Connection]

	response, err := s.client.NewRequest(
		ctx).SetPathSegments(path([]string{
		connections,
		id}...)...,
	).SetHeaders(headers("Get-CsTeamsShiftsConnection", nil)).SetResult(&decodedResult10).
		Get("")
	if err != nil {
		return nil, response, err
	}
	value := decodedResult10.Value

	if err != nil {
		return nil, response, err
	}
	return value, response, nil
}

func connectionBody(name, connectorID, state *string, etag *string, settings Settings) map[string]any {
	body := map[string]any{}
	for key, value := range map[string]*string{"name": name, "connectorId": connectorID, "state": state, "_etag": etag} {
		if value != nil {
			body[key] = *value
		}
	}
	if settings != nil {
		body["connectorSpecificSettings"] = map[string]any(settings)
	}
	return body
}

// CreateConnection creates a WFM connection (New-CsTeamsShiftsConnection).
// It is never replayed automatically.
func (s *Service) CreateConnection(ctx context.Context, request CreateConnectionRequest) (*Connection, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Text(request.Name) || !identifier.Text(request.ConnectorID) || !identifier.Text(request.State) || request.ConnectorSpecificSettings == nil {
		return nil, nil, ErrInput
	}
	body := connectionBody(&request.Name, &request.ConnectorID, &request.State, nil, request.ConnectorSpecificSettings)
	var decodedResult20 decodeOneResult[Connection]

	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments(path(connections)...,
	).SetHeaders(headers("New-CsTeamsShiftsConnection",

		nil)).SetBody(body).SetResult(&decodedResult20).
		Post("")
	return wire.ReadCreatedFromList(ctx, decodedResult20.Value, response, err,
		func(ctx context.Context) ([]*Connection, error) {
			items, _, err := s.ListConnections(ctx)
			return items, err
		},
		func(item *Connection) string {
			if item == nil || item.ConnectorID == nil || *item.ConnectorID != request.ConnectorID {
				return ""
			}
			return wire.NamedID(request.Name, item.Name, item.ID)
		}, s.GetConnectionById,
	)
}

func (s *Service) writeConnection(ctx context.Context, method, command, id string, update ConnectionUpdate) (*Connection, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Segment(id) || !optionalText(update.IfMatch) || !optionalText(update.Etag) || !optionalText(update.Name) || !optionalText(update.ConnectorID) || !optionalText(update.State) {
		return nil, nil, ErrInput
	}
	body := connectionBody(update.Name, update.ConnectorID, update.State, update.Etag, update.ConnectorSpecificSettings)
	var decodedResult21 decodeOneResult[Connection]

	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments(path(connections, id)...).SetHeaders(headers(command, update.IfMatch)).SetBody(body).SetResult(&decodedResult21).
		Execute(method, "")
	if err != nil {
		return nil, response, err
	}
	value := decodedResult21.Value

	if err != nil {
		return nil, response, err
	}
	return value, response, nil
}

// ReplaceConnectionById replaces a WFM connection (Set-CsTeamsShiftsConnection, PUT).
func (s *Service) ReplaceConnectionById(ctx context.Context, id string, update ConnectionUpdate) (*Connection, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.writeConnection(ctx, http.MethodPut, "Set-CsTeamsShiftsConnection", id, update)
}

// UpdateConnectionById changes fields of a WFM connection
// (Update-CsTeamsShiftsConnection, PATCH).
func (s *Service) UpdateConnectionById(ctx context.Context, id string, update ConnectionUpdate) (*Connection, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.writeConnection(ctx, http.MethodPatch, "Update-CsTeamsShiftsConnection", id, update)
}

func (s *Service) remove(ctx context.Context, command, collection, id string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !identifier.Segment(id) {
		return nil, ErrInput
	}
	return s.client.NewRequest(ctx).SetPathSegments(path(collection, id)...).SetHeaders(headers(command, nil)).Delete("")
}

// DeleteConnectionById removes a WFM connection (Remove-CsTeamsShiftsConnection).
func (s *Service) DeleteConnectionById(ctx context.Context, id string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	return s.remove(ctx, "Remove-CsTeamsShiftsConnection", connections, id)
}

// ListInstances reads every connector instance (Get-CsTeamsShiftsConnectionInstance).
func (s *Service) ListInstances(ctx context.Context) ([]*Instance, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}
	var decodedResult11 decodeListResult[Instance]

	response, err := s.client.NewRequest(
		ctx).SetPathSegments(path([]string{
		instances}...)...).SetHeaders(headers("Get-CsTeamsShiftsConnectionInstance", nil)).
		SetResult(&decodedResult11).
		Get("")
	if err != nil {
		return nil, response, err
	}
	values := decodedResult11.Value

	if err != nil {
		return nil, response, err
	}
	return values, response, nil
}

// GetInstanceById reads one connector instance
// (Get-CsTeamsShiftsConnectionInstance -ConnectorInstanceId).
func (s *Service) GetInstanceById(ctx context.Context, id string) (*Instance, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.Segment(id) {
		return nil, nil, ErrInput
	}
	var decodedResult12 decodeOneResult[Instance]

	response, err := s.client.NewRequest(
		ctx).SetPathSegments(path([]string{
		instances,
		id}...)...,
	).
		SetHeaders(headers("Get-CsTeamsShiftsConnectionInstance", nil)).
		SetResult(&decodedResult12).
		Get("")
	if err != nil {
		return nil, response, err
	}
	value := decodedResult12.Value

	if err != nil {
		return nil, response, err
	}
	return value, response, nil
}

func instanceBody(request InstanceRequest, etag *string) (map[string]any, bool) {
	body := map[string]any{}
	for key, value := range map[string]*string{"connectionId": request.ConnectionID, "designatedActorId": request.DesignatedActorID, "name": request.Name, "state": request.State, "_etag": etag} {
		if value != nil {
			if strings.ContainsFunc(*value, unicode.IsControl) {
				return nil, false
			}
			body[key] = *value
		}
	}
	if request.ConnectorAdminEmails != nil {
		for _, email := range request.ConnectorAdminEmails {
			if !identifier.Text(email) {
				return nil, false
			}
		}
		body["connectorAdminEmails"] = request.ConnectorAdminEmails
	}
	if request.SyncFrequencyInMin != nil {
		body["syncFrequencyInMin"] = *request.SyncFrequencyInMin
	}
	if request.SyncScenarios != nil {
		body["syncScenarios"] = request.SyncScenarios
	}
	return body, true
}

// CreateInstance creates a connector instance
// (New-CsTeamsShiftsConnectionInstance). It is never replayed automatically.
func (s *Service) CreateInstance(ctx context.Context, request InstanceRequest) (*Instance, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	body, ok := instanceBody(request, nil)
	if !ok {
		return nil, nil, ErrInput
	}
	var decodedResult22 decodeOneResult[Instance]

	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments(path(instances)...).
		SetHeaders(headers("New-CsTeamsShiftsConnectionInstance",

			nil)).SetBody(body).SetResult(&decodedResult22).
		Post("")
	return wire.ReadCreatedFromList(ctx, decodedResult22.Value, response, err,
		func(ctx context.Context) ([]*Instance, error) {
			items, _, err := s.ListInstances(ctx)
			return items, err
		},
		func(item *Instance) string {
			if item == nil || request.Name == nil || request.ConnectionID == nil || item.ConnectionID == nil || *item.ConnectionID != *request.ConnectionID {
				return ""
			}
			return wire.NamedID(*request.Name, item.Name, item.ID)
		}, s.GetInstanceById,
	)
}

func (s *Service) writeInstance(ctx context.Context, method, command, id string, update InstanceUpdate) (*Instance, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	body, ok := instanceBody(update.InstanceRequest, update.Etag)
	if !ok || !identifier.Segment(id) || !identifier.Text(update.IfMatch) {
		return nil, nil, ErrInput
	}
	var decodedResult23 decodeOneResult[Instance]

	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments(path(instances, id)...).SetHeaders(headers(command,
		&update.IfMatch)).SetBody(body).SetResult(&decodedResult23).
		Execute(method, "")
	if err != nil {
		return nil, response, err
	}
	value := decodedResult23.Value

	if err != nil {
		return nil, response, err
	}
	return value, response, nil
}

// ReplaceInstanceById replaces a connector instance
// (Set-CsTeamsShiftsConnectionInstance, PUT). IfMatch is required.
func (s *Service) ReplaceInstanceById(ctx context.Context, id string, update InstanceUpdate) (*Instance, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.writeInstance(ctx, http.MethodPut, "Set-CsTeamsShiftsConnectionInstance", id, update)
}

// UpdateInstanceById changes fields of a connector instance
// (Update-CsTeamsShiftsConnectionInstance, PATCH). IfMatch is required.
func (s *Service) UpdateInstanceById(ctx context.Context, id string, update InstanceUpdate) (*Instance, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.writeInstance(ctx, http.MethodPatch, "Update-CsTeamsShiftsConnectionInstance", id, update)
}

// DeleteInstanceById removes a connector instance
// (Remove-CsTeamsShiftsConnectionInstance).
func (s *Service) DeleteInstanceById(ctx context.Context, id string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	return s.remove(ctx, "Remove-CsTeamsShiftsConnectionInstance", instances, id)
}

// Validate asks the service to sign in to the WFM system with the given
// settings without saving them (Test-CsTeamsShiftsConnectionValidate). It
// sends credentials to the WFM system and is never replayed automatically.
func (s *Service) Validate(ctx context.Context, request ValidateRequest) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !identifier.Text(request.Name) || !identifier.Text(request.ConnectorID) || request.ConnectorSpecificSettings == nil {
		return nil, ErrInput
	}
	body := connectionBody(&request.Name, &request.ConnectorID, nil, nil, request.ConnectorSpecificSettings)
	return s.client.NewRequest(ctx).SetPathSegments([]string{root, "api", "v1", "connect"}...).SetHeaders(headers("Test-CsTeamsShiftsConnectionValidate", nil)).SetBody(body).Post("")
}
