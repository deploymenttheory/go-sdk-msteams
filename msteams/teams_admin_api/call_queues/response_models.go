package callqueues

type requestDecodedEnvelope struct{ Value *CallQueue }

func (r *requestDecodedEnvelope) UnmarshalJSON(raw []byte) error {
	value, err := envelope(raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *requestDecodedEnvelope) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }
