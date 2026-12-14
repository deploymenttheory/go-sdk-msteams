package response

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

// ReadCreated resolves an empty synchronous create response through List and GetById.
// It returns the original POST response even when a read fails, so callers can
// distinguish an accepted create that failed read-back from a rejected write.
func ReadCreated[T, L any](
	ctx context.Context,
	value *T,
	receipt *resty.Response,
	createErr error,
	name string,
	list func(context.Context) ([]L, *resty.Response, error),
	identity func(L) string,
	getByID func(context.Context, string) (*T, *resty.Response, error),
) (*T, *resty.Response, error) {
	return ReadCreatedFromList(ctx, value, receipt, createErr, func(ctx context.Context) ([]L, error) {
		items, _, err := list(ctx)
		return items, err
	}, func(item L) string {
		if id := identity(item); id != "" && matchesCreatedName(name, id) {
			return id
		}
		return ""
	}, getByID)
}

// ReadCreatedFromList matches a caller-known key to the service's resource ID.
func ReadCreatedFromList[T, L any](
	ctx context.Context,
	value *T,
	receipt *resty.Response,
	createErr error,
	list func(context.Context) ([]L, error),
	match func(L) string,
	getByID func(context.Context, string) (*T, *resty.Response, error),
) (*T, *resty.Response, error) {
	return ReadCreatedWith(ctx, value, receipt, createErr, func(ctx context.Context) (*T, error) {
		items, err := list(ctx)
		if err != nil {
			return nil, fmt.Errorf("listing resources: %w", err)
		}
		item, err := MatchCreated(items, func(item L) bool { return match(item) != "" })
		if err != nil {
			return nil, err
		}
		result, _, err := getByID(ctx, match(item))
		if err != nil {
			return nil, fmt.Errorf("reading the matched identity: %w", err)
		}
		return result, nil
	})
}

// ReadCreatedWith resolves the saved resource from an empty, synchronous create
// receipt. A supplied body or another status follows the original result path.
func ReadCreatedWith[T any](
	ctx context.Context,
	value *T,
	receipt *resty.Response,
	createErr error,
	read func(context.Context) (*T, error),
) (*T, *resty.Response, error) {
	if !EmptyCreate(receipt, createErr) {
		return value, receipt, createErr
	}
	value, err := read(ctx)
	if err != nil {
		return nil, receipt, fmt.Errorf("create accepted but read-back failed: %w", err)
	}
	if value == nil {
		return nil, receipt, fmt.Errorf("create accepted but read-back returned no resource: %w", client.ErrDecode)
	}
	return value, receipt, nil
}

// EmptyCreate reports an empty synchronous success. Some typed decoders return
// ErrDecode for the empty body. Keep other errors and all nonempty bodies intact.
func EmptyCreate(receipt *resty.Response, createErr error) bool {
	if receipt == nil || (createErr != nil && !errors.Is(createErr, client.ErrDecode)) {
		return false
	}
	switch receipt.StatusCode() {
	case http.StatusOK, http.StatusCreated, http.StatusNoContent:
		return len(bytes.TrimSpace(receipt.Bytes())) == 0
	default:
		return false
	}
}

// MatchCreated returns the saved item only when exactly one listed item matches.
func MatchCreated[L any](items []L, match func(L) bool) (L, error) {
	var matched *L
	var zero L
	for i := range items {
		if !match(items[i]) {
			continue
		}
		if matched != nil {
			return zero, errors.New("multiple listed identities match the requested resource")
		}
		matched = &items[i]
	}
	if matched == nil {
		return zero, errors.New("the requested identity is missing from the list")
	}
	return *matched, nil
}

// NamedID returns the resource ID when a listed name matches the request.
func NamedID(want string, name, id *string) string {
	if name == nil || id == nil || !strings.EqualFold(*name, want) {
		return ""
	}
	return *id
}

func matchesCreatedName(name, id string) bool {
	const tagPrefix = "Tag:"
	if strings.EqualFold(name, id) {
		return true
	}
	// Teams can add Tag: to an identity that does not already carry the prefix.
	if prefix, _, _ := strings.Cut(name, ":"); strings.EqualFold(prefix, "Tag") {
		return false
	}
	return len(id) > len(tagPrefix) &&
		strings.EqualFold(id[:len(tagPrefix)], tagPrefix) &&
		strings.EqualFold(name, id[len(tagPrefix):])
}
