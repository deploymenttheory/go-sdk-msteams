package resourceaccounts

type decodeInstanceResult struct{ Value *ApplicationInstance }

func (r *decodeInstanceResult) UnmarshalJSON(raw []byte) error {
	value, err := decodeInstance(raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *decodeInstanceResult) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }

type optionalResultResult struct{ Value *ApplicationInstance }

func (r *optionalResultResult) UnmarshalJSON(raw []byte) error {
	value, err := optionalResult(raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *optionalResultResult) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }
