# Teams education assignments app policy

Each native method sends its own API request. Resource creation and updates do not read the policy first, perform read-back, or poll for completion. Call `GetById` separately when you need to inspect stored values.

| Method | Behavior |
| --- | --- |
| `GetById` | One policy GET. |
| `List` | One bare collection GET; this resource has no continuation contract. |
| `ListFiltered` | One collection GET and local identity filtering. |
| `UpdateById` | One sparse PATCH using the supplied identity and bound settings; returns the initiating HTTP response. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty successful write can return a nil resource; errors retain the HTTP response, including decoding failures. Mutations are not automatically replayed.

[Runnable examples for every method](../../../examples/teams_admin_api/teams_education_assignments_app_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
`Client.TeamsAdminAPI.TeamsEducationAssignmentsAppPolicies` exposes native Go
read/list/update operations for the public MicrosoftTeams 8.1.0 surface.
PowerShell is used only by development captures and separately enabled lab
comparisons. The baseline exports Get and Set. Unexported Core New/Remove/Grant
classes do not establish additional public operations.

Identities preserve the compiled first-slash scope/name escaping, with the
remainder treated as one opaque component. List consumes the bare collection,
puts exact Global identities first and adds no invented continuation. ListFiltered
performs local Identity/Tag wildcard selection. Whitespace is literal; use List
for omission, since a bound empty filter rejects locally.

Settings exposes all five nullable source strings: ParentDigestEnabledType,
MakeCodeEnabledType, TurnItInEnabledType, TurnItInAPIURL and TurnItInAPIKey. Use
policy.Set/Null to preserve omission, empty and explicit null. Enabled-type
strings remain opaque; the source model does not impose an enum or cross-field
rule. TurnItInAPIURL allows null, otherwise applies the source's explicit ASCII
HTTPS scheme alternatives with a nonempty non-LF suffix. It accepts an opaque
host, a space suffix and one final LF, and rejects empty, HTTP and a middle LF.
This validates the source string pattern; no TurnItIn network request occurs.

Response models own raw snapshots/future fields, preserve nullable values and
apply URL setter validation in input order. An earlier invalid URL fails even
if a later duplicate supplies a valid value. Typed strings/JSON remain strict;
arbitrary PowerShell object coercion is a separate shell behavior. Requests send
known settings without forwarding received unknown fields. Ordinary policy,
settings and result formatting is redacted. Raw snapshots/responses and the
TurnItIn API key remain caller-owned sensitive configuration.

Requests use the selected Teams audience/origin and compiled policy headers,
with a fresh UUID correlation and no modern forest target or Graph lookup.
Synthetic application/delegated tests establish wire behavior rather than live
authorization. Successful tenant updates/read-back/restoration, cloud/server
availability and effective assignment app behavior remain tracked under #186. See
[unit tests](service_test.go)
and the [lab acceptance record](../../../docs/acceptance/education-assignments-lab-acceptance.md).

The manual lab update/restore scenario requires a readable Disabled MakeCode
original, journals that string, temporarily sets Enabled and independently
restores Disabled. It omits every other setting, including the TurnItIn URL/key,
from writes and journals. Pinned comparisons cover all five known getter fields
before, after and following restoration. The scenario is subject to exact manual
runner selection and verified cleanup; its existence is not tenant success.
