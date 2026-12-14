# Teams network roaming policies

On an empty HTTP 201, `Create` lists the policies, matches the requested identity and reads the saved policy with `GetById`. It returns the policy and the original POST response. A read-back error also retains the POST response. Updates send the supplied settings directly.

| Method | Behavior |
| --- | --- |
| `GetById` | One policy GET. |
| `List` | One bare collection GET; this resource has no continuation contract. |
| `ListFiltered` | One collection GET and local identity filtering. |
| `UpdateById` | One sparse PUT using the supplied identity and bound settings; returns the initiating HTTP response. |
| `DeleteById` | One DELETE using the supplied identity. |
| `Create` | One POST. Returns the saved policy and the POST response. An empty 201 triggers read-back. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty update can return a nil policy. Errors retain the HTTP response, including decoding failures. The SDK sends the create POST once.

[Runnable examples for every method](../../../examples/teams_admin_api/teams_network_roaming_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `sdk.TeamsAdminAPI.TeamsNetworkRoamingPolicies` for the public 8.1.0
Get/New/Set/Remove functions. The public proxies select modern ConfigAPI helpers;
older compiled classes in the same package are not this service's wire contract.

The shared adapter discovers Teams tenant routing and sends X-MS-Target-Uri,
Accept and X-MS-CmdletName. It does not send MPACmdlet. Whole identities remain
one escaped route segment. Blank filters select all; malformed filters and invalid
identities fail before authentication. Lists have no nextLink/pagination contract.

Settings uses *string Description, *bool AllowIPVideo and *int64 MediaBitRateKb.
Nil omits a setting, while empty/false/zero values bind explicitly. The public
Boolean/Int64 parameters are non-nullable; the SDK does not invent JSON-null
bindings or undocumented numeric limits. Identity-only Set is accepted by the
source wrapper. The public proxy has no Force parameter. Mutations never replay.

Policy projects known nullable response fields and retains the owned RawJSON and
RawFields, including future properties and values that cannot fit a known typed
projection. Marshaling a received model returns its original complete snapshot.
An HTTP receipt is separate from read-back and effective network behavior.

Both certificate and client-secret acceptance read/list Global and manage a
uniquely named, unassigned policy with a non-default description, AllowIPVideo=false
and an explicit bitrate. A description-only PUT must preserve both omitted
settings. The test compares all three getters with PowerShell before/after,
lists, deletes and independently verifies typed GET404 and collection absence.
The tested lab SPN has Teams Administrator. Actual sanitized responses supply
unit fixtures; read-back failures, replay safety, integer precision, invalid input
and context handling have separate contract checks. No Global configuration,
network site, user/group assignment, license or role is changed.

See [qualification](../../../docs/acceptance/network-notification-lab-acceptance.md).
