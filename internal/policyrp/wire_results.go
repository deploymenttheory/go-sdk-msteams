package policyrp

type DecodeResult[T any] struct{ Value *T }

func (r *DecodeResult[T]) UnmarshalJSON(raw []byte) error {
	value, err := Decode[T](raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *DecodeResult[T]) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }
