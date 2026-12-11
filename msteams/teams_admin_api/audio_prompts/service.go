// Package audioprompts manages tenant audio files in Teams media storage, the
// prompts used by auto attendants, call queues and hold music. Custom prompt
// and prompt package builders for audio conferencing live in the
// audio_conferencing_prompts package, which owns the configuration they edit.
package audioprompts

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"resty.dev/v3"
)

const root = "Teams.MediaStorage"

// Service composes the bound ConfigAPI backend with lazy forest discovery.
type Service struct{ client client.ServiceClient }

// NewService performs no I/O. Pass the backend bound to ConfigAPI's audience.
func NewService(base client.Client) *Service {
	base = client.Ensure(base)
	return &Service{client: client.NewServiceClient(configapi.New(base))}
}

// application applies the module's normalization: empty or a case-insensitive
// known name becomes the canonical spelling; other values pass through.
func application(value string) (string, bool) {

	if value == "" {
		return TenantGlobal, true
	}
	for _, known := range []string{TenantGlobal, OrgAutoAttendant, HuntGroup} {
		if strings.EqualFold(value, known) {
			return known, true
		}
	}
	return value, identifier.Segment(value)
}

func decodeFile(response []byte,

) (*AudioFile, error) {
	var value AudioFile
	if err := json.Unmarshal([]byte(response),

		&value); err != nil {
		return nil, client.ErrDecode
	}
	return &value, nil
}

// List reads every audio file of one application, including files already
// marked for deletion. An empty applicationID means TenantGlobal.
func (s *Service) List(ctx context.Context, applicationID string) ([]*AudioFile, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	app, ok := application(applicationID)
	if !ok {
		return nil, nil, ErrInput
	}

	var values []*AudioFile
	response, err := s.client.NewRequest(ctx).SetPathSegments([]string{root, "audiofile", app}...).SetHeaders(
		configapi.CommandHeaders("Get-CsOnlineAudioFile")).
		SetBody(nil).SetResult(&values).
		Execute(http.MethodGet, "")
	if err != nil {
		return nil, response, err
	}

	for _, value := range values {
		if value == nil {
			return nil, response, client.ErrDecode
		}
	}
	return values, response, nil
}

// GetById reads one audio file. A deleted file may still read successfully
// with MarkedForDeletion true until the service purges it.
func (s *Service) GetById(ctx context.Context, applicationID, id string, options *GetOptions) (*AudioFile, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	app, ok := application(applicationID)
	if !ok || !identifier.Segment(id) {
		return nil, nil, ErrInput
	}
	var query url.Values
	if options != nil && options.DurationInMinutes != nil {
		query = url.Values{"durationInMins": {strconv.FormatInt(int64(*options.DurationInMinutes), 10)}}
	}
	var decodedResult44 decodeFileResult

	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments([]string{root, "audiofile",
		app,
		id}...).SetQueryValues(query).SetHeaders(configapi.CommandHeaders("Get-CsOnlineAudioFile")).SetResult(&decodedResult44).
		Get("")
	if err != nil {
		return nil, response, err
	}
	value := decodedResult44.Value

	if err != nil {
		return nil, response, err
	}
	return value, response, nil
}

// Create uploads an audio file (Import-CsOnlineAudioFile) and returns the
// immediate receipt. It is never replayed automatically; a lost response is
// reconciled by listing for the original file name.
func (s *Service) Create(ctx context.Context, request ImportRequest) (*AudioFile, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	app, ok := application(request.ApplicationID)
	if !ok || strings.TrimSpace(request.FileName) == "" || strings.ContainsFunc(request.FileName, unicode.IsControl) || len(request.Content) == 0 {
		return nil, nil, ErrInput
	}
	body := map[string]string{"ApplicationId": app, "OriginalFilename": request.FileName, "Content": base64.StdEncoding.EncodeToString(request.Content)}
	var decodedResult45 decodeFileResult

	response, err := s.client.NewRequest(
		ctx,
	).SetPathSegments([]string{root, "audiofile"}...,
	).SetHeaders(configapi.
		CommandHeaders("Import-CsOnlineAudioFile")).SetBody(body).
		SetResult(&decodedResult45).
		Post("")
	if err != nil {
		return nil, response, err
	}
	value := decodedResult45.Value

	if err != nil {
		return nil, response, err
	}
	return value, response, nil
}

// GetContentById downloads the audio bytes (Export-CsOnlineAudioFile).
func (s *Service) GetContentById(ctx context.Context, applicationID, id string) ([]byte, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	app, ok := application(applicationID)
	if !ok || !identifier.Segment(id) {
		return nil, nil, ErrInput
	}

	var fields map[string]json.RawMessage
	response, err := s.client.NewRequest(ctx).SetPathSegments([]string{root, "audiofile", app, id, "content"}...).SetQueryValues(
		nil).SetHeaders(configapi.CommandHeaders("Export-CsOnlineAudioFile")).SetBody(
		nil).SetResult(&fields).
		Execute(http.MethodGet, "")
	if err != nil {
		return nil, response, err
	}

	content, err := decodeContent(fields["Content"])
	if err != nil || content == nil {
		return nil, response, client.ErrDecode
	}
	return content, response, nil
}

// DeleteById marks a TenantGlobal audio file for deletion, as the module's
// Remove-CsOnlineAudioFile always does. The file stays readable with
// MarkedForDeletion true; deleting it again is rejected by the service.
func (s *Service) DeleteById(ctx context.Context, id string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !identifier.Segment(id) {
		return nil, ErrInput
	}
	return s.client.NewRequest(ctx).SetPathSegments([]string{root, "audiofile", TenantGlobal, id}...).SetHeaders(configapi.CommandHeaders("Remove-CsOnlineAudioFile")).Delete("")
}
