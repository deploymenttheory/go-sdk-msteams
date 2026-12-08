# Assignment Migration examples

Run one method from the repository root with `go run ./examples/teams_admin_api/assignment_migration/<Method>`. Authentication comes from the ignored `examples/config.local.json`. Replace the IDs and values in the selected file with your test resources. Each example calls one remote SDK method.

Full replacement updates send the settings shown in the example; include every existing setting you intend to keep.

- [List](List/main.go)
- [GetById](GetById/main.go)
- [RecommendationsByPolicyType](RecommendationsByPolicyType/main.go)
- [RecommendationsByPolicyName](RecommendationsByPolicyName/main.go)
- [GetConflicts](GetConflicts/main.go)
- [Create](Create/main.go)
- [ClearDirectAssignments](ClearDirectAssignments/main.go)
