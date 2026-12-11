package migration

import (
	"bytes"
	"net/http"

	"resty.dev/v3"
)

type startMeetingMigrationResponse struct {
	Value *MeetingMigrationEnqueueResult
}

func (decodedWire *startMeetingMigrationResponse) UnmarshalResponse(response *resty.Response) (err error) {
	if response.StatusCode() == http.StatusNoContent || len(bytes.TrimSpace(response.Bytes())) == 0 {
		decodedWire.Value = nil
		return nil
	}
	value, err := decodeObject[MeetingMigrationEnqueueResult](response.Bytes())
	if err != nil {
		decodedWire.Value = nil
		return err
	}
	decodedWire.Value = value
	return nil
}
