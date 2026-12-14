package teamsshiftsapppolicyacc

import (
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/labkit"
)

func TestAccShiftsAppPolicyUpdateRestore(t *testing.T) {
	labkit.RunSingletonUpdate(t, shiftsAppSingleton)
}
