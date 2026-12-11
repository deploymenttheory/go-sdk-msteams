package cloudcalldata

type requestDecodedDecodeConnections struct{ Value []*Connection }

func (r *requestDecodedDecodeConnections) UnmarshalJSON(raw []byte) error {
	value, err := decodeConnections(raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *requestDecodedDecodeConnections) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }
