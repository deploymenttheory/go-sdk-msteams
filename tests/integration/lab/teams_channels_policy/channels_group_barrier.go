package teamschannelspolicyacc

import (
	"github.com/deploymenttheory/go-sdk-msteams/internal/labkit"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
)

const channelsGrantBarrierKind = "channels-grant-barrier"

func newChannelsGrantBarrier(sdk *msteams.Client, group string, recovery *labkit.GroupAssignmentRecovery) *labkit.GroupGrantBarrier {
	return labkit.NewGroupGrantBarrier(sdk.TeamsAdminAPI.PolicyAssignments, group, "TeamsChannelsPolicy", "group-channels", channelsGrantBarrierKind, recovery)
}
