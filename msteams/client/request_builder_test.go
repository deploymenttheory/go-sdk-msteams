package client_test

import (
	"net/http"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
)

func TestUnitRequestBuilderTextResultsPreservePayload(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, contentType, body string
		status                  int
	}{
		{"plain", "text/plain", "published\r\n", http.StatusOK},
		{"json", "application/json", `{"published":true}`, http.StatusCreated},
		{"quoted", "application/json", `"published"`, http.StatusOK},
		{"whitespace", "text/plain", " \r\n\t", http.StatusOK},
		{"empty", "text/plain", "", http.StatusNoContent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			httpClient := localBackend(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", tc.contentType)
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}, nil)
			scope, _, _ := transportScope(t, client.TeamsAdmin, httpClient, "commercial")
			var result string
			response, err := scope.NewRequest(t.Context()).SetResult(&result).Get("/fixture")
			if err != nil || response == nil || result != tc.body || string(response.Bytes()) != tc.body {
				t.Fatal("text result or buffered response changed")
			}
		})
	}
}
