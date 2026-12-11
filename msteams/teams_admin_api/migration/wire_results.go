package migration

type decodeArrayResult[T any] struct{ Value []*T }

func (r *decodeArrayResult[T]) UnmarshalJSON(raw []byte) error {
	value, err := decodeArray[T](raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *decodeArrayResult[T]) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }

type decodeObjectResult[T any] struct{ Value *T }

func (r *decodeObjectResult[T]) UnmarshalJSON(raw []byte) error {
	value, err := decodeObject[T](raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *decodeObjectResult[T]) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }
