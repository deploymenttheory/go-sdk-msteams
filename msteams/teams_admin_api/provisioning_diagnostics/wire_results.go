package provisioningdiagnostics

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
