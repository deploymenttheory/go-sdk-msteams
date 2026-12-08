# Migration examples

Run one method from the repository root with `go run ./examples/teams_admin_api/migration/<Method>`. Authentication comes from the ignored `examples/config.local.json`. Replace the IDs and values in the selected file with your test resources. Each example calls one remote SDK method.

Full replacement updates send the settings shown in the example; include every existing setting you intend to keep.

- [ListMeetingMigrationStatuses](ListMeetingMigrationStatuses/main.go)
- [GetMeetingMigrationStatusSummary](GetMeetingMigrationStatusSummary/main.go)
- [ListMeetingMigrationTransactionHistory](ListMeetingMigrationTransactionHistory/main.go)
- [StartMeetingMigration](StartMeetingMigration/main.go)
- [ListTenantMoveTaskStatuses](ListTenantMoveTaskStatuses/main.go)
- [MoveTenantCrossRegion](MoveTenantCrossRegion/main.go)
- [MoveTenantServiceInstance](MoveTenantServiceInstance/main.go)
- [MoveAVSTenantPartition](MoveAVSTenantPartition/main.go)
