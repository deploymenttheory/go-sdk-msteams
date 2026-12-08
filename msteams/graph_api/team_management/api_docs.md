# Team management workflows

`sdk.GraphAPI.TeamManagement` preserves explicit PowerShell-style group/team
workflows. Use `Groups` and `Teams` for individual native resource operations.

| Method | Ordered calls |
| --- | --- |
| `GetById` | Read backing group, then team. |
| `UpdateById` | Patch group, patch team settings, then read both resources. |
| `Create` | Resolve owner, create backing group, then teamify it once. |
| `MigrateGroup` | Read the existing group, then teamify it once. |
| `SetArchivedState` | Read group/team, check archive state, then submit archive or unarchive. |
| `ListAll` | Discover matching groups or joined teams, then read each group/team pair. |

Single-resource workflows return `(*ManagedTeam, *resty.Response, error)`.
`ManagedTeam` contains actual `Group` and `Team` resources, including available
partial data when a later request fails. Archive submission returns a minimal
`team.OperationReceipt`, HTTP response, and error. `ListAll` returns the standard
bounded `client.ListResult[ManagedTeam]` and an error, preserving its completed prefix.

These named workflows can perform multiple requests. Native resource creation
and update remain direct. There are no snapshots, stage ledgers, operation handles,
polling loops, automatic cleanup, or convergence waits. A failure after a write
can leave the write applied; callers inspect actual resources or the returned IDs.

Every selected endpoint still requires its own permissions. Identity lookup does
not confer access, and successful submission does not establish synchronization.
Offline request-sequence tests cover partial results and stop-on-error behavior.
See [creation](creation_api_docs.md), [listing](list_api_docs.md), and
[manual examples](../../../examples/graph_api/team_management/README.md).
