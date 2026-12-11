package assignmentmigration

type decodeResult[T any] struct{ Value *T }

func (r *decodeResult[T]) UnmarshalJSON(raw []byte) error {
	value, err := decode[T](raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *decodeResult[T]) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }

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
