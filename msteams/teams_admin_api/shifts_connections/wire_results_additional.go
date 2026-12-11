package shiftsconnections

type decodeEnvelopeResult[T any] struct {
	Value     []*T
	Argument1 string
}

func (r *decodeEnvelopeResult[T]) UnmarshalJSON(raw []byte) error {
	value, err := decodeEnvelope[T](raw, r.Argument1)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *decodeEnvelopeResult[T]) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }

type decodeListResult[T any] struct{ Value []*T }

func (r *decodeListResult[T]) UnmarshalJSON(raw []byte) error {
	value, err := decodeList[T](raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *decodeListResult[T]) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }
