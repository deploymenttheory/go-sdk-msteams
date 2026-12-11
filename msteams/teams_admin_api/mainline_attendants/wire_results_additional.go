package mainlineattendants

type decodeListResult[T any] struct {
	Value     []*T
	Argument1 string
}

func (r *decodeListResult[T]) UnmarshalJSON(raw []byte) error {
	value, err := decodeList[T](raw, r.Argument1)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *decodeListResult[T]) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }
