package schedules

type decodeScheduleResult struct{ Value *Schedule }

func (r *decodeScheduleResult) UnmarshalJSON(raw []byte) error {
	value, err := decodeSchedule(raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *decodeScheduleResult) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }
