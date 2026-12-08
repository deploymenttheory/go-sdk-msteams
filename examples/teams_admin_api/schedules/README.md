# Schedules examples

Run one method from the repository root with `go run ./examples/teams_admin_api/schedules/<Method>`. Authentication comes from the ignored `examples/config.local.json`. Replace the IDs and values in the selected file with your test resources. Each example calls one remote SDK method.

Full replacement updates send the settings shown in the example; include every existing setting you intend to keep.

ImportHolidays reads `examples/holidays.csv`; supply a CSV in the service's holiday import format.

- [GetById](GetById/main.go)
- [DeleteById](DeleteById/main.go)
- [List](List/main.go)
- [Create](Create/main.go)
- [UpdateById](UpdateById/main.go)
- [NewDateTimeRange](NewDateTimeRange/main.go)
- [NewTimeRange](NewTimeRange/main.go)
- [ListHolidays](ListHolidays/main.go)
- [GetHolidaysContent](GetHolidaysContent/main.go)
- [ImportHolidays](ImportHolidays/main.go)
