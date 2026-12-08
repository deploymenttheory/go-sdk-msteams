# app_installation

Run from the repository root after configuring [credentials](../../README.md).
Edit the identifiers and typed inputs in each `main.go`.

- [Create](Create/main.go)
- [DeleteByCatalogId](DeleteByCatalogId/main.go)
- [DeleteById](DeleteById/main.go)
- [GetById](GetById/main.go)
- [List](List/main.go)
- [ListAll](ListAll/main.go)
- [NewPager](NewPager/main.go)
- [UpgradeByCatalogId](UpgradeByCatalogId/main.go)
- [UpgradeById](UpgradeById/main.go)

Native list methods read one page; `ListAll` methods and pagers explicitly traverse pages. Named management workflows compose the documented resource calls. Mutation examples change the selected resources; record existing settings and use owned test resources.
