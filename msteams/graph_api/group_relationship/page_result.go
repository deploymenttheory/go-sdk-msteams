package grouprelationship

import "encoding/json"

// UnmarshalJSON owns the page envelope and raw model snapshot.
func (p *ListPage) UnmarshalJSON(raw []byte) error {
	content, err := decodePage(raw)
	if err != nil {
		return err
	}
	p.Items, p.NextLink = content.Items, content.Next
	return json.Unmarshal(raw, &p.RawFields)
}
