# Teams events policies

On an empty HTTP 201, `Create` lists the policies, matches the requested identity and reads the saved policy with `GetById`. It returns the policy and the original POST response. A read-back error also retains the POST response. Updates send the supplied settings directly.

| Method | Behavior |
| --- | --- |
| `Assign` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignUser` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignGroup` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignTenantDefault` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `GetById` | One policy GET. |
| `List` | One bare collection GET; this resource has no continuation contract. |
| `ListFiltered` | One collection GET and local identity filtering. |
| `Create` | One POST. Returns the saved policy and the POST response. An empty 201 triggers read-back. |
| `UpdateById` | One sparse PATCH using the supplied identity and bound settings; returns the initiating HTTP response. |
| `DeleteById` | One DELETE using the supplied identity. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty update can return a nil policy. Errors retain the HTTP response, including decoding failures. The SDK sends the create POST once.

[Runnable examples for every method](../../../examples/teams_admin_api/teams_events_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `sdk.TeamsAdminAPI.TeamsEventsPolicies` for the compiled MicrosoftTeams 8.1.0
TeamsEventsPolicy resource. The SDK runs native Go without a PowerShell runtime.

Pass the configuration identity explicitly, for example `Global` or `Tag:Lab`.
Scoped identities split at the first slash and escape the remainder as one opaque
name. Whitespace in wildcard filters remains literal. Read models retain nullable
typed getters, RawFields and an owned RawJSON snapshot. Marshaling a read model
returns its received snapshot; use request settings for changes.

All 25 settings use `policy.Field[T]`: 23 strings and nullable Boolean
AllowEventIntegrations/UseMicrosoftECDN. The zero Field omits a setting,
`policy.Set` binds a value and `policy.Null` binds explicit JSON null. Empty
strings, false and null remain distinct. Source strings are opaque: no enum,
Description length or cross-field restriction is inferred. Native JSON requires
typed strings/Booleans and does not emulate arbitrary shell coercion.

Compiled grants preserve nil versus empty PolicyName. User and tenant PATCH
bodies include additionalParameters:null; tenant PolicyName is capitalized and
forceSwitchPresent is Boolean. Required group Rank is signed Int32 and always
sent, including zero/negative values. Bound CRUD Force is a string. Empty/mixed
scope rejects before credentials/HTTP; the public parameterless Grant set has an
observed source error with no request. Group 202 returns raw model/HTTP metadata
without inferred polling or effective assignment semantics. Mutations never
replay automatically.

The pinned module exports compiled Core cmdlets for this family even though
modern configuration mappings also exist. Captures verify the actual exports;
modern mapping presence does not select modern dispatch.

See [unit tests](service_test.go)
and [lab acceptance](../../../docs/acceptance/events-policy-lab-acceptance.md).
All five commands/nine sets are mapped. Issue #118 remains open for full command
and tenant qualification.

## Owned CRUD acceptance

`TestAccEventsPolicyCRUD` creates a uniquely named unassigned policy with
non-default settings, verifies read-back, updates its description, checks list
membership, deletes it and confirms GET404 plus list absence. `AllowEventIntegrations: false` survives a description-only update.
Created/updated reads are compared with MicrosoftTeams 8.1.0. Certificate and
client-secret lab runs passed with independently verified cleanup.

`TestUnitOwnedCRUDUsesAcceptanceResponses` loads seven actual responses from
`testdata`, checking requests, typed projections, sparse updates, native statuses
and deleted-resource errors. CI requires four CRUD milestones, two pinned
comparisons per test and verified cleanup.

Assignments/clear, effective client behavior, delegated authentication, other
clouds and remaining parameter scenarios still need acceptance; the feature
ticket remains open.
