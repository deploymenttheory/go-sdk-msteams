package aiagents

import (
	"encoding/json"
)

type decodeAgentResult struct{ Value *Agent }

func (r *decodeAgentResult) UnmarshalJSON(raw []byte) error {
	value, err := decodeAgent(raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *decodeAgentResult) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }

type generatedNodeResult struct{ Value map[string]json.RawMessage }

func (r *generatedNodeResult) UnmarshalJSON(raw []byte) error {
	value, err := generatedNode(raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *generatedNodeResult) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }
