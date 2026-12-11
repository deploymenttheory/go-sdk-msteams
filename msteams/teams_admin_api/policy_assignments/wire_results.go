package policyassignments

type arrayResult[T any] struct{ Value []*T }

func (r *arrayResult[T]) UnmarshalJSON(raw []byte) error {
	value, err := array[T](raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *arrayResult[T]) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }

type objectResult[T any] struct{ Value *T }

func (r *objectResult[T]) UnmarshalJSON(raw []byte) error {
	value, err := object[T](raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *objectResult[T]) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }
