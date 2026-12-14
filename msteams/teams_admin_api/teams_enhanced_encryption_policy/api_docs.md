# Teams enhanced encryption policy

On an empty HTTP 201, `Create` lists the policies, matches the requested identity and reads the saved policy with `GetById`. It returns the policy and the original POST response. A read-back error also retains the POST response. Updates send the supplied settings directly.

| Method | Behavior |
| --- | --- |
| `AssignToUser` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignTenantDefault` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `AssignToGroup` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `Assign` | Submits the selected native assignment request; returned acceptance does not establish propagation. |
| `GetById` | One policy GET. |
| `List` | One bare collection GET; this resource has no continuation contract. |
| `ListFiltered` | One collection GET and local identity filtering. |
| `UpdateById` | One sparse PUT using the supplied identity and bound settings; returns the initiating HTTP response. |
| `DeleteById` | One DELETE using the supplied identity. |
| `Create` | One POST. Returns the saved policy and the POST response. An empty 201 triggers read-back. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty update can return a nil policy. Errors retain the HTTP response, including decoding failures. The SDK sends the create POST once.

[Runnable examples for every method](../../../examples/teams_admin_api/teams_enhanced_encryption_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
`Client.TeamsAdminAPI.TeamsEnhancedEncryptionPolicies` exposes native modern
configuration CRUD/list and user/tenant/group assignments. PowerShell is used
only by development captures and separately enabled lab comparisons.

Settings contains optional Description, CallingEndToEndEncryptionEnabledType and
MeetingEndToEndEncryption strings. Nil omits a field; a pointer to an empty string
sends it explicitly. The public declaration binder converts null strings to empty.
Private calling-mode metadata lists Disabled and DisabledUserOverride, but the
captured modern property-bag validator and declaration binder do not enforce that
set. Future mode strings remain representable. Server and legacy constraints
still require qualification.

Assign selects exactly one User/Tenant/Group scope. Empty PolicyName sends the
captured clear form; no effective-clear guarantee is implied. User/tenant grants
require HTTP 200. The tenant primitive exposes the generated helper's Boolean
Force; the public family does not expose a Force parameter. Group grants retain
202 acceptance and operation metadata separately from 204. Only an actual POST
response can establish acceptance, including after an accepted malformed reply;
discovery metadata cannot. No polling is added.

Assign omits absent/zero group Rank as the mapped helper does. The lower-level
AssignToGroup accepts explicit zero priority, matching the generated DTO, and
preserves negative int32 values without guessing server constraints. PassThru is
not supported by the captured mapped grant function; Go returns typed results.

Policy snapshots own complete original JSON and unknown fields. Known values
project independently; unknown/unprojectable shapes stay raw with nil typed
projections rather than fabricated values. Ordinary policy/settings/result
formatting is redacted; raw snapshots/responses remain caller-owned sensitive
configuration. Requests send known settings without forwarding received fields.

The selected Teams ConfigAPI backend supplies forest discovery, audience/origin
validation and headers. The family uses modern headers without MPACmdlet. Native
API methods are independent of PowerShell release numbers and internal flight
switches. Synthetic application/delegated comparisons establish wire behavior,
not tenant authorization, persistence or effective encryption. See
[unit tests](service_test.go)
and the [lab acceptance record](../../../docs/acceptance/enhanced-encryption-lab-acceptance.md).
Issue #117 and full command/tenant qualification remain open.

## Owned CRUD acceptance

`TestAccEnhancedEncryptionPolicyCRUD` creates a uniquely named unassigned policy with
non-default settings, verifies read-back, updates its description, checks list
membership, deletes it and confirms GET404 plus list absence. `CallingEndtoEndEncryptionEnabledType: Disabled` survives a description-only update.
Created/updated reads are compared with MicrosoftTeams 8.1.0. Certificate and
client-secret lab runs passed with independently verified cleanup.

`TestUnitOwnedCRUDUsesAcceptanceResponses` loads seven actual responses from
`testdata`, checking requests, typed projections, sparse updates, native statuses
and deleted-resource errors. CI requires four CRUD milestones, two pinned
comparisons per test and verified cleanup.

Assignments/clear, effective client behavior, delegated authentication, other
clouds and remaining parameter scenarios still need acceptance; the feature
ticket remains open.


Group assignment returns the native operation receipt for HTTP 202 and nil for HTTP 204. HTTP status is available on the separate response; malformed 202 output retains that response and returns a decoding error.
