# Policy Assignments examples

Run one program from the repository root with `go run ./examples/teams_admin_api/policy_assignments/<Method>`. Authentication is loaded from the ignored `examples/config.local.json`. Replace the resource identifiers and typed request values with your test resources. Each program calls one SDK method.

OCE examples explicitly specify the target tenant, cloud profile and region. `FindOCEBatchStatus`, `FindOCEBatchDefinition` and `ListOCEBatchStatusesAllRegions` explicitly perform multiple regional reads. A status or receipt is the service response at that moment; callers choose any follow-up reads.

- [GetGroupById](GetGroupById/main.go)
- [ListGroup](ListGroup/main.go)
- [ListGroupsByPolicy](ListGroupsByPolicy/main.go)
- [GetUser](GetUser/main.go)
- [CreateGroup](CreateGroup/main.go)
- [UpdateGroupById](UpdateGroupById/main.go)
- [DeleteGroupById](DeleteGroupById/main.go)
- [GetBatchById](GetBatchById/main.go)
- [ListBatches](ListBatches/main.go)
- [CreateBatch](CreateBatch/main.go)
- [GetOCEGroup](GetOCEGroup/main.go)
- [ListOCEGroup](ListOCEGroup/main.go)
- [ListOCEGroupsByPolicy](ListOCEGroupsByPolicy/main.go)
- [ListOCEGroups](ListOCEGroups/main.go)
- [ListOCEGroupMembers](ListOCEGroupMembers/main.go)
- [ListOCEUserMembership](ListOCEUserMembership/main.go)
- [RefreshOCEGroupUsers](RefreshOCEGroupUsers/main.go)
- [ReprocessOCEGroupAssignment](ReprocessOCEGroupAssignment/main.go)
- [GetOCENgtProvFailoverStatus](GetOCENgtProvFailoverStatus/main.go)
- [MoveOCENgtProvInstance](MoveOCENgtProvInstance/main.go)
- [ReprocessOCEBatch](ReprocessOCEBatch/main.go)
- [GetOCEBatchStatusById](GetOCEBatchStatusById/main.go)
- [FindOCEBatchStatus](FindOCEBatchStatus/main.go)
- [GetOCEBatchDefinitionById](GetOCEBatchDefinitionById/main.go)
- [FindOCEBatchDefinition](FindOCEBatchDefinition/main.go)
- [ListOCEBatchStatuses](ListOCEBatchStatuses/main.go)
- [ListOCEBatchStatusesAllRegions](ListOCEBatchStatusesAllRegions/main.go)
