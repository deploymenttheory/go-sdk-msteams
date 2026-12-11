package shiftsconnections

type decodeOneResult[T any] struct{ Value *T }

func (r *decodeOneResult[T]) UnmarshalJSON(raw []byte) error {
	value, err := decodeOne[T](raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *decodeOneResult[T]) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }
