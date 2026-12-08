# team_management

Run from the repository root after configuring [credentials](../../README.md).
Edit the identifiers and typed inputs in each `main.go`.

- [Create](Create/main.go)
- [GetById](GetById/main.go)
- [ListAll](ListAll/main.go)
- [MigrateGroup](MigrateGroup/main.go)
- [SetArchivedState](SetArchivedState/main.go)
- [UpdateById](UpdateById/main.go)

Native list methods read one page; `ListAll` methods and pagers explicitly traverse pages. Named management workflows compose the documented resource calls. Mutation examples change the selected resources; record existing settings and use owned test resources.
