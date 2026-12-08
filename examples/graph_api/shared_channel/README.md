# shared_channel

Run from the repository root after configuring [credentials](../../README.md).
Edit the identifiers and typed inputs in each `main.go`.

- [DeleteById](DeleteById/main.go)
- [GetById](GetById/main.go)
- [List](List/main.go)
- [ListAll](ListAll/main.go)
- [ListAllowedMembers](ListAllowedMembers/main.go)
- [ListAllowedMembersAll](ListAllowedMembersAll/main.go)
- [NewAllowedMembersPager](NewAllowedMembersPager/main.go)
- [NewPager](NewPager/main.go)

Native list methods read one page; `ListAll` methods and pagers explicitly traverse pages. Named management workflows compose the documented resource calls. Mutation examples change the selected resources; record existing settings and use owned test resources.
