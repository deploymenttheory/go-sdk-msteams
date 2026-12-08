package teamsmeetingtemplatepermissionpolicy

func NewHiddenTemplate(id string) *HiddenTemplate { return &HiddenTemplate{ID: new(id)} }

func templateDTO(v []*HiddenTemplate) []map[string]*string {
	out := make([]map[string]*string, len(v))
	for i, x := range v {
		if x != nil {
			out[i] = map[string]*string{"Identity": x.Identity, "Id": x.ID}
		}
	}
	return out
}
