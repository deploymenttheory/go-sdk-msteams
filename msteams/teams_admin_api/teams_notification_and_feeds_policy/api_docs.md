# Teams notification and feeds policies

On an empty HTTP 201, `Create` lists the policies, matches the requested identity and reads the saved policy with `GetById`. It returns the policy and the original POST response. A read-back error also retains the POST response. Updates send the supplied settings directly.

| Method | Behavior |
| --- | --- |
| `GetById` | One policy GET. |
| `List` | One bare collection GET; this resource has no continuation contract. |
| `ListFiltered` | One collection GET and local identity filtering. |
| `Create` | One POST. Returns the saved policy and the POST response. An empty 201 triggers read-back. |
| `UpdateById` | One sparse PATCH using the supplied identity and bound settings; returns the initiating HTTP response. |
| `DeleteById` | One DELETE using the supplied identity. |

Settings retain their documented omitted, null, empty, and zero-value distinctions. Supply complete replacement arrays for compiled policy list settings. Modern list operators, where supported by the request type, are sent to the server directly. An empty update can return a nil policy. Errors retain the HTTP response, including decoding failures. The SDK sends the create POST once.

[Runnable examples for every method](../../../examples/teams_admin_api/teams_notification_and_feeds_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `sdk.TeamsAdminAPI.TeamsNotificationAndFeedsPolicies`. The pinned public module
exports compiled Get, Set and Remove commands. The native SDK additionally offers
the POST create operation evidenced by the package's compiled New implementation
and verified against the lab. This does not add an exported cmdlet to the baseline.

Description, SuggestedFeedsEnabledType and TrendingFeedsEnabledType are nullable
source strings, with policy.Field[string] write bindings for omitted/null/empty
values. No enum or length limits are inferred from documentation examples.
Bound Force uses the compiled string form. Whole request execution is native Go;
PowerShell is only an opt-in test oracle. Mutations never replay automatically.

The compiled protocol uses MPACmdlet and command metadata without modern service
discovery. Scoped configuration identities split at the first slash; the remainder
is one escaped segment. Filter whitespace stays literal. Read models preserve
unknown fields and owned RawJSON; marshal returns the received snapshot.
Updates return the server's policy when present, or nil for an empty response,
alongside the HTTP response and error. Decode errors retain the
HTTP response; a successful status does not establish effective tenant settings.

Before the direct-update refactor, both application authentication modes passed owned create/read/update/list/delete
and explicit-null Description persistence. The first update changes only its
non-default description and preserves SuggestedFeedsEnabledType. A subsequent
JSON-null PATCH clears Description, is independently read back and matches the
pinned getter. Three PowerShell comparisons cover created, updated and cleared
states. Deletion requires independent GET404 and list absence. SDK-owned unassigned
policies and pre-create recovery journals isolate the lab lifecycle. The tested
role is Teams Administrator; no policy grants or Global changes are performed.

CI requires all CRUD assertions, the explicit-null check, three comparisons and
one cleaned journal entry. Twenty permanent sanitized response files across this
and network roaming's service feed their unit tests, including real empty 201/204
bodies and deleted404 responses. Effective feeds, delegated flows, locale-specific
filter behavior and other clouds remain separate qualification scenarios.

The direct-update refactor is verified with offline HTTP sequence tests. Live
tenant acceptance has not been rerun for this change.

See [qualification](../../../docs/acceptance/network-notification-lab-acceptance.md).
