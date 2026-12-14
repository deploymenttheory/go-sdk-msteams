# Teams channels policies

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
| `Create` | One POST. Returns the saved policy and the POST response. An empty 201 triggers read-back. |
| `UpdateById` | One sparse PATCH using the supplied identity and bound settings; returns the initiating HTTP response. |
| `DeleteById` | One DELETE using the supplied identity. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty update can return a nil policy. Errors retain the HTTP response, including decoding failures. The SDK sends the create POST once.

[Runnable examples for every method](../../../examples/teams_admin_api/teams_channels_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `sdk.TeamsAdminAPI.TeamsChannelsPolicies` to manage TeamsChannelsPolicy.
The MicrosoftTeams 8.1.0 exports select compiled CRUD and modern grants. Native
SDK calls require no PowerShell runtime.

Pass full identities explicitly, such as Global or Tag:Lab. Compiled filter
whitespace is literal. `Create` sends one POST. `UpdateById` sends one sparse
PATCH with the supplied identity in both the route and JSON body. It does not
read or merge the stored policy. The returned `*Policy` is the actual response
body, or nil for an empty successful response. Errors retain the HTTP response,
including policy decoding failures. Use `GetById` explicitly for read-back.

## Settings

All 20 source settings are represented independently by `policy.Field[T]`: 14
strings and six Booleans. A zero Field omits a value; `policy.Set` binds a value;
`policy.Null` binds JSON null. Empty strings and false remain explicit.
AllowPrivateChannelCreation is Boolean; AllowCreatePrivateChannel is a separate
string mode. Newer creation, outside-team membership/sharing and default-type
fields are preserved alongside the legacy permissions. The captured setters do
not enforce enums, Description length or cross-field rules. Future string values
are allowed locally; server rules and effective behavior need tenant validation.

FutureMode demonstrates type/presence, not a qualified server value. Read models
retain nullable known fields, RawFields and an owned RawJSON snapshot. Marshaling
a read model returns the snapshot; change request settings to update a resource.
Known JSON fields require actual string/Boolean types. Arbitrary Newtonsoft
primitive coercions and the public binder are separate from this native contract.

## Grants and acceptance

User/tenant grants require HTTP 200. Group grants retain 202 acceptance separately
from 204, including malformed accepted payload errors and unknown operation
fields, without polling. Discovery 202 can never establish group submission.
PolicyName is an explicit string; empty sends the mapped helper's captured clear
form, but clearing/effective behavior is unqualified. Assign requires one scope
and omits nil/zero Rank like the mapped wrapper. AssignToGroup accepts optional
Int32 priority and can send explicit zero. Tenant helper Force is Boolean; the
public source family does not expose Force. Compiled CRUD Force is a bound string.

All mutations disable replay. HTTP submission/acceptance does not prove
persistence or effective channel restrictions. There is no implicit restore,
elevation or completion guarantee. Runtime PowerShell PassThru/flight behavior is
not inferred from isolated mapped function observations.

See [unit tests](service_test.go)
and [lab acceptance](../../../docs/acceptance/channels-policy-lab-acceptance.md).
All five commands/eight sets have native mappings. Full command/tenant
qualification and issue #111 remain open.

## Owned CRUD acceptance

`TestAccChannelsPolicyCRUD` creates a uniquely named unassigned policy with a
non-default description and `AllowPrivateChannelCreation: false`. A description-only update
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

## Dedicated empty-group acceptance (live proof pending)

`TestAccChannelsPolicyGroupAssignment` creates two owned policies using the
qualified Description and AllowPrivateChannelCreation=false settings. It verifies
generic assignment create/update/delete and the existing generated native
AssignToGroup at rank1, with six independent pinned comparisons. Native HTTP status, optional opaque OperationID and RawJSON remain distinct; HTTP 204 returns nil. No operation
getter route is invented; complete exact GetGroup/ListGroup read-back precedes
durable barrier advancement. Opaque IDs are replaced before response capture.

The integration-private barrier is shared with Online Voicemail through concrete
family adapters. Channels uses channels-grant-barrier/group-channels-barrier;
existing Voicemail names/kinds and journal compatibility are unchanged. A planned
or interrupted native intent cannot release either owned policy from empty,
foreign, denied or incomplete state. Exact owned read-back permits shared
restoration and independent absence checks before policy cleanup. Four journal
entries cover the group case; separate CRUD adds one. No user, Global, member,
licence, role or consent change is performed, and propagation is not inferred.

The direct CRUD method names and single-PATCH updates are verified offline; the
recorded tenant runs above predate this refactor. Runnable examples for every
service method are in [the examples directory](../../../examples/teams_admin_api/teams_channels_policy/README.md).


Group assignment returns the native operation receipt for HTTP 202 and nil for HTTP 204. HTTP status is available on the separate response; malformed 202 output retains that response and returns a decoding error.
