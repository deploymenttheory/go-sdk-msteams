package client

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

var ErrResponse = errors.New("backend response is invalid")
var ErrUnexpectedStatus = fmt.Errorf("unexpected successful HTTP status: %w", ErrResponse)

func (s *Scope) requiresNonNull(request Request) bool {
	if request.Header.Get("MPACmdlet") == "true" {
		return false
	}
	if s.backend == TeamsAdmin {
		return request.Header.Get("X-MS-CmdletName") != ""
	}
	path := strings.Join(request.Path, "/")
	if request.Method == http.MethodPost && strings.HasSuffix(path, "/installedApps") {
		return false
	}
	return s.serviceBound && s.backend == Graph && !strings.Contains(path, "appCatalogs/")
}

// validateResponse is backend policy. Resource methods never select success codes.
func (s *Scope) validateResponse(request Request, responseStatus int) error {
	if s.backend != Graph {
		if (s.backend == TeamsAdmin || s.backend == AppCatalog) && request.Header.Get("MPACmdlet") != "true" {
			key := request.Method + " " + request.Header.Get("X-MS-CmdletName")
			codes, ok := adminSuccessCodes[key]
			if !ok {
				codes, ok = adminProtocolCodes[key]
			}
			if ok {
				for _, code := range codes {
					if responseStatus == code {
						return nil
					}
				}
				return ErrUnexpectedStatus
			}
			if request.Header.Get("X-MS-CmdletName") != "" {
				switch request.Method {
				case http.MethodGet:
					if responseStatus != http.StatusOK {
						return ErrUnexpectedStatus
					}
				}
			}
		}
		return nil
	}
	if !s.serviceBound {
		return nil
	}
	path := strings.Join(request.Path, "/")
	if request.URL != "" {
		path = request.URL
	}
	known := false
	for _, segment := range []string{"/teams", "/groups", "/users", "/me", "/appCatalogs", "/teamwork"} {
		if strings.Contains("/"+path, segment) {
			known = true
			break
		}
	}
	if !known {
		return nil
	}
	if request.Method == http.MethodGet && len(request.Path) == 3 && request.Path[1] == "users" && responseStatus == http.StatusAccepted {
		return nil
	}
	if strings.Contains(path, "appCatalogs/") && !strings.Contains(path, "/appDefinitions/") {
		if strings.HasSuffix(path, "/appDefinitions") && request.Method == http.MethodPost {
			expected := http.StatusNoContent
			if request.Query.Get("requiresReview") == "true" {
				expected = http.StatusCreated
			}
			if responseStatus != expected {
				return ErrUnexpectedStatus
			}
		}
		return nil
	}
	if strings.HasSuffix(path, "/photo/$value") && request.Method == http.MethodPut && (responseStatus == http.StatusOK || responseStatus == http.StatusNoContent) {
		return nil
	}
	expected := 0
	switch request.Method {
	case http.MethodGet:
		expected = http.StatusOK
	case http.MethodPatch, http.MethodDelete:
		expected = http.StatusNoContent
	case http.MethodPut:
		expected = http.StatusNoContent
		if strings.HasSuffix(path, "/team") {
			expected = http.StatusCreated
		}
	case http.MethodPost:
		expected = http.StatusCreated
		if strings.HasSuffix(path, "/archive") || strings.HasSuffix(path, "/unarchive") || path == "v1.0/teams" || path == "beta/teams" {
			expected = http.StatusAccepted
		}
		if strings.HasSuffix(path, "/promote") || strings.HasSuffix(path, "/demote") {
			expected = http.StatusNoContent
		}
		if strings.HasSuffix(path, "/$batch") {
			expected = http.StatusOK
		}
		if strings.HasSuffix(path, "/channels") {
			if body, ok := request.Body.(interface{ SharedChannel() bool }); ok && body.SharedChannel() {
				expected = http.StatusAccepted
			}
		}
	}
	if strings.Contains(path, "/members/") && request.Method == http.MethodPatch {
		expected = http.StatusOK
	}
	if strings.Contains(path, "/installedApps") && request.Method == http.MethodPost {
		if strings.HasSuffix(path, "/upgrade") {
			expected = http.StatusNoContent
		} else if responseStatus == http.StatusOK && len(request.Path) > 1 && request.Path[1] == "teams" {
			return nil
		}
	}
	if strings.HasSuffix(path, "/$ref") && request.Method == http.MethodPost {
		expected = http.StatusNoContent
	}
	if expected != 0 && responseStatus != expected {
		return ErrUnexpectedStatus
	}
	return nil
}
