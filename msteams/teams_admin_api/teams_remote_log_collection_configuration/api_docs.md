# teams remote log collection configuration

Use `sdk.TeamsAdminAPI.TeamsRemoteLogCollectionConfigurations`.

| Method | Result |
| --- | --- |
| `GetById` | `*Configuration, *resty.Response, error` |
| `List` | `[]*Configuration, *resty.Response, error` |
| `ListFiltered` | `[]*Configuration, *resty.Response, error` |

The service retains its existing typed fields and native endpoint validation. GetById requires an explicit backend identity; use Global where the endpoint manages tenant settings.

Methods retain the HTTP response when the server rejects a request or its body cannot be decoded. Resource-returning mutations expose the actual server body, with nil for an empty acknowledgement. A successful HTTP response does not establish downstream propagation.

List reads one native response. Where supported, ListFiltered filters the received collection locally, preserves literal whitespace and rejects an explicitly empty pattern. There is no implicit pagination loop.

Requests use the compiled PolicyRP transport and selected Teams audience; there is no forest-discovery read for these endpoints.

See [manual examples](../../../examples/teams_admin_api/teams_remote_log_collection_configuration/README.md) and the package tests. Examples load the existing ignored `examples/config.local.json` through `msteams.LoadAuthConfigFromFile`.

The refactored sequence is verified offline. Historical response fixtures remain evidence of their recorded tenant runs; this refactor does not claim a new live qualification.
