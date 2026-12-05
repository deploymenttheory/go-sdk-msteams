package teamschannelspolicyacc

import (
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

const channelsGrantBarrierKind = "channels-grant-barrier"

func newChannelsGrantBarrier(sdk *msteams.Client, group string, recovery *labkit.GroupAssignmentRecovery) *labkit.GroupGrantBarrier {
	return labkit.NewGroupGrantBarrier(sdk.TeamsAdminAPI.PolicyAssignments, group, "TeamsChannelsPolicy", "group-channels", channelsGrantBarrierKind, recovery)
}
