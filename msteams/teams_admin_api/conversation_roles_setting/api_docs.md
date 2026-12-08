# conversation roles setting

Use `sdk.TeamsAdminAPI.ConversationRoleSettings`.

| Method | Result |
| --- | --- |
| `GetById` | `*Configuration, *resty.Response, error` |
| `List` | `[]*Configuration, *resty.Response, error` |
| `ListFiltered` | `[]*Configuration, *resty.Response, error` |
| `UpdateById` | `*Configuration, *resty.Response, error` |

UpdateRequest.Settings.ConversationRoles is a complete replacement list of conversation_role.RoleDefinition values. The SDK sends the supplied roles directly, including nested permissions. A selected nil slice becomes []; an explicit null list is rejected. There are no add/remove modifiers or cross-client preparation objects. Each selected role Id is validated using the role model constraint.

Updates send the caller-selected request directly. Resource methods do not fetch current settings, apply local list changes, perform read-back or poll for completion. Perform any read/verify/restore sequence explicitly in the calling application.

Omitted settings are preserved by the sparse request. Selected false, zero, empty and null values follow the request field type and its validation. Selected lists replace their full contents; omit a list to leave it unchanged.

Methods retain the HTTP response when the server rejects a request or its body cannot be decoded. Resource-returning mutations expose the actual server body, with nil for an empty acknowledgement. A successful HTTP response does not establish downstream propagation.

List reads one native response. Where supported, ListFiltered filters the received collection locally, preserves literal whitespace and rejects an explicitly empty pattern. There is no implicit pagination loop.

Requests use the compiled PolicyRP transport and selected Teams audience; there is no forest-discovery read for these endpoints.

See [manual examples](../../../examples/teams_admin_api/conversation_roles_setting/README.md) and the package tests. Examples load the existing ignored `examples/config.local.json` through `msteams.LoadAuthConfigFromFile`.

The refactored sequence is verified offline. Historical response fixtures remain evidence of their recorded tenant runs; this refactor does not claim a new live qualification.
