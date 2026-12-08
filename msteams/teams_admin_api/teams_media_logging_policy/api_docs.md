# Media logging policy

Each native method sends its own API request. Resource creation and updates do not read the policy first, perform read-back, or poll for completion. Call `GetById` separately when you need to inspect stored values.

| Method | Behavior |
| --- | --- |
| `AssignToUser` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignTenantDefault` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignToGroup` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `Assign` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `GetById` | One policy GET. |
| `List` | One bare collection GET; this resource has no continuation contract. |
| `ListFiltered` | One collection GET and local identity filtering. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty successful write can return a nil resource; errors retain the HTTP response, including decoding failures. Mutations are not automatically replayed.

[Runnable examples for every method](../../../examples/teams_admin_api/teams_media_logging_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
`TeamsAdminAPI.TeamsMediaLoggingPolicies` implements the five public pinned 8.1.0
`Get-CsTeamsMediaLoggingPolicy` and `Grant-CsTeamsMediaLoggingPolicy` parameter sets
through modern ConfigAPI discovery. The baseline has no New/Set/Remove for this
policy. The service provides `Global` (AllowMediaLogging=false) and `Tag:Enabled`
(AllowMediaLogging=true).

`Policy` projects Identity, Description and AllowMediaLogging. It keeps the
complete owned response in RawJSON/RawFields, including unknown or unprojectable
fields. PolicyName is a required string even though PowerShell metadata marks it
optional: the mapped helper rejects an unbound name. PassThru only affects
PowerShell output. Native methods return response metadata, and group grants also
return a receipt. A 202 or 204 confirms submission, not propagation. Writes never
replay and share the caller's context and identity-bound transport. Invalid
identities, ambiguous scopes, malformed filters and cancelled contexts fail before
any HTTP request.

Qualification (client-secret, Teams Administrator): the lab read Global and
Tag:Enabled, listed and filtered them and confirmed an HTTP404. It compared the
results with pinned PowerShell. User and group grants of `Enabled` to the dedicated
SDK fixtures were read back, compared with PowerShell and reversed through journaled
restoration. GrantToTenant, delegated modes, other clouds and propagation are
unqualified. See
[qualification](../../../docs/acceptance/media-logging-lab-acceptance.md).


Group assignment returns the native operation receipt for HTTP 202 and nil for HTTP 204. HTTP status is available on the separate response; malformed 202 output retains that response and returns a decoding error.
