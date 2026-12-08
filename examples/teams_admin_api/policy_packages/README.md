# Policy Packages examples

Run one program from the repository root with `go run ./examples/teams_admin_api/policy_packages/<Method>`. Authentication is loaded from the ignored `examples/config.local.json`. Replace the resource identifiers and typed request values with your test resources. Each program calls one SDK method.

Use a delegated authentication configuration supported by this service. `UpdateById` sends a complete package policy list; include every policy that should remain. `AssignUsers` and `SubmitBatch` call distinct synchronous and asynchronous routes.

- [List](List/main.go)
- [GetById](GetById/main.go)
- [GetForUser](GetForUser/main.go)
- [RecommendationsForUser](RecommendationsForUser/main.go)
- [Create](Create/main.go)
- [UpdateById](UpdateById/main.go)
- [DeleteById](DeleteById/main.go)
- [AssignGroup](AssignGroup/main.go)
- [AssignUsers](AssignUsers/main.go)
- [SubmitBatch](SubmitBatch/main.go)
