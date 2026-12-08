# team_member

Run from the repository root after setting up [credentials](../../README.md).
Edit identifiers and typed request values directly in each example's `main.go`.
See the [service API documentation](../../../msteams/graph_api/team_member/api_docs.md)
for permissions and server restrictions.

| Call | SDK method | Effect |
| --- | --- | --- |
| [Create](Create/main.go) | `Create` | Adds a team member |
| [DeleteById](DeleteById/main.go) | `DeleteByID` | Deletes the selected resource |
| [DemoteOwner](DemoteOwner/main.go) | `DemoteOwner` | Changes membership owner role |
| [GetById](GetById/main.go) | `GetByID` | Read only |
| [List](List/main.go) | `List` | Read only |
| [ListAll](ListAll/main.go) | `ListAll` | Read only |
| [NewPager](NewPager/main.go) | `NewPager` | Read only |
| [PromoteOwner](PromoteOwner/main.go) | `PromoteOwner` | Changes membership owner role |
| [UpdateById](UpdateById/main.go) | `UpdateByID` | Changes the selected resource |

Example: `go run ./examples/graph_api/team_member/List`

Create uses an Entra user ID. Get/update/delete/promote/demote use the opaque membership ID returned by List/Create, not that user ID. Use a dedicated test user/team and retain another owner when demoting or removing an owner. Paging is bounded to 10 pages / 1,000 items. Read back changes with GetById. Restore original roles, or remove only the membership you created and verify absence.
