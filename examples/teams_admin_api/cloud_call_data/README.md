# Cloud Call Data examples

Run one method from the repository root with `go run ./examples/teams_admin_api/cloud_call_data/<Method>`. Authentication comes from the ignored `examples/config.local.json`. Replace the IDs and values in the selected file with your test resources. Each example calls one remote SDK method.

Full replacement updates send the settings shown in the example; include every existing setting you intend to keep.

Both methods return the native connection array. These examples print only the count and HTTP status because connections can contain credentials.

- [List](List/main.go)
- [Create](Create/main.go)
