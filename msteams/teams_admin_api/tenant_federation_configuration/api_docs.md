# tenant federation configuration

Use `sdk.TeamsAdminAPI.TenantFederationConfigurations`.

| Method | Result |
| --- | --- |
| `ListFiltered` | `[]Configuration, *resty.Response, error` |
| `GetById` | `*Configuration, *resty.Response, error` |
| `List` | `[]Configuration, *resty.Response, error` |
| `UpdateById` | `*resty.Response, error` |

AllowedDomains retains its native typed allow-all/list choice. AllowedDomainsAsAList, BlockedDomains and AllowedTrialTenantDomains accept complete policy.StringList values. AllowedDomains and AllowedDomainsAsAList are mutually exclusive. UpdateById sends the native PUT with the caller-supplied fields.

Updates send the caller-selected request directly. Resource methods do not fetch current settings, apply local list changes, perform read-back or poll for completion. Perform any read/verify/restore sequence explicitly in the calling application.

Omitted settings are preserved by the sparse request. Selected false, zero, empty and null values follow the request field type and its validation. Selected lists replace their full contents; omit a list to leave it unchanged.

Methods retain the HTTP response when the server rejects a request or its body cannot be decoded. Resource-returning mutations expose the actual server body, with nil for an empty acknowledgement. A successful HTTP response does not establish downstream propagation.

List reads one native response. Where supported, ListFiltered filters the received collection locally, preserves literal whitespace and rejects an explicitly empty pattern. There is no implicit pagination loop.

Requests retain the existing ConfigAPI routing and lazy authentication/discovery. Discovery selects the endpoint and does not load the resource being changed.

See [manual examples](../../../examples/teams_admin_api/tenant_federation_configuration/README.md) and the package tests. Examples load the existing ignored `examples/config.local.json` through `msteams.LoadAuthConfigFromFile`.

The refactored sequence is verified offline. Historical response fixtures remain evidence of their recorded tenant runs; this refactor does not claim a new live qualification.
