# Sip Devices Gateway examples

Run one method from the repository root with `go run ./examples/teams_admin_api/sip_devices_gateway/<Method>`. Authentication comes from the ignored `examples/config.local.json`. Replace the IDs and values in the selected file with your test resources. Each example calls one remote SDK method.

Full replacement updates send the settings shown in the example; include every existing setting you intend to keep.

- [ListBulkSignInRequests](ListBulkSignInRequests/main.go)
- [GetBulkSignInRequestStatus](GetBulkSignInRequestStatus/main.go)
- [CreateBulkSignInRequest](CreateBulkSignInRequest/main.go)
- [CreateDeviceTaggingRequest](CreateDeviceTaggingRequest/main.go)
- [CreateDeviceTransferRequest](CreateDeviceTransferRequest/main.go)
