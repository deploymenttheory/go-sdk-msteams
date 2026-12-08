# Associated teams

`sdk.GraphAPI.AssociatedTeams` exposes a membership-derived beta Graph view,
including teams associated through shared channels. `ListForUser`/`NewPager`
require an explicit directory UUID. `ListMine`/`NewMinePager` explicitly select
the delegated `/me/teamwork/associatedTeams` route. Application sessions fail
locally before acquiring credentials for a current-user request. Blank explicit
IDs never silently select `/me`.

`ListMine` and `ListForUser` read one HTTP-200 page and expose its next link.
`ListMineAll` and `ListForUserAll` explicitly collect bounded pages. Aggregation
failures retain partial items and the last response. Resources preserve host tenant,
nullable display name and raw future fields. The view does not provide team
lifecycle mutations; use `GraphAPI.Teams` and `GraphAPI.Groups` explicitly.

Current associated-team documentation lists Team.ReadBasic.All and restricts
delegated access to the signed-in user; application access requires an explicit
user. A pinned explicit-user branch is not a promise that delegated requests can
read another user. Cloud availability and authorization require separate lab
qualification. See [unit tests](service_test.go).

Callers supply a directory UUID or explicitly select the current-user method.
Resolve a principal name separately when necessary.
