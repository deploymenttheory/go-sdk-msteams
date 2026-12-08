# channel

Run from the repository root after setting up [credentials](../../README.md).
Edit identifiers and typed inputs directly in each `main.go`.
See the [API documentation](../../../msteams/graph_api/channel/api_docs.md) for permissions and server restrictions.

| Call | Effect |
| --- | --- |
| [Create](Create/main.go) | Submits one channel creation |
| [GetById](GetById/main.go) | Reads one channel |
| [UpdateById](UpdateById/main.go) | Patches display name or description |
| [DeleteById](DeleteById/main.go) | Deletes the selected channel |
| [List](List/main.go) | Reads one selected collection page |
| [ListAll](ListAll/main.go) | Collects bounded pages of the selected collection |
| [NewPager](NewPager/main.go) | Traverses bounded pages explicitly |
| [ListIncoming](ListIncoming/main.go) | Reads one incoming-channel page |
| [ListIncomingAll](ListIncomingAll/main.go) | Collects bounded incoming-channel pages |

Example: `go run ./examples/graph_api/channel/List`

Create returns the actual channel for standard/private creation. For private or
shared creation, set `MembershipType` and supply an explicit `OwnerUserID` when
required. Shared creation returns a receipt; copy its IDs into
[team_operation/GetById](../team_operation/GetById/main.go) to read progress.
Leave more than 30 seconds between checks. Keep the receipt after a timeout;
submitting Create again would submit another mutation.

Channel IDs are opaque. Select IDs with List, then use them explicitly for reads
and mutations. `ListOptions.Collection` chooses hosted, all or incoming channels.
List/ListIncoming return one page and its next link. The aggregate and pager
examples cap traversal at 10 pages / 1,000 items; output on error is partial.

Use dedicated test channels. Record original values before UpdateById, read back
changes explicitly, and restore them afterwards. Delete only channels you created
and verify absence. The examples perform no automatic cleanup.
