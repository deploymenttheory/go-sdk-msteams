package configapi

import "net/http"

// CommandHeaders creates the generated ConfigAPI JSON/cmdlet headers. Compiled
// provider correlation and MPACmdlet headers remain in policytransport.
func CommandHeaders(command string) http.Header {
	return http.Header{"Accept": {"application/json"}, "X-MS-CmdletName": {command}}
}
