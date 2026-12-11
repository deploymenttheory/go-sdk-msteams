package resourceaccounts

type requestDecodedDecodeInstances struct{ Value []*ApplicationInstance }

func (r *requestDecodedDecodeInstances) UnmarshalJSON(raw []byte) error {
	value, err := decodeInstances(raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *requestDecodedDecodeInstances) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }

type requestDecodedDecodeResults struct{ Value []*AssociationOperationResult }

func (r *requestDecodedDecodeResults) UnmarshalJSON(raw []byte) error {
	value, err := decodeResults(raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *requestDecodedDecodeResults) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }
