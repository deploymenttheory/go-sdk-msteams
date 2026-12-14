// Package configurationdiagnostics reads and writes configuration and policy
// instances of any type through the generic configuration route, and sends
// the support commands that clear service caches and publish policy schema
// defaults.
//
// The generic route is the one behind Get/New/Set/Remove-CsConfiguration:
// /Skype.Policy/configurations/{configType}[/configuration/{name}]. The module
// exports these commands only in support (OCE) sessions; the same calls work
// with tenant administrator credentials. Typed per-configuration services in
// this module remain the preferred way to manage a known configuration type.
package configurationdiagnostics

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"unicode"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	wire "github.com/deploymenttheory/go-sdk-msteams/msteams/internal/response"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policytransport"
	"resty.dev/v3"
)

// Service composes the bound ConfigAPI backend (with lazy forest discovery)
// for the generated commands and the direct policy protocol for
// Set-CsPublishPolicySchemaDefaults.
type Service struct {
	client client.ServiceClient
	policy *policytransport.Client
}

// NewService performs no I/O. Pass the backend and scope bound to ConfigAPI's
// audience.
func NewService(base client.Client, scope *client.Scope) *Service {
	base = client.Ensure(base)

	return &Service{client: client.NewServiceClient(configapi.New(base)), policy: policytransport.New(scope)}
}

func validOptional(value *string) bool {
	return value == nil || (*value != "" && !strings.ContainsFunc(*value, unicode.IsControl))
}

func versions(api, schema *string) (url.Values, bool) {
	if !validOptional(api) || !validOptional(schema) {
		return nil, false
	}
	query := url.Values{}
	if api != nil {
		query.Set("apiVersion", *api)
	}
	if schema != nil {
		query.Set("schemaVersion", *schema)
	}
	return query, true
}

func configurationPath(configType, name string) []string {
	path := []string{"Skype.Policy", "configurations", configType}
	if name != "" {
		path = append(path, "configuration", name)
	}
	return path
}

// List returns every instance of a configuration type
// (Get-CsConfiguration -ConfigType). The order is the service's; the module's
// wrapper moves Global first, which callers can do on Identity.
func (s *Service) List(ctx context.Context, configType string, options *ReadOptions) ([]*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if options == nil {
		options = &ReadOptions{}
	}
	query, ok := versions(options.APIVersion, options.SchemaVersion)
	if !identifier.Segment(configType) || !ok {
		return nil, nil, ErrInput
	}
	values := []*Configuration{}
	response, err := s.client.NewRequest(ctx).SetPathSegments(configurationPath(configType, "")...).SetQueryValues(query).SetHeaders(configapi.CommandHeaders("Get-CsConfiguration")).SetResult(&values).
		Execute(http.MethodGet, "")
	if err != nil {
		return nil, response, err
	}

	return values, response, nil
}

// GetById reads one instance by name, such as "Global" or
// "Tag:Name" (Get-CsConfiguration -ConfigType -ConfigName). A missing instance
// is an *client.APIError with status 404.
func (s *Service) GetById(ctx context.Context, configType, name string, options *ReadOptions) (*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if options == nil {
		options = &ReadOptions{}
	}
	query, ok := versions(options.APIVersion, options.SchemaVersion)
	if !identifier.Segment(configType) || !identifier.Segment(name) || !ok {
		return nil, nil, ErrInput
	}

	var value *Configuration
	response, err := s.client.NewRequest(ctx).SetPathSegments(configurationPath(configType, name)...).SetQueryValues(query).SetHeaders(configapi.CommandHeaders("Get-CsConfiguration")).SetResult(&value).
		Execute(http.MethodGet, "")
	if err != nil {
		return nil, response, err
	}

	return value, response, nil
}

func (s *Service) write(ctx context.Context, method, command, configType, name string, input ConfigurationRequest, options *WriteOptions, status int) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if options == nil {
		options = &WriteOptions{}
	}
	query, ok := versions(options.APIVersion, options.SchemaVersion)
	_, duplicate := input.Settings["Identity"]
	named := method == http.MethodPut
	if !identifier.Segment(configType) || !identifier.Segment(input.Identity) || duplicate || !ok || named != (name != "") || (named && !identifier.Segment(name)) {
		return nil, ErrInput
	}
	return s.client.NewRequest(ctx).SetPathSegments(configurationPath(configType, name)...).SetQueryValues(query).SetHeaders(configapi.CommandHeaders(command)).SetBody(input).Execute(method, "")
}

// Create creates a new instance of a configuration type
// (New-CsConfiguration). The service answers 201 with no body; read the
// instance back with CreateAndGet when the saved settings are needed.
func (s *Service) Create(ctx context.Context, configType string, input ConfigurationRequest, options *WriteOptions) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	return s.write(ctx, http.MethodPost, "New-CsConfiguration", configType, "", input, options, http.StatusCreated)
}

// CreateAndGet creates a named configuration and returns the saved resource
// alongside the original POST receipt.
func (s *Service) CreateAndGet(ctx context.Context, configType string, input ConfigurationRequest, options *WriteOptions) (*Configuration, *resty.Response, error) {
	receipt, err := s.Create(ctx, configType, input, options)
	var readOptions *ReadOptions
	if options != nil {
		readOptions = &ReadOptions{APIVersion: options.APIVersion, SchemaVersion: options.SchemaVersion}
	}
	return wire.ReadCreated(ctx, nil, receipt, err, input.Identity,
		func(ctx context.Context) ([]*Configuration, *resty.Response, error) {
			return s.List(ctx, configType, readOptions)
		},
		func(item *Configuration) string {
			if item == nil || item.Identity == nil {
				return ""
			}
			return *item.Identity
		},
		func(ctx context.Context, id string) (*Configuration, *resty.Response, error) {
			return s.GetById(ctx, configType, id, readOptions)
		},
	)
}

// UpdateById replaces the named instance with the request body
// (Set-CsConfiguration, an HTTP PUT). Properties the body omits are reset to
// the type's defaults, so send the complete instance. The module's wrapper
// names the instance by input.Identity; name is the path instance and is
// normally the same value.
func (s *Service) UpdateById(ctx context.Context, configType, name string, input ConfigurationRequest, options *WriteOptions) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	return s.write(ctx, http.MethodPut, "Set-CsConfiguration", configType, name, input, options, http.StatusNoContent)
}

// DeleteById deletes the named instance (Remove-CsConfiguration).
// It is never replayed automatically.
func (s *Service) DeleteById(ctx context.Context, configType, name string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !identifier.Segment(configType) || !identifier.Segment(name) {
		return nil, ErrInput
	}
	return s.client.NewRequest(ctx).SetPathSegments(configurationPath(configType, name)...).SetHeaders(configapi.CommandHeaders("Remove-CsConfiguration")).Delete("")
}

// ClearCache removes keys from the service's caches (Clear-CsCacheOperation).
// The service answers 200 when every key was removed and 206 with the keys it
// could not remove, per region. This is a support operation that affects
// service-wide caches; it is never replayed automatically.
func (s *Service) ClearCache(ctx context.Context, input ClearCacheRequest) ([]*CacheClearResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !validOptional(input.Region) {
		return nil, nil, ErrInput
	}
	for _, key := range input.KeysToDelete {
		if key == "" || strings.ContainsFunc(key, unicode.IsControl) {
			return nil, nil, ErrInput
		}
	}
	values := []*CacheClearResult{}
	response, err := s.client.NewRequest(ctx).SetPathSegments([]string{"Teams.InternalSupport", "CacheClear"}...).SetHeaders(configapi.CommandHeaders("Clear-CsCacheOperation")).SetBody(input).SetResult(&values).
		Execute(http.MethodPost, "")
	if err != nil {
		return nil, response, err
	}

	return values, response, nil
}

// PublishPolicySchemaDefaults asks the policy service to publish the schema
// defaults of one policy type (Set-CsPublishPolicySchemaDefaults). The
// request has no body and goes directly to the ConfigAPI endpoint, without
// forest discovery. It returns the response text, which the cmdlet writes
// unchanged. Any 2xx status succeeds; it is never replayed automatically.
func (s *Service) PublishPolicySchemaDefaults(ctx context.Context, policyType string) (string, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return "", nil, err
	}

	if !identifier.Segment(policyType) {
		return "", nil, ErrInput
	}
	var result string
	response, err := s.policy.NewRequest(ctx).SetHeader("X-MS-CmdletName", "Set-CsPublishPolicySchemaDefaults").SetPathSegments([]string{"Skype.Policy", "schemadefaults", policyType}...).SetResult(&result).Post("")
	return result, response, err
}
