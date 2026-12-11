package client

import (
	"net/http"
	"strings"
	"time"
)

// retryPolicy is selected by the bound client, never by resource methods.
func (s *Scope) retryPolicy(request Request) (bool, time.Duration) {
	safe := request.Method == http.MethodGet || request.Method == http.MethodHead || request.Method == http.MethodOptions
	path := strings.Join(request.Path, "/")
	if request.URL != "" {
		path = request.URL
	}
	command := request.Header.Get("X-MS-CmdletName")
	// InternalSupport OCE calls have an explicit one-attempt protocol, including reads.
	if s.backend == TeamsAdmin && strings.Contains(path, "Teams.InternalSupport/") {
		return false, 0
	}
	if s.backend == TeamsAdmin && request.Method == http.MethodGet {
		for _, prefix := range []string{"Set-", "New-", "Remove-", "Grant-", "Clear-"} {
			if strings.HasPrefix(command, prefix) {
				safe = false
			}
		}
	}
	if s.backend == TeamsAdmin && request.Method == http.MethodPost && (strings.HasSuffix(path, "/ValidateUser") || strings.HasSuffix(path, "/GetPolicies")) {
		safe = true
	}
	// Graph operation status reads have a documented minimum retry interval.
	var floor time.Duration
	if s.backend == Graph && strings.Contains(path, "/operations/") {
		floor = 31 * time.Second
	}
	return safe, floor
}
