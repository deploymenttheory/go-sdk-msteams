package client

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"

	"resty.dev/v3"
)

// ResponseDecoder lets backend result models project buffered text, headers or
// receipt metadata. Implementations must not read or close the response stream.
type ResponseDecoder interface {
	UnmarshalResponse(*resty.Response) error
}

func decodeResult(response *resty.Response, result any) error {
	if result == nil {
		return nil
	}
	// Text and byte destinations receive the buffered payload unchanged. JSON
	// object destinations continue through the typed JSON decoder below.
	switch value := result.(type) {
	case *string:
		if value == nil {
			return ErrDecode
		}
		*value = string(response.Bytes())
		return nil
	case *[]byte:
		if value == nil {
			return ErrDecode
		}
		*value = bytes.Clone(response.Bytes())
		return nil
	}
	if decoder, ok := result.(ResponseDecoder); ok {
		if decoder.UnmarshalResponse(response) != nil {
			return ErrDecode
		}
		return nil
	}
	if len(bytes.TrimSpace(response.Bytes())) == 0 {
		if response.StatusCode() != http.StatusNoContent {
			if empty, ok := result.(interface{ UnmarshalEmptyResponse() error }); ok && empty.UnmarshalEmptyResponse() != nil {
				return ErrDecode
			}
		}
		return nil
	}
	if json.Unmarshal(response.Bytes(), result) != nil {
		return ErrDecode
	}
	return nil
}

// CheckContext validates a caller context without starting an operation or I/O.
func CheckContext(ctx context.Context) error {
	if ctx == nil {
		return ErrNilContext
	}
	return ctx.Err()
}

// ValidateBackend checks the bound backend and local session without acquiring
// credentials or sending a request. Lazy pager constructors use this same check.
func (s *Scope) ValidateBackend(backend Backend) error {
	if s == nil || s.session == nil {
		return ErrClosed
	}
	if s.backend != backend {
		return ErrDestination
	}
	_, err := s.session.Info()
	return err
}
