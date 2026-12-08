package teammanagement

import (
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/group"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team"
)

type GroupTemplate string

const (
	OrdinaryGroup  GroupTemplate = ""
	EducationClass GroupTemplate = "EDU_Class"
	EducationPLC   GroupTemplate = "EDU_PLC"
)

// CreateRequest describes the explicit owner-resolution, group-create and
// teamification workflow. Empty Owner selects the current delegated user.
type CreateRequest struct {
	DisplayName    string
	MailNickname   *string
	Description    *string
	Classification *string
	Visibility     *group.Visibility
	Owner          string
	Template       GroupTemplate
	Settings       team.Settings
}
