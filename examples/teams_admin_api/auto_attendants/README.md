# Auto Attendants examples

Run one method from the repository root with `go run ./examples/teams_admin_api/auto_attendants/<Method>`. Authentication comes from the ignored `examples/config.local.json`. Replace the IDs and values in the selected file with your test resources. Each example calls one remote SDK method.

Full replacement updates send the settings shown in the example; include every existing setting you intend to keep.

- [GetById](GetById/main.go)
- [DeleteById](DeleteById/main.go)
- [List](List/main.go)
- [ListAll](ListAll/main.go)
- [Create](Create/main.go)
- [UpdateById](UpdateById/main.go)
- [GetStatusById](GetStatusById/main.go)
- [RefreshById](RefreshById/main.go)
- [GetTenantInformation](GetTenantInformation/main.go)
- [ListSupportedLanguages](ListSupportedLanguages/main.go)
- [ListSupportedTimeZones](ListSupportedTimeZones/main.go)
- [GetSupportedLanguageById](GetSupportedLanguageById/main.go)
- [GetSupportedTimeZoneById](GetSupportedTimeZoneById/main.go)
- [DraftPrompt](DraftPrompt/main.go)
- [DraftMenuOption](DraftMenuOption/main.go)
- [DraftMenu](DraftMenu/main.go)
- [DraftCallFlow](DraftCallFlow/main.go)
- [DraftCallableEntity](DraftCallableEntity/main.go)
- [DraftGroupDialScope](DraftGroupDialScope/main.go)
- [DraftCallHandlingAssociation](DraftCallHandlingAssociation/main.go)
