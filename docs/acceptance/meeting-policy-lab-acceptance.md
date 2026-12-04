# Teams meeting policy qualification

Baseline: MicrosoftTeams 8.1.0. Implementation: issue #130.

Pinned assembly SHA256:

- Core: `68dbcb1f2392bc00d7f9f6ab457a6f49ef05dab387f448d39c23f455cf521e49`
- PolicyRP provider: `a5c8bc39cb6f43bd484bd6613549a6d0a2235f8d9b0b53b558828ab0aeb40e51`
- ConfigAPI: `8b7ccef9361ee1ffeaf05b79a2638f6a6b8ace39bba034edc630e0415e95ccb6`

On 2026-11-22, the dedicated lab SPN with Teams Administrator completed Global
read/list and owned policy create/read/update/list/delete under certificate and
client-secret authentication. All 123 getters were compared to the pinned
PowerShell output after create and update. Description-only updates preserved
`AllowIPVideo: false`. Cleanup independently verified GET404 and list absence.
The permanent sanitized response bodies are in the service's `testdata` directory
and are used directly by its unit tests. There is no additional response store.

These tests create only their uniquely named, unassigned policies. They do not
change Global, existing policies, assignments, directory roles or licenses.
The existing SDK SPN permissions suffice; no permission changes were made.

CI selects both acceptance tests and both authentication methods. The CRUD proof
requires create/read-back, update/read-back plus omission, list and deletion
milestones, two pinned comparisons and a resolved cleanup entry for every test.
This is selected-operation proof; issue #130 remains open for full criteria.

Still unqualified: live user/group/tenant grant and clear, assignment propagation,
effective meeting/chat behavior, the remaining bound/null/Force scenarios,
delegated flows, national clouds and flight/licensing differences. Unit tests
validate every source setting name/type and inject failures for native request
contracts; these are separate from live acceptance results.

`TestAccMeetingPolicyGroupAssignment` now provides a routine dedicated-empty-group
scenario, pending tenant execution. It verifies the private tenant/group binding
and an empty assignment baseline, creates two owned policies with Description and
AllowIPVideo=false, then exercises assignment create/read/list, replacement with
the second owned policy, deletion, and the typed native `AssignToGroup` grant at
rank 1. Each configured state and both empty restorations are compared with
pinned PowerShell; six comparisons and three independently cleaned journal
entries are mandatory.

The native grant uses generated ConfigAPI routing, whereas policy creation uses
compiled PolicyRP. HTTP 202 acceptance and a valid empty 204 receipt remain
distinct; persisted state comes from separate typed assignment reads. Shared
bound recovery refuses foreign assignments and blocks policy deletion until the
group assignment is independently absent. Central recovery registers the same
handlers for interrupted runs.

Capture is enabled only for this family's `group-assignment` step and its fixed
`group_meeting_*` assignment labels plus the native grant receipt. The synthetic
protocol/recovery JSON is ordinary offline coverage, not tenant evidence. This
scenario changes no group members, users or Global settings and establishes no
cross-group precedence or effective user/client behavior. Live group qualification
remains outstanding until this exact scenario executes and cleans successfully.
