package client_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

type responseTransport func(context.Context, client.Request, any) (*resty.Response, error)

func (f responseTransport) Do(ctx context.Context, request client.Request, result any) (*resty.Response, error) {
	return f(ctx, request, result)
}

func TestUnitExpectedStatusesPreserveResponseErrorAndRequest(t *testing.T) {
	t.Parallel()
	statusError := client.ErrDecode
	transportError := errors.New("transport failure")
	for _, tc := range []struct {
		name               string
		status             int
		failure, errorWant error
		noResponse         bool
	}{
		{"resource", 200, nil, nil, false},
		{"empty receipt", 204, nil, nil, false},
		{"successful response metadata", 202, nil, nil, false},
		{"HTTP failure", 403, transportError, transportError, false},
		{"decode failure", 200, client.ErrDecode, client.ErrDecode, false},
		{"missing response", 0, nil, statusError, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &resty.Response{RawResponse: &http.Response{StatusCode: tc.status, Header: make(http.Header)}}
			if tc.noResponse {
				r = nil
			}
			calls := 0
			result := new(string)
			transport := responseTransport(func(ctx context.Context, request client.Request, out any) (*resty.Response, error) {
				calls++
				if ctx != t.Context() || request.Method != http.MethodPost || out != result {
					t.Error("request or output ownership changed")
				}
				return r, tc.failure
			})
			got, err := (transport).NewRequest(t.Context()).SetResult(result).Post("")
			if got != r || !errors.Is(err, tc.errorWant) || calls != 1 {
				t.Fatalf("response/error/request count changed: %v, calls=%d", err, calls)
			}
		})
	}
}

func TestUnitSharedValidationNeverAcquiresCredentials(t *testing.T) {
	t.Parallel()
	scope, session, provider := transportScope(t, client.Graph, &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
		t.Error("validation sent HTTP")
		return nil, client.ErrTransport
	})}, "commercial")
	if err := scope.ValidateBackend(client.Graph); err != nil {
		t.Fatal(err)
	}
	if err := scope.ValidateBackend(client.TeamsAdmin); !errors.Is(err, client.ErrDestination) {
		t.Fatal(err)
	}
	session.Close()
	if err := scope.ValidateBackend(client.Graph); !errors.Is(err, client.ErrClosed) {
		t.Fatal(err)
	}
	if len(provider.requests) != 0 {
		t.Fatal("validation acquired a token")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	//nolint:staticcheck // This regression intentionally verifies rejection of a nil caller context.
	if !errors.Is(client.CheckContext(nil), client.ErrNilContext) || !errors.Is(client.CheckContext(ctx), context.Canceled) {
		t.Fatal("context errors changed")
	}
	_, err := client.NewRequest(ctx, nil).Get("")
	if !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation must precede transport access")
	}
}

func (f responseTransport) NewRequest(ctx context.Context) *client.RequestBuilder {
	return client.NewRequest(ctx, f.Do)
}
