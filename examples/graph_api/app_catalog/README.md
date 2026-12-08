# app_catalog

Run from the repository root after configuring [credentials](../../README.md).
Edit the identifiers and typed inputs in each `main.go`.

- [Create](Create/main.go)
- [DeleteById](DeleteById/main.go)
- [List](List/main.go)
- [ListAll](ListAll/main.go)
- [NewPager](NewPager/main.go)
- [SubmitVersion](SubmitVersion/main.go)
- [UpdateById](UpdateById/main.go)
- [WithdrawVersion](WithdrawVersion/main.go)

Native list methods read one page; `ListAll` methods and pagers explicitly traverse pages. Named management workflows compose the documented resource calls. Mutation examples change the selected resources; record existing settings and use owned test resources.
