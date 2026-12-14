package onlinevoicemailpolicyacc

import (
	"github.com/deploymenttheory/go-sdk-msteams/internal/labkit"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
)

const voicemailGrantBarrierKind = "voicemail-grant-barrier"

func newVoicemailGrantBarrier(sdk *msteams.Client, group string, recovery *labkit.GroupAssignmentRecovery) *labkit.GroupGrantBarrier {
	return labkit.NewGroupGrantBarrier(sdk.TeamsAdminAPI.PolicyAssignments, group, "OnlineVoicemailPolicy", "group-voicemail", voicemailGrantBarrierKind, recovery)
}
