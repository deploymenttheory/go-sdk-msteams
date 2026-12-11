package aiagents

type requestDecodedKnowledgeStrings struct{ Value []*string }

func (r *requestDecodedKnowledgeStrings) UnmarshalJSON(raw []byte) error {
	value, err := knowledgeStrings(raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *requestDecodedKnowledgeStrings) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }
