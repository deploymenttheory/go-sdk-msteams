# team

Run from the repository root after setting up [credentials](../../README.md).
Edit IDs, paths and typed request values directly in each main.go.
See the [API documentation](../../../msteams/graph_api/team/api_docs.md) for exact
permissions, operation contracts and server restrictions.

| Call | Effect |
| --- | --- |
| [Create](Create/main.go) | Submits asynchronous native team creation |
| [GetById](GetById/main.go) | Reads a native team resource |
| [UpdateById](UpdateById/main.go) | Patches the configured team setting |
| [DeleteById](DeleteById/main.go) | Deletes the backing group, team and associated resources |
| [CreateFromGroup](CreateFromGroup/main.go) | Adds a team to an existing owned group |
| [List](List/main.go) | Reads one native team page |
| [ListAll](ListAll/main.go) | Collects bounded native team pages |
| [NewPager](NewPager/main.go) | Traverses and prints bounded native team pages |
| [ListJoined](ListJoined/main.go) | Reads one page of a user's direct joined teams |
| [ListJoinedAll](ListJoinedAll/main.go) | Collects a user's direct joined-team pages |
| [NewJoinedPager](NewJoinedPager/main.go) | Traverses and prints direct joined-team pages |
| [Archive](Archive/main.go) | Submits asynchronous archive |
| [Unarchive](Unarchive/main.go) | Submits asynchronous unarchive |
| [GetOperationById](GetOperationById/main.go) | Reads the actual operation resource once |
| [UploadPicture](UploadPicture/main.go) | Uploads an original JPEG to the group photo route |

Example: `go run ./examples/graph_api/team/List`

Create supplies an explicit initial owner because application authentication requires
an initial user. Team, group and user selectors are Entra directory UUIDs, not
conversation-membership IDs. CreateFromGroup requires an existing eligible owned
group; it does not create or delete that group. A returned team does not prove
background SharePoint provisioning is complete.

Create, Archive and Unarchive print a receipt containing team ID, operation ID
and location. Copy the IDs into GetOperationById to read the server's status.
Leave more than 30 seconds between checks. A timeout does not cancel the remote
operation; keep the receipt for later reads. After successful completion, read
GetById to verify the team and its archive state. The Archive example omits the SharePoint option because supplying
that option requires delegated authentication, including when its value is false.

Use a dedicated test team. Capture original settings before UpdateById, read them
back and restore them explicitly. Archive/unarchive only the intended fixture and
restore its original state. DeleteById removes the backing Microsoft 365 group
and its associated resources; do not use it to clean up a pre-existing group.

List/ListJoined print one page and its next link. ListAll/ListJoinedAll collect
at most ten pages / 1,000 items. Pager commands traverse the same bounds and
print each successful page; an error means output is partial.
List projections contain basic properties, so omitted settings do not mean defaults.

UploadPicture uses a caller-selected JPEG of at most four MB. The SDK takes ownership
of the open file and closes it on success or failure; the example does not close
it a second time. A failed upload can leave partial state. Verify the photo and
restore the previous one manually if needed.

Permissions differ by operation: see the API documentation for Team.Create,
Team.ReadBasic.All, settings/archive grants, backing-group grants and photo grants.
These examples neither obtain consent nor grant permissions. No live calls or
automatic cleanup are part of offline compilation.
