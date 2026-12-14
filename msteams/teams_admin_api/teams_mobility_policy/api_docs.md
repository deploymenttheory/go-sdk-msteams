# Teams mobility policy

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

[Runnable examples for every method](../../../examples/teams_admin_api/teams_mobility_policy/README.md) use the gitignored `examples/config.local.json`.

Protocol and validation notes below retain source and recorded-tenant evidence. Any linked live runs predate this refactor; they do not claim live validation of these changes.
Use `sdk.TeamsAdminAPI.TeamsMobilityPolicies` for the compiled public 8.1.0
Get/New/Set/Remove/Grant command surface.

Five nullable string getters and `policy.Field[string]` settings preserve
Description, IPAudioMobileMode, IPVideoMobileMode, MobileDialerPreference and
LinksInTeams. Omission, explicit null and an empty string remain distinct. The
pinned setters impose no enum/GUID/length validation, so documented examples are
not converted into local restrictions. Unknown response fields and owned complete
JSON remain available in RawFields/RawJSON; marshal returns the received snapshot.

Grant requires exactly one scope. The baseline's empty Identity set has no
operation and fails locally. User names are escaped whole route segments; nil and
empty PolicyName remain distinct. Group Rank is signed Int32 and explicit zero is
preserved. Tenant grant uses forceSwitchPresent. Grant HTTP acceptance alone does
not establish effective policy or propagation.

Acceptance uses an SDK-owned, unassigned policy with a non-default description and
explicit video setting. It verifies creation read-back, changes only the
description, checks the omitted setting survives, compares all five getters with
PowerShell twice, lists, deletes and independently checks GET404 and absence.
Recovery intent precedes create; the live responses provide permanent unit fixtures.
Teams Administrator is the tested lab role. Grants, effective client behavior,
delegated flows and other clouds remain separately unqualified.

See [qualification](../../../docs/acceptance/mobility-multi-tenant-lab-acceptance.md).
