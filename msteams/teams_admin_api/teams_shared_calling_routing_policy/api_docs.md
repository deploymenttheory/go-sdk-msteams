# Teams shared calling routing policies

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
| `UpdateById` | One sparse PATCH using the supplied identity and bound settings; returns the initiating HTTP response. |
| `Create` | One POST. Returns the saved policy and the POST response. An empty 201 triggers read-back. |
| `DeleteById` | One DELETE using the supplied identity. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty update can return a nil policy. Errors retain the HTTP response, including decoding failures. The SDK sends the create POST once.

[Runnable examples for every method](../../../examples/teams_admin_api/teams_shared_calling_routing_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `sdk.TeamsAdminAPI.TeamsSharedCallingRoutingPolicies` for the public compiled
8.1.0 Get/New/Set/Remove/Grant commands.

The compiled source initializes an emergency-number regex but the inspected setter
does not execute it. The SDK introduces no extra local phone/GUID/enum restrictions.
Server validation and typed API errors remain authoritative. Bound Force uses the
compiled string form. Routing splits a scoped identity at the first slash and
escapes the remainder; MPACmdlet/command headers do not use modern discovery.
Writes never replay. Group Rank is signed Int32 and scope selection is explicit.

Both auth modes passed Global read/list and CRUD for an unassigned policy without
telephone associations: non-default description, explicit empty emergency list,
sparse description update, two pinned comparisons, list/delete and independent
GET404/list absence. The tested role is Teams Administrator. This does not prove
populated callback-list behavior. The lab inventory reads succeeded and returned
zero resource accounts and zero phone numbers. Dial codes were rejected by the
service; they are not valid callback fixtures.

The full opt-in populated test remains pending an explicit same-tenant resource
account plus two real unassigned callback numbers. It creates with one number,
checks sparse preservation, Add/Remove to the second, clears, lists and deletes.
The native implementation and request-only list-edit tests remain available.
Fixtures and journals stay private; only sanitized actual responses enter service
testdata. No phone numbers are allocated, assigned or purchased by these tests.

[Microsoft's setup guide](https://learn.microsoft.com/en-us/microsoftteams/shared-calling-setup)
and [parameter reference](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/set-csteamssharedcallingroutingpolicy?view=teams-ps)
describe resource accounts and emergency callback-number requirements. See
[qualification](../../../docs/acceptance/room-shared-calling-lab-acceptance.md).
