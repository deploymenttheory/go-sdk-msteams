package teamsfirstpartymeetingtemplateconfiguration

// NewTemplate is a pure local constructor matching the pinned name constructor:
// it sets Name and an empty option list. Go strings cannot express a null name.
func NewTemplate(name string) *Template {
	return &Template{Name: new(name), TeamsMeetingOptions: []*Option{}}
}

// NewOption is a pure local constructor for a named template option.
func NewOption(name string) *Option { return &Option{Name: new(name)} }

// The compiled serializer writes every typed template and option property once
// the template list is bound; unknown response fields are not retained in writes.
type optionDTO struct {
	Identity *string `json:"Identity"`
	IsLocked *bool   `json:"IsLocked"`
	IsHidden *bool   `json:"IsHidden"`
	Value    *string `json:"Value"`
	Name     *string `json:"Name"`
}
type templateDTO struct {
	Identity            *string      `json:"Identity"`
	TeamsMeetingOptions []*optionDTO `json:"TeamsMeetingOptions"`
	Description         *string      `json:"Description"`
	Name                *string      `json:"Name"`
	Category            *string      `json:"Category"`
}

func templatesDTO(v []*Template) []*templateDTO {
	out := make([]*templateDTO, len(v))
	for i, x := range v {
		if x == nil {
			continue
		}
		options := make([]*optionDTO, len(x.TeamsMeetingOptions))
		for j, o := range x.TeamsMeetingOptions {
			if o != nil {
				options[j] = &optionDTO{Identity: o.Identity, IsLocked: o.IsLocked, IsHidden: o.IsHidden, Value: o.Value, Name: o.Name}
			}
		}
		out[i] = &templateDTO{Identity: x.Identity, TeamsMeetingOptions: options, Description: x.Description, Name: x.Name, Category: x.Category}
	}
	return out
}
