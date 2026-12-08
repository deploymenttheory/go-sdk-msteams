# Teams app permission policies

`Client.TeamsAdminAPI.TeamsAppPermissionPolicies` exposes the compiled TeamsAppPermissionPolicy
resource and scoped assignments.

| Method | Request |
| --- | --- |
| `GetById` | GET one configuration identity |
| `List` | GET the collection, ordering Global first |
| `ListFiltered` | GET the collection and apply Identity/Tag wildcard filtering |
| `Create` | POST the supplied settings |
| `UpdateById` | PATCH selected settings and complete replacement lists |
| `DeleteById` | DELETE the selected policy |
| `Assign` | Send one assignment to the explicitly selected scope |
| `AssignUser` | PATCH a user assignment |
| `AssignGroup` | POST a group assignment |
| `AssignTenantDefault` | PATCH the tenant default |

`CreateRequest` and `UpdateRequest` contain `Settings` and `policy.Controls`.
Every mutation sends one request using the caller's identity. The SDK performs
no preparation GET, list merge, read-back, polling, rollback or mutation replay.
Methods return the API's `*Policy`, `*resty.Response` and error. An empty response
has a nil policy; an HTTP or decoding error retains the HTTP response when one
was received. Read-back is a separate caller-selected `GetById` call.

`Settings` uses `policy.Field`: an unset field is omitted, `policy.Set` sends its
value, and `policy.Null` sends scalar null. Empty strings and false remain explicit.
Update requires at least one setting; Force alone is invalid. Create permits empty
settings. CRUD Force uses the compiled `True`/`False` string body convention.

Each selected list replaces that entire list. A selected nil or empty slice sends
`[]`; an explicit null list is rejected because the compiled DTO emits arrays.
Omit a list to preserve its server value. Order, duplicates and null elements are
retained. There are no local add/remove/change list modifiers.

The scalar fields are Description, DefaultCatalogAppsType, GlobalCatalogAppsType
and PrivateCatalogAppsType. Catalog modes remain open strings, including future,
empty and null values. DefaultCatalogApps, GlobalCatalogApps and PrivateCatalogApps
each accept `policy.Field[[]*CatalogApp]`. `NewCatalogApp` constructs an entry from
its Id without credentials or HTTP. App IDs need not be GUIDs.

Catalog entries retain Identity and Id. Missing Id is distinct from an explicit
null Id setter, which rejects response decoding, including earlier invalid duplicate
properties. No description length or catalog-membership restriction is invented.

Read-only collection decoding ignores null properties and appends repeated arrays
in wire order. `RawJSON` retains the original response, including duplicate and
unknown fields; `RawFields` exposes the last occurrence of each exact key. Response
models marshal their received representation. Mutation requests project only known
DTO fields, so response-only fields are not replayed into writes.

Assign requires exactly one user, group or tenant scope. Null and empty PolicyName
have distinct wire values. Group rank is int32 without an inferred backend range;
tenant assignment has a Boolean Force flag. Assignments return the direct response,
including nil policy for an empty acknowledgement. Configured assignments and
effective propagation require separate observation.

Requests use the selected Teams audience/origin and compiled policy headers.
List consumes a bare array. ListFiltered rejects empty patterns and treats whitespace
literally. Ordinary model formatting is redacted; raw responses remain caller-owned.
Synthetic routing tests do not establish tenant roles, feature or cloud availability.

See [manual examples](../../../examples/teams_admin_api/teams_app_permission_policy/README.md),
[unit tests](service_test.go), and the [lab plan](../../../docs/acceptance/teams-app-permission-policy-lab-acceptance.md).

The recorded tenant runs below predate this refactor; the refactored request sequence
is verified offline against their retained responses. No new live run is claimed.

### Executed owned policy CRUD

`TestAccAppPermissionPolicyCRUD` passed with certificate and client-secret authentication.
Each workflow creates an owned unassigned policy, verifies non-default read-back,
updates Description sparsely, checks list presence and independently verifies
selected HTTP404 and list absence after deletion. Two pinned public MicrosoftTeams
8.1.0 reads match the complete known scalar/collection getter projection.
Description changes while the explicitly created `DefaultCatalogAppsType=AllowedAppList`
remains unchanged.

Actual HTTP201/204, created/updated, owned-list and deleted404 responses supply
`TestUnitOwnedCRUDUsesAcceptanceResponses`. It checks exact POST/PATCH/DELETE requests, separate caller-selected reads,
typed settings, complete raw responses and preservation of omitted app collections. CI requires all CRUD assertions, both pinned
comparisons and one cleaned journal entry. Global, policy assignments, installed
apps, collection replacement variants and effective user behavior remain separate tests.
