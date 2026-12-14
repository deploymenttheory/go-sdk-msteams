# Policy packages

Use `sdk.TeamsAdminAPI.PolicyPackages`. Methods return the typed server resource
or receipt, the actual Resty response and an error. Mutations send their request
directly. After an empty create, the SDK reads the named package and returns it
as `MessageResult.Package` alongside the original POST response.
Construction performs no I/O. The configured Teams origin and audience remain
fixed; generated forest discovery supplies a cached routing header.

| Method | Native operation |
| --- | --- |
| `List(ctx)` | Read the package collection |
| `GetById(ctx, name)` | Read the package identified by its name |
| `GetForUser(ctx, identity)` | Read a user's assigned package |
| `RecommendationsForUser(ctx, identity)` | Read a user's recommended packages |
| `Create(ctx, request)` | POST a custom package and return its message receipt |
| `UpdateById(ctx, id, request)` | PUT the complete custom package with PackageName set from id |
| `DeleteById(ctx, name)` | DELETE the named custom package |
| `AssignGroup(ctx, request)` | Assign a package to the explicit group |
| `AssignUsers(ctx, request)` | Submit synchronous user assignment |
| `SubmitBatch(ctx, request)` | Submit asynchronous user assignment |

The current service implementation rejects application-mode sessions for the
commercial, GCC, GCC High and DoD profiles before discovery or token acquisition.
Use a supported delegated configuration. This includes restrictions on client
credentials, managed/workload identities and supplied tokens declared as application
mode. Delegated service eligibility still depends on tenant permissions.

`Create` requires a bound nonempty Name and nonnil Policies slice. `UpdateById`
takes the package name from its id argument and uses the same collection PUT
endpoint. Supply every policy that should remain in the package; the SDK does not
merge the list. Explicit empty lists remain `[]`. Name whitespace is preserved in
the request body; identifier path operations retain their separate safety checks.
Nil pointer fields are omitted, while pointers to empty strings remain present.

`PolicyPair` provides typed policy entries. `ParsePolicyList` is an optional local
helper for the PowerShell string-list input format; it splits the first delimiter
and preserves order and duplicates. It performs no network call. The public shell
wrappers require a nonempty string list, whereas the native typed request exposes
the endpoint's explicit empty-list capability.

GroupID must be supplied. Typed policy rankings always serialize Rank, including
zero. A nil Rankings slice becomes an empty list. PackageName nil and empty values
remain distinct; no extra unassignment operation is inferred. UserIDs preserves
order, duplicates and an explicit empty slice; nil is an unbound required input.
User reads and recommendations use the native `user` header.

Create, update and delete return `*MessageResult`; assignments return
`*AssignmentResult`. Empty HTTP 204 deletion responses return nil. ResponseMessage
is service data and does not establish success. Assignment results retain failed
policy creation/assignment, failed users, legacy-user errors and unknown raw fields.
Business failures may accompany an HTTP success. Failed HTTP responses retain
decoded typed operation data where available; discovery replies are not decoded
as business results. Malformed success bodies return a decode error alongside the
actual response. Missing/null operation IDs stay nil.

Read models preserve null/absence, policy dictionaries and future fields.
Marshaling a received model preserves its original object. Diagnostic formatting
redacts identifiers and service messages. Inspect typed results and HTTP metadata
to determine the next application action; receipt of a batch ID does not establish
effective-policy propagation.

The automated lab has no delegated package fixture, so package reads, writes and
effective assignments remain unqualified there. No live requests were made for this
refactor. See [unit tests](service_test.go), the
[lab plan](../../../docs/acceptance/policy-packages-lab-acceptance.md), and
[manual examples](../../../examples/teams_admin_api/policy_packages/README.md).
Each example loads authentication from the ignored `examples/config.local.json`
and invokes one SDK method with typed inputs.
