# Teams Cortana policies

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

[Runnable examples for every method](../../../examples/teams_admin_api/teams_cortana_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `sdk.TeamsAdminAPI.TeamsCortanaPolicies` for the modern configuration and
grant paths selected by the MicrosoftTeams 8.1.0 baseline. SDK runtime calls
require no PowerShell. Retained commands do not prove feature availability or
effective tenant behavior.

The root supplies its shared identity-bound ConfigAPI backend and forest
discovery. Discovery affects X-MS-Target-Uri; credentials stay on the configured
service origin. Modern command headers are used throughout. Explicit identity
operations reject empty/whitespace identities. ListFiltered whitespace selects
the whole collection as the mapped source helper does.

## Settings and snapshots

All five settings are independent optional typed pointers: Description and
CortanaVoiceInvocationMode strings; AllowCortanaVoiceInvocation,
AllowCortanaAmbientListening and AllowCortanaInContextSuggestions Booleans. Nil
omits a setting; pointers to empty strings and false bind those values. Isolated
public declaration binding converts null strings to empty and numeric Boolean
zero to false, and rejects null Booleans and Boolean strings. The typed API
expresses accepted final values explicitly. It adds no mode enum, Description
length or cross-field rule; server/runtime validation remains separately qualified.

User/tenant grants require 200; group grants retain 202 acceptance separately from
204, including malformed accepted-body errors and future operation fields. An
actual POST response is required for acceptance; discovery metadata cannot prove
submission. Assign selects exactly one scope and omits absent/zero Rank like the
mapped wrapper. AssignToGroup can send explicit zero priority. Empty PolicyName
sends the captured clear form; effective clear semantics remain unqualified.
Tenant helper Force is Boolean; the public family does not expose Force. The
isolated mapped function rejects both PassThru forms; full runtime behavior is
not inferred from that seam.

All mutations disable replay. There is no implicit polling, restoration, elevation,
ETag or atomicity guarantee. See [unit tests](service_test.go)
and [lab acceptance](../../../docs/acceptance/cortana-policy-lab-acceptance.md).
All five commands and eight exact parameter sets have native/test mappings;
issue #113 and full qualification remain open.

## Owned CRUD acceptance

`TestAccCortanaPolicyCRUD` creates a uniquely named unassigned policy with a
non-default description and `AllowCortanaAmbientListening: false`. A description-only update
preserves that omitted flag. The test verifies list membership, deletes the
policy and confirms GET404 plus list absence. Both created/updated reads are
compared against MicrosoftTeams 8.1.0. Certificate and client-secret lab runs
passed; cleanup is independently verified.

`TestUnitOwnedCRUDUsesAcceptanceResponses` loads seven actual acceptance
responses from `testdata`, covering requests, read projections, sparse updates,
native statuses and typed absence. CI requires each owned CRUD test to reach
all four milestones, two PowerShell comparisons and verified cleanup.

User/tenant/group assignments and clear operations, effective client behavior,
delegated authentication, other clouds and remaining parameter scenarios still
require acceptance. The feature ticket stays open.


Group assignment returns the native operation receipt for HTTP 202 and nil for HTTP 204. HTTP status is available on the separate response; malformed 202 output retains that response and returns a decoding error.
