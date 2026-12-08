# shared_channel_management

Run from the repository root after configuring [credentials](../../README.md).
Edit the identifiers and typed inputs in each `main.go`.

- [ListAllowedUsers](ListAllowedUsers/main.go)
- [ListAssociatedTeams](ListAssociatedTeams/main.go)
- [ListSharedWithTeams](ListSharedWithTeams/main.go)
- [UnshareWithTeam](UnshareWithTeam/main.go)

Native list methods read one page; `ListAll` methods and pagers explicitly traverse pages. Named management workflows compose the documented resource calls. Mutation examples change the selected resources; record existing settings and use owned test resources.
