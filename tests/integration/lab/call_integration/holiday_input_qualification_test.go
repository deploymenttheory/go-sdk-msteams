package callintegration

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	sched "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/schedules"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

// Qualification only: bytes remain private and transient. The header is ignored
// by the documented import contract; its spelling is not a data assertion.
func documentedOwnedHolidayCSV(content []byte, name string) bool {
	reader := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(content), "\ufeff")))
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err != nil || len(header) < 3 || len(header) > 21 {
		return false
	}
	row, err := reader.Read()
	if err != nil || len(row) < 3 || len(row) > 21 || row[0] != name {
		return false
	}
	for _, extra := range row[3:] {
		if extra != "" {
			return false
		}
	}
	for i, want := range []string{"2027-01-01T00:00:00", "2027-01-02T00:00:00"} {
		value, err := time.Parse("2/1/2006 15:04", row[i+1])
		if err != nil || value.Format("2006-01-02T15:04:05") != want {
			return false
		}
	}
	_, err = reader.Read()
	return errors.Is(err, io.EOF)
}

func qualifyOwnedHolidayCSV(t *testing.T, content []byte, name string) {
	t.Helper()
	if len(content) == 0 || len(content) > 64<<10 || !utf8.Valid(content) {
		t.Fatal("holiday input qualification: export is not bounded UTF-8 CSV")
	}
	if !documentedOwnedHolidayCSV(content, name) {
		t.Fatal("holiday input qualification: export does not match documented owned CSV row and dates")
	}
	t.Log("owned holiday export documented CSV input semantics: passed")
}

func qualifyFixedSchedule(t *testing.T, value *sched.Schedule, name, id string) {
	t.Helper()
	if value == nil || value.ID == nil || *value.ID != id || value.Name == nil || *value.Name != name || value.Type == nil || *value.Type != "Fixed" || value.FixedSchedule == nil || value.WeeklyRecurrentSchedule != nil || len(value.FixedSchedule.DateTimeRanges) != 1 {
		t.Fatal("holiday input qualification: owned fixed schedule shape differs")
	}
	rangeValue := value.FixedSchedule.DateTimeRanges[0]
	for i, text := range []string{rangeValue.Start, rangeValue.End} {
		// Match the held import adapter's evidenced reply representations;
		// this does not expand the separate CSV input date contract.
		matched := false
		for _, layout := range []string{"2006-01-02T15:04:05", "02/01/2006 15:04"} {
			date, err := time.Parse(layout, text)
			matched = matched || (err == nil && date.Format("2006-01-02T15:04:05") == []string{"2027-01-01T00:00:00", "2027-01-02T00:00:00"}[i])
		}
		if !matched {
			t.Fatal("holiday input qualification: owned fixed schedule date boundary differs")
		}
	}
}

func qualifyScheduleAssociation(t *testing.T, value *sched.Schedule, expectedAttendant string) {
	t.Helper()
	raw, present := value.RawFields["AssociatedConfigurationIds"]
	if !present {
		t.Fatal("holiday input qualification: association field absent")
	}
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		t.Fatal("holiday input qualification: association field null")
	}
	var ids []string
	if json.Unmarshal(raw, &ids) != nil || ids == nil {
		t.Fatal("holiday input qualification: association field is not an explicit array")
	}
	if value.AssociatedConfigurationIDs == nil || !slices.Equal(value.AssociatedConfigurationIDs, ids) {
		t.Fatal("holiday input qualification: typed association array differs from retained raw field")
	}
	if expectedAttendant != "" {
		if len(ids) != 1 || ids[0] != expectedAttendant {
			t.Fatal("holiday input qualification: linked association is not exactly the owned attendant")
		}
	} else if len(ids) != 0 {
		t.Fatal("holiday input qualification: association array not empty after attendant absence")
	}
}

func qualifyFilteredSchedule(t *testing.T, ctx context.Context, service *sched.Service, name, id string) {
	t.Helper()
	seen := map[string]bool{}
	found := 0
	for page := int32(0); page < 4; page++ {
		values, _, err := service.List(ctx, &sched.ListOptions{First: ptr(int32(2)), Skip: ptr(page * 2), NameFilter: &name, ExcludeContent: ptr(false)})
		if err != nil || values == nil || len(values) > 2 {
			t.Fatal("holiday input qualification: filtered schedule page unavailable or unsupported")
		}
		for _, value := range values {
			if value == nil || value.ID == nil || !labkit.DirectoryID.MatchString(*value.ID) || value.Name == nil || seen[*value.ID] {
				t.Fatal("holiday input qualification: filtered schedule page malformed or repeated")
			}
			seen[*value.ID] = true
			if *value.Name != name {
				t.Fatal("holiday input qualification: exact-name filter returned an unrelated schedule")
			}
			qualifyFixedSchedule(t, value, name, id)
			found++
		}
		if len(values) < 2 {
			if found != 1 {
				t.Fatal("holiday input qualification: filtered list did not resolve exactly one owned schedule")
			}
			// A unique match normally ends on page zero. Exercise a nonzero
			// offset explicitly so an ignored Skip cannot qualify this lookup.
			tail, _, err := service.List(ctx, &sched.ListOptions{First: ptr(int32(2)), Skip: ptr(int32(1)), NameFilter: &name, ExcludeContent: ptr(false)})
			if err != nil || tail == nil || len(tail) != 0 {
				t.Fatal("holiday input qualification: filtered nonzero offset did not return explicit empty results")
			}
			t.Log("owned holiday filtered schedule lookup: passed")
			return
		}
	}
	t.Fatal("holiday input qualification: filtered schedule traversal incomplete at page bound")
}
