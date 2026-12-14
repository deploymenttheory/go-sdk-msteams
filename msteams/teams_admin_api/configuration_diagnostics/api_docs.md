# configuration diagnostics

Use `sdk.TeamsAdminAPI.ConfigurationDiagnostics`.

| Method | Result |
| --- | --- |
| `List` | `[]*Configuration, *resty.Response, error` |
| `GetById` | `*Configuration, *resty.Response, error` |
| `Create` | `*resty.Response, error` |
| `UpdateById` | `*resty.Response, error` |
| `DeleteById` | `*resty.Response, error` |
| `ClearCache` | `[]*CacheClearResult, *resty.Response, error` |
| `PublishPolicySchemaDefaults` | `string, *resty.Response, error` |

These generic configuration and cache/schema operations are support endpoints. List/GetById select a configuration type; Create supplies its Identity and settings; UpdateById performs a full PUT replacement, so omitted properties can reset to type defaults. ConfigurationRequest.Settings cannot duplicate Identity. ClearCache retains HTTP206 partial results. PublishPolicySchemaDefaults returns the native response text. These capabilities are not established for ordinary tenant administrator credentials.

Updates send the caller-selected request directly. `CreateAndGet` lists the
configuration type after the empty 201, matches the requested name and reads the
saved configuration by identity. It returns that configuration and the original
POST receipt. `Create` returns the low-level receipt.

Methods retain the HTTP response when the server rejects a request or its body cannot be decoded. Resource-returning mutations expose the actual server body, with nil for an empty acknowledgement. A successful HTTP response does not establish downstream propagation.

List reads one native response. Where supported, ListFiltered filters the received collection locally, preserves literal whitespace and rejects an explicitly empty pattern. There is no implicit pagination loop.

Requests retain the existing ConfigAPI routing and lazy authentication/discovery. Discovery selects the endpoint and does not load the resource being changed.

See [manual examples](../../../examples/teams_admin_api/configuration_diagnostics/README.md) and the package tests. Examples load the existing ignored `examples/config.local.json` through `msteams.LoadAuthConfigFromFile`.

The refactored sequence is verified offline. Historical response fixtures remain evidence of their recorded tenant runs; this refactor does not claim a new live qualification.
