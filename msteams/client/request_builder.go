package client

import (
	"context"
	"io"
	"net/http"
	"net/url"

	"resty.dev/v3"
)

// RequestExecutor executes a complete request through a bound backend. It is
// injectable so service tests can inspect requests without HTTP or credentials.
type RequestExecutor func(context.Context, Request, any) (*resty.Response, error)

// RequestBuilder describes one operation; execution policy belongs to its client.
// Builders are single-operation values and must not be shared between goroutines.
type RequestBuilder struct {
	ctx      context.Context
	execute  RequestExecutor
	request  Request
	result   any
	transfer TransferClient
}

// NewRequest constructs a lazy request for a backend executor. No I/O occurs.
func NewRequest(ctx context.Context, execute RequestExecutor) *RequestBuilder {
	return &RequestBuilder{ctx: ctx, execute: execute}
}

func (s *Scope) NewRequest(ctx context.Context) *RequestBuilder {
	b := NewRequest(ctx, s.execute)
	b.transfer = s
	return b
}

func (b *RequestBuilder) Upload(method, path string, source io.ReadCloser, contentType string, maxBytes int64) (*resty.Response, error) {
	request := b.request
	request.Method = method
	request.URL = path
	backend := b.transfer
	if backend == nil {
		var missing *Scope
		backend = missing
	}
	return backend.Upload(b.ctx, request, source, contentType, maxBytes, b.result)
}

func (b *RequestBuilder) Download(path string, destination io.Writer, maxBytes int64) (*resty.Response, int64, error) {
	request := b.request
	request.Method = http.MethodGet
	request.URL = path
	backend := b.transfer
	if backend == nil {
		var missing *Scope
		backend = missing
	}
	return backend.Download(b.ctx, request, destination, maxBytes)
}

func (b *RequestBuilder) UploadMultipart(method, path string, parts []MultipartPart, maxBytes int64) (*resty.Response, error) {
	request := b.request
	request.Method = method
	request.URL = path
	backend, ok := b.transfer.(interface {
		UploadMultipart(context.Context, Request, []MultipartPart, int64, any) (*resty.Response, error)
	})
	if !ok {
		var missing *Scope
		backend = missing
	}
	return backend.UploadMultipart(b.ctx, request, parts, maxBytes, b.result)
}

func (b *RequestBuilder) SetHeader(key, value string) *RequestBuilder {
	if b.request.Header == nil {
		b.request.Header = make(http.Header)
	}
	b.request.Header.Set(key, value)
	return b
}
func (b *RequestBuilder) SetHeaders(headers http.Header) *RequestBuilder {
	b.request.Header = make(http.Header, len(headers))
	for key, values := range headers {
		canonical := http.CanonicalHeaderKey(key)
		b.request.Header[canonical] = append(b.request.Header[canonical], values...)
	}
	return b
}
func (b *RequestBuilder) SetQueryParam(key, value string) *RequestBuilder {
	if b.request.Query == nil {
		b.request.Query = make(url.Values)
	}
	b.request.Query.Set(key, value)
	return b
}
func (b *RequestBuilder) SetQueryParams(values map[string]string) *RequestBuilder {
	for key, value := range values {
		b.SetQueryParam(key, value)
	}
	return b
}
func (b *RequestBuilder) SetQueryValues(values url.Values) *RequestBuilder {
	b.request.Query = make(url.Values, len(values))
	for key, value := range values {
		b.request.Query[key] = append([]string(nil), value...)
	}
	return b
}
func (b *RequestBuilder) SetPathSegments(path ...string) *RequestBuilder {
	b.request.Path = append([]string(nil), path...)
	return b
}
func (b *RequestBuilder) SetBody(body any) *RequestBuilder     { b.request.Body = body; return b }
func (b *RequestBuilder) SetResult(result any) *RequestBuilder { b.result = result; return b }

func (b *RequestBuilder) Execute(method, destination string) (*resty.Response, error) {
	if b.execute == nil {
		if err := CheckContext(b.ctx); err != nil {
			return nil, err
		}
		return nil, ErrClosed
	}
	request := b.request
	request.Method = method
	request.URL = destination
	response, err := b.execute(b.ctx, request, b.result)
	if response == nil && err == nil {
		return nil, ErrDecode
	}
	return response, err
}
func (b *RequestBuilder) Get(path string) (*resty.Response, error) {
	return b.Execute(http.MethodGet, path)
}
func (b *RequestBuilder) Head(path string) (*resty.Response, error) {
	return b.Execute(http.MethodHead, path)
}
func (b *RequestBuilder) Options(path string) (*resty.Response, error) {
	return b.Execute(http.MethodOptions, path)
}
func (b *RequestBuilder) Post(path string) (*resty.Response, error) {
	return b.Execute(http.MethodPost, path)
}
func (b *RequestBuilder) Put(path string) (*resty.Response, error) {
	return b.Execute(http.MethodPut, path)
}
func (b *RequestBuilder) Patch(path string) (*resty.Response, error) {
	return b.Execute(http.MethodPatch, path)
}
func (b *RequestBuilder) Delete(path string) (*resty.Response, error) {
	return b.Execute(http.MethodDelete, path)
}
