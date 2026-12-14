package teamsmigrationconfigurationacc

import (
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/labkit"
)

func TestAccMigrationConfigurationUpdateRestore(t *testing.T) {
	labkit.RunSingletonUpdate(t, migrationSingleton)
}
