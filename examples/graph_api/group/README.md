# group

Run from the repository root after setting up [credentials](../../README.md).
Edit IDs and typed request values directly in the relevant main.go.
See the [API documentation](../../../msteams/graph_api/group/api_docs.md) for permissions,
query semantics and server restrictions.

| Call | Effect |
| --- | --- |
| [Create](Create/main.go) | Creates a Microsoft 365 group with an explicit owner |
| [GetById](GetById/main.go) | Reads one group |
| [UpdateById](UpdateById/main.go) | Patches the configured description |
| [DeleteById](DeleteById/main.go) | Deletes the group and associated resources |
| [List](List/main.go) | Reads one page |
| [NewPager](NewPager/main.go) | Traverses and prints bounded pages |
| [ListAll](ListAll/main.go) | Collects bounded pages and preserves partial items on failure |

Example: `go run ./examples/graph_api/group/List`

Create uses the existing local Microsoft 365 group request builder and an Entra
owner user ID; creating a group does not create a team. Application creation may
need permission to read referenced owners. Consent and actual server access remain
required; credential loading does not establish authorization.

Use a unique mail nickname and a dedicated test group. Copy the returned group ID
into subsequent examples. Capture the original description, update it, verify with
GetById, and restore it explicitly. Delete only a group you intentionally created
for this exercise: deletion also removes an associated team and group resources.
Verify absence; never blindly repeat an ambiguous mutation.

List returns a single page, not an exhaustive collection. NewPager and ListAll
stop at ten pages / 1,000 items. Output preceding an error is incomplete. Queries
use v1.0 by default; eventual-consistency options are explicit SDK inputs. No live
qualification or automatic cleanup is performed by these examples.
