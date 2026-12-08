# unified_apps

Run from the repository root after configuring [credentials](../../README.md).
Edit the identifiers and typed inputs in each `main.go`.

- [GetById](GetById/main.go)
- [GetCustomPendingById](GetCustomPendingById/main.go)
- [GetTenantSettings](GetTenantSettings/main.go)
- [List](List/main.go)
- [ListCustomPending](ListCustomPending/main.go)
- [ReviewCustomPending](ReviewCustomPending/main.go)
- [ReviewCustomPendingById](ReviewCustomPendingById/main.go)
- [UpdateById](UpdateById/main.go)
- [UpdateTenantSettings](UpdateTenantSettings/main.go)

Native list methods read one page; `ListAll` methods and pagers explicitly traverse pages. Named management workflows compose the documented resource calls. Mutation examples change the selected resources; record existing settings and use owned test resources.
