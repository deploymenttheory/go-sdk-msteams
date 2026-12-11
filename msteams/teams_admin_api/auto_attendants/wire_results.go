package autoattendants

type fieldResult[T any] struct {
	Value     *T
	Argument1 string
}

func (r *fieldResult[T]) UnmarshalJSON(raw []byte) error {
	value, err := field[T](raw, r.Argument1)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *fieldResult[T]) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }
