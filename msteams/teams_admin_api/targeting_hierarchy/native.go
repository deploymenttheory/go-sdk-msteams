package targetinghierarchy

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"path"
	"reflect"
	"regexp"
	"strings"
	"unicode"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	wire "github.com/deploymenttheory/go-sdk-msteams/msteams/internal/response"
	"resty.dev/v3"
)

var tenantID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// V1Service owns targeting v1 singleton import/status/delete primitives.
type V1Service struct{ scope *client.Scope }

// V2Service owns hierarchy v2 primitives. Tenant paths come only from the session.
type V2Service struct{ scope *client.Scope }

// NewV1Service binds the v1 hierarchy service to its native backend.
func NewV1Service(scope *client.Scope) *V1Service { return &V1Service{scope: scope} }

// NewV2Service binds the v2 hierarchy service to its native backend.
func NewV2Service(scope *client.Scope) *V2Service { return &V2Service{scope: scope} }

// tenant resolves the validated tenant identity for hierarchy v2 paths.
func (s *V2Service) tenant(ctx context.Context) (string, error) {
	if err := client.CheckContext(ctx); err != nil {
		return "", err
	}
	if err := s.scope.ValidateBackend(client.Hierarchy); err != nil {
		return "", err
	}
	info, err := s.scope.Info()
	if err != nil {
		return "", err
	}
	if !tenantID.MatchString(info.TenantID) {
		return "", ErrTenantIdentity
	}
	return info.TenantID, nil
}

// newRequest selects the native route and its JSON response media type.
func newRequest(ctx context.Context, scope *client.Scope, parts ...string) *client.RequestBuilder {
	return scope.NewRequest(ctx).SetPathSegments(parts...).SetHeader("Accept", "application/json")
}

// v2Path prefixes a v2 subroute with the tenant's hierarchy path.
func v2Path(tenant string, parts ...string) []string {
	return append([]string{"api", "v1", "hierarchies", tenant}, parts...)
}

// validOperationID rejects path traversal and control characters.
func validOperationID(value string) bool {
	return value != "." && value != ".." && !strings.ContainsRune(value, '\\') && !strings.ContainsFunc(value, unicode.IsControl)
}

// GetOperationById performs one native status read. Blank requestID selects latest;
// a supplied selector is encoded as a query value, never interpolated into a URL.
func (s *V1Service) GetOperationById(ctx context.Context, requestID string) (*RetailOperation, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	req := newRequest(ctx, s.scope, "api", "rest", "v1", "nodes", "upload", "status")
	if strings.TrimSpace(requestID) != "" {
		req.SetQueryParam("requestId", requestID)
	}

	var value RetailOperation
	response, err := req.SetResult(&value).Get("")
	if err != nil {
		return nil, response, err
	}

	return &value, response, nil
}

// Delete sends one native singleton delete. It does not pre-read, replay or
// manufacture an inverse operation for this tenant-wide mutation.
func (s *V1Service) Delete(ctx context.Context) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	return newRequest(ctx, s.scope, "api", "rest", "v1", "nodes", "hierarchy").Delete("")
}

// GetById reads the singleton identified by the client session's tenant ID.
func (s *V2Service) GetById(ctx context.Context) (*json.RawMessage, *resty.Response, error) {
	return decodeHierarchy(s.get(ctx))
}

// get also serves as the existence probe for the CSV upload workflow.
func (s *V2Service) get(ctx context.Context) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	tenant, err := s.tenant(ctx)
	if err != nil {
		return nil, err
	}
	return newRequest(ctx, s.scope, v2Path(tenant)...).Get("")
}

// create submits the singleton required by the native CSV import route.
func (s *V2Service) create(ctx context.Context) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	tenant, err := s.tenant(ctx)
	if err != nil {
		return nil, err
	}
	body := struct {
		ID          string `json:"id"`
		DisplayName string `json:"displayName"`
	}{tenant, "Operational Hierarchy"}
	return newRequest(ctx, s.scope, "api", "v1", "hierarchies").SetBody(body).Post("")
}

// Create creates the tenant's hierarchy and returns its server-defined JSON
// and the original POST response. An empty response triggers read-back.
func (s *V2Service) Create(ctx context.Context) (*json.RawMessage, *resty.Response, error) {
	receipt, err := s.create(ctx)
	if !wire.EmptyCreate(receipt, err) {
		return decodeHierarchy(receipt, err)
	}
	return wire.ReadCreatedWith(ctx, nil, receipt, err, func(ctx context.Context) (*json.RawMessage, error) {
		value, _, err := s.GetById(ctx)
		return value, err
	})
}

func decodeHierarchy(response *resty.Response, err error) (*json.RawMessage, *resty.Response, error) {
	if err != nil {
		return nil, response, err
	}
	if response == nil || !json.Valid(response.Bytes()) {
		return nil, response, client.ErrDecode
	}
	return new(json.RawMessage(response.Bytes())), response, nil
}

// GetOperationById reads the selected v2 import operation or the latest operation.
func (s *V2Service) GetOperationById(ctx context.Context, operationID string) (*HierarchyOperation, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	tenant, err := s.tenant(ctx)
	if err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(operationID) == "" {
		operationID = "latest"
	}
	if !validOperationID(operationID) {
		return nil, nil, client.ErrRequest
	}

	var value HierarchyOperation
	response, err := newRequest(ctx, s.scope, v2Path(tenant, "operations", operationID)...).SetResult(&value).Get("")
	if err != nil {
		return nil, response, err
	}

	return &value, response, nil
}

// DeleteById sends one native delete for the bound tenant's v2 hierarchy.
func (s *V2Service) DeleteById(ctx context.Context) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	tenant, err := s.tenant(ctx)
	if err != nil {
		return nil, err
	}
	return newRequest(ctx, s.scope, v2Path(tenant)...).Delete("")
}

// csvPart validates the CSV source and builds the multipart file part.
func csvPart(input CSV) (client.MultipartPart, error) {
	if input.Body == nil {
		return client.MultipartPart{}, client.ErrRequest
	}
	body := reflect.ValueOf(input.Body)
	switch body.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		if body.IsNil() {
			return client.MultipartPart{}, client.ErrRequest
		}
	}
	name := path.Base(strings.ReplaceAll(input.Filename, "\\", "/"))
	if input.Filename == "" || name == "." || name == ".." || name == "/" || strings.ContainsFunc(name, unicode.IsControl) || input.MaxBytes <= 0 {
		return client.MultipartPart{}, client.ErrRequest
	}
	return client.MultipartPart{Name: "csvFile", Filename: name, ContentType: "application/json", Body: input.Body}, nil
}

// rejectCSV closes a rejected CSV source through the shared transfer client.
func rejectCSV(ctx context.Context, input CSV, reason error) error {
	// Reuse shared typed-nil/stream ownership handling without a valid method,
	// session, token or HTTP destination. Never expose a source Close error text.
	var scope *client.Scope
	_, err := scope.Upload(ctx, client.Request{}, input.Body, "application/json", input.MaxBytes, nil)
	if errors.Is(err, client.ErrStreamClose) {
		return errors.Join(reason, client.ErrStreamClose)
	}
	return reason
}

type importReceipt struct {
	version Version
	value   *ImportResult
}

// UnmarshalResponse decodes the version-specific operation identity and raw fields.
func (r *importReceipt) UnmarshalResponse(response *resty.Response) error {
	var fields map[string]json.RawMessage
	if json.Unmarshal(response.Bytes(), &fields) != nil || fields == nil {
		return client.ErrDecode
	}
	result := &ImportResult{RawFields: fields}
	r.value = result
	key := "requestId"
	if r.version == V2 {
		key = "id"
	}
	value, present := fields[key]
	if present && json.Unmarshal(value, &result.RequestID) != nil {
		return client.ErrDecode
	}
	if r.version == V2 && (!present || result.RequestID == nil || strings.TrimSpace(*result.RequestID) == "") {
		return client.ErrDecode
	}
	return nil
}

// ImportCSV streams one multipart request and always owns/closes Body, including
// validation failure. It never parses/converts CSV, creates a hierarchy or polls.
func (s *V1Service) ImportCSV(ctx context.Context, input CSV) (*ImportResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	part, err := csvPart(input)
	if err != nil {
		return nil, nil, rejectCSV(ctx, input, err)
	}
	result := importReceipt{version: V1}
	response, err := newRequest(ctx, s.scope, "api", "rest", "v1", "nodes", "upload").SetResult(&result).
		UploadMultipart(http.MethodPost, "", []client.MultipartPart{part}, input.MaxBytes)
	return result.value, response, err
}

// ImportCSV streams one multipart CSV upload to the bound tenant's v2 hierarchy.
func (s *V2Service) ImportCSV(ctx context.Context, input CSV) (*ImportResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	tenant, err := s.tenant(ctx)
	if err != nil {
		return nil, nil, rejectCSV(ctx, input, err)
	}
	part, err := csvPart(input)
	if err != nil {
		return nil, nil, rejectCSV(ctx, input, err)
	}
	result := importReceipt{version: V2}
	response, err := newRequest(ctx, s.scope, v2Path(tenant, "importCsv")...).SetResult(&result).
		UploadMultipart(http.MethodPost, "", []client.MultipartPart{part}, input.MaxBytes)
	return result.value, response, err
}
