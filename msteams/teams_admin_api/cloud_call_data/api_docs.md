# Cloud call data connections

`TeamsAdminAPI.CloudCallData` calls the Modern ConfigAPI resource at
`/Teams.InternalSupport/CloudCallDataConnection`. The service uses the existing
ConfigAPI audience, forest discovery and session controls. Construction performs no I/O.

| Method | Request | Return |
| --- | --- | --- |
| `List(ctx)` | GET, HTTP 200 | `[]*Connection, *resty.Response, error` |
| `Create(ctx)` | POST with no body, HTTP 200 | `[]*Connection, *resty.Response, error` |

Both methods expose the actual returned connection array. Create performs one POST;
it does not read back, select one connection, poll, or infer ownership or completion.
There is no remove endpoint. Creation is never automatically replayed.

Empty response text is a nil array, `[]` is an allocated empty array, and null or
nonobject entries remain nil elements. Invalid object/null roots, malformed JSON
and undeclared successful statuses fail with the HTTP response retained. HTTP 201
is not a declared success for this resource. HTTP failures also retain the response.

Each connection keeps every server field in `RawFields`. The typed `Token` field
recognizes uppercase `Token` containing a string; absent, null, non-string or
wrong-case properties leave it nil. An empty string remains a nonnil pointer.
Tokens and response bodies can contain credentials. The manual examples print
only HTTP status and the number of returned connections.

The native request metadata uses `Get-CsCloudCallDataConnectionModern_Get` and
`New-CsCloudCallDataConnectionModern_New`. Public PowerShell proxies choose Modern
versus legacy through session flighting; this resource does not emulate that
selection or legacy remoting. It does not acquire additional permissions or a
fallback identity.

Historical app-only lab attempts returned HTTP 403. Those captures and offline
array-response tests do not qualify successful creation or token usability. No new
live requests were made for this refactor. See [unit tests](service_test.go) and
[manual examples](../../../examples/teams_admin_api/cloud_call_data/README.md).
