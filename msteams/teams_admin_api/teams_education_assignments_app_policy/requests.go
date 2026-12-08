package teamseducationassignmentsapppolicy

import (
	"encoding/json"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

// Settings preserves omitted/null/empty strings. Only the URL has a local
// source model constraint; enabled-type strings remain opaque.
type Settings struct {
	ParentDigestEnabledType policy.Field[string] `json:"ParentDigestEnabledType,omitzero"`
	MakeCodeEnabledType     policy.Field[string] `json:"MakeCodeEnabledType,omitzero"`
	TurnItInEnabledType     policy.Field[string] `json:"TurnItInEnabledType,omitzero"`
	TurnItInAPIURL          policy.Field[string] `json:"TurnItInApiUrl,omitzero"`
	TurnItInAPIKey          policy.Field[string] `json:"TurnItInApiKey,omitzero"`
}

type UpdateRequest struct {
	Settings
	policy.Controls
}

func fields(input Settings) (map[string]json.RawMessage, error) {
	if value, bound := input.TurnItInAPIURL.Value(); bound && !validAPIURL(value) {
		return nil, ErrInput
	}
	return policyrp.Fields(input)
}
func (Settings) String() string     { return "education assignments settings (redacted)" }
func (p Settings) GoString() string { return p.String() }
