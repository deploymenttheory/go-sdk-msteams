package autoattendants

import (
	"strings"

	"resty.dev/v3"
)

type updateByIdResponse struct{ Value *AutoAttendant }

func (decodedWire *updateByIdResponse) UnmarshalResponse(response *resty.Response) (err error) {
	if strings.TrimSpace(string(response.Bytes())) == "" {
		decodedWire.Value = nil
		return nil
	}
	value, err := field[AutoAttendant](response.Bytes(), "AutoAttendant")
	if err != nil {
		decodedWire.Value = nil
		return err
	}
	decodedWire.Value = value
	return nil
}
