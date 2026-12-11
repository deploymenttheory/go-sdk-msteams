package mainlineattendants

type decodeOneResult[T any] struct {
	Value     *T
	Argument1 string
}

func (r *decodeOneResult[T]) UnmarshalJSON(raw []byte) error {
	value, err := decodeOne[T](raw, r.Argument1)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *decodeOneResult[T]) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }
