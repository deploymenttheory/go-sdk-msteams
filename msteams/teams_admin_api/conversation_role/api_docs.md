# conversation role

Use `sdk.TeamsAdminAPI.ConversationRoles`.

| Method | Result |
| --- | --- |
| `GetById` | `*Role, *resty.Response, error` |
| `List` | `[]*Role, *resty.Response, error` |
| `ListFiltered` | `[]*Role, *resty.Response, error` |
| `UpdateById` | `*Role, *resty.Response, error` |
| `Create` | `*Role, *resty.Response, error` |
| `DeleteById` | `*Role, *resty.Response, error` |

GetById, Create, UpdateById and DeleteById take the full backend identity, such as Global/{role-id}. Settings.ID is the distinct Id property and is sent only when selected; nonnull Id values must match the existing GUID model constraint. Create requires Permissions. PermissionSettings sends the supplied Chat and Calling values directly, including false and null flags. Permission writes have not been qualified in a new live run. DateTime retains its kind and precision validation. The SDK does not discard nested permissions, generate role IDs or bind requests to a preparing client.

Updates send the caller-selected request directly. Resource methods do not fetch current settings, apply local list changes, perform read-back or poll for completion. Perform any read/verify/restore sequence explicitly in the calling application.

Omitted settings are preserved by the sparse request. Selected false, zero, empty and null values follow the request field type and its validation. Selected lists replace their full contents; omit a list to leave it unchanged.

Methods retain the HTTP response when the server rejects a request or its body cannot be decoded. Resource-returning mutations expose the actual server body, with nil for an empty acknowledgement. A successful HTTP response does not establish downstream propagation.

List reads one native response. Where supported, ListFiltered filters the received collection locally, preserves literal whitespace and rejects an explicitly empty pattern. There is no implicit pagination loop.

Requests use the compiled PolicyRP transport and selected Teams audience; there is no forest-discovery read for these endpoints.

See [manual examples](../../../examples/teams_admin_api/conversation_role/README.md) and the package tests. Examples load the existing ignored `examples/config.local.json` through `msteams.LoadAuthConfigFromFile`.

The refactored sequence is verified offline. Historical response fixtures remain evidence of their recorded tenant runs; this refactor does not claim a new live qualification.
