package batchdeployment

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"resty.dev/v3"
)

var (
	ErrInput    = errors.New("invalid batch deployment input")
	ErrResponse = client.ErrResponse
)

type CreateRequest struct {
	Archive       Archive
	UsersToNotify string
}

// Submission preserves both service identities and future response fields.
// An accepted response is not workflow completion; InstanceID addresses status.
type Submission struct {
	InstanceID  *string                    `json:"instanceId"`
	ExecutionID *string                    `json:"executionId"`
	RawFields   map[string]json.RawMessage `json:"-"`
}

func (Submission) String() string     { return "batch deployment submission (redacted)" }
func (s Submission) GoString() string { return s.String() }

// Status retains the original opaque status text. No terminal interpretation is
// inferred from Completed, which can include success, partial success or failure.
type Status struct{ Text string }

func (Status) String() string     { return "batch deployment status (redacted)" }
func (s Status) GoString() string { return s.String() }

type Service struct{ client client.ServiceClient }

// NewService injects the selected ConfigAPI backend/discovery adapter locally.
func NewService(base client.Client) *Service {
	base = client.Ensure(base)
	return &Service{client: client.NewServiceClient(configapi.New(base))}
}

// Create sends one Base64 ZIP submission and requires 202. It does not replay,
// poll or synthesize a successful deployment. Decoding failure after acceptance
// preserves partial response fields and HTTP metadata for reconciliation.
func (s *Service) Create(ctx context.Context, input CreateRequest) (*Submission, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if len(input.Archive.data) == 0 || strings.TrimSpace(input.UsersToNotify) == "" {
		return nil, nil, ErrInput
	}
	body := struct {
		DeploymentCSVs string `json:"DeploymentCsvs"`
		UsersToNotify  string `json:"UsersToNotify"`
	}{input.Archive.Encoded(), input.UsersToNotify}
	var result Submission
	response, err := s.client.NewRequest(ctx).SetPathSegments([]string{"Teams.FLWOrchestrator", "orchestration",
		"v1.0", "batchflwdeployment"}...).SetBody(body).SetHeader("X-MS-CmdletName",
		"New-CsBatchTeamsDeployment").SetResult(&result).Execute(http.MethodPost,
		"")

	if err != nil {
		return nil, response, err
	}
	if result.InstanceID == nil || strings.TrimSpace(*result.InstanceID) == "" {
		return &result, response, client.ErrDecode
	}
	return &result, response, nil
}

// GetById performs one raw status read. Named 400/404/500 responses remain Go
// errors, with original text/status available in response.Body/metadata. No JSON
// status grammar, list, mutation or waiter is invented from display strings.
func (s *Service) GetById(ctx context.Context, orchestrationID string) (*Status, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if strings.TrimSpace(orchestrationID) == "" || orchestrationID == "." || orchestrationID == ".." || strings.ContainsRune(orchestrationID, '\\') || strings.ContainsFunc(orchestrationID, unicode.IsControl) {
		return nil, nil, ErrInput
	}
	var status Status
	response, err := s.client.NewRequest(ctx).
		SetPathSegments("Teams.FLWOrchestrator", "orchestration", "v1.0", "scenarios", orchestrationID).
		SetHeader("X-MS-CmdletName", "Get-CsBatchTeamsDeploymentStatus").
		SetResult(&status.Text).Get("")
	if err != nil {
		return nil, response, err
	}
	return &status, response, nil
}

func (s *Submission) UnmarshalJSON(raw []byte) error {
	type submission Submission
	var decoded submission
	if err := client.DecodeFields(raw, &decoded, &decoded.RawFields); err != nil {
		return err
	}
	*s = Submission(decoded)
	return nil
}

func (*Submission) UnmarshalEmptyResponse() error { return client.ErrDecode }
