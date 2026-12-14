package teamsmessagingconfigurationacc

import (
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/labkit"
)

func TestAccMessagingConfigurationUpdateRestore(t *testing.T) {
	labkit.RunSingletonUpdate(t, messagingSingleton)
}
