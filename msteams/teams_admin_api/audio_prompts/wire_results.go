package audioprompts

type decodeFileResult struct{ Value *AudioFile }

func (r *decodeFileResult) UnmarshalJSON(raw []byte) error {
	value, err := decodeFile(raw)
	if err != nil {
		return err
	}
	r.Value = value
	return nil
}
func (r *decodeFileResult) UnmarshalEmptyResponse() error { return r.UnmarshalJSON(nil) }
