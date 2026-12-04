package callintegration

import (
	"context"
	"encoding/csv"
	"errors"
	"io"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	aa "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/auto_attendants"
	sched "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/schedules"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

const (
	importScheduleKind = "import-holiday-schedule"
	importStart        = "2028-12-24T09:00:00"
	importEnd          = "2028-12-27T00:00:00"
)

var importedScheduleName = regexp.MustCompile(`^(msteams-sdk-[a-z2-7]{26,64})-import-fixed$`)

// HolidayImportRecoveryHandlers adds only the implicitly created schedule.
// The AA entry depends on this entry: recovery must delete the AA first.
func HolidayImportRecoveryHandlers(sdk *msteams.Client) map[string]lab.Handler {
	return map[string]lab.Handler{importScheduleKind: holidayImportCleanup{sdk.TeamsAdminAPI.AutoAttendants, sdk.TeamsAdminAPI.Schedules}}
}

type holidayImportCleanup struct {
	attendants *aa.Service
	schedules  *sched.Service
}

func importAttendantName(name string) string {
	parts := importedScheduleName.FindStringSubmatch(name)
	if len(parts) != 2 {
		return ""
	}
	return parts[1] + "-attendant"
}

// completeScheduleMatch traverses a bounded filtered list to exhaustion. A
// full final page, duplicate ID, malformed response or duplicate exact name is
// uncertainty, never evidence of absence or a unique resource.
func (h holidayImportCleanup) completeScheduleMatch(ctx context.Context, name string) (*sched.Schedule, error) {
	if h.schedules == nil || importAttendantName(name) == "" {
		return nil, lab.ErrUnresolved
	}
	seen := map[string]bool{}
	var found *sched.Schedule
	for page := int32(0); page < 4; page++ {
		values, _, err := h.schedules.List(ctx, &sched.ListOptions{First: new(int32(2)), Skip: new(page * 2), NameFilter: &name, ExcludeContent: new(false)})
		if err != nil {
			return nil, err
		}
		if values == nil || len(values) > 2 {
			return nil, lab.ErrUnresolved
		}
		for _, value := range values {
			if value == nil || value.ID == nil || !labkit.DirectoryID.MatchString(*value.ID) || value.Name == nil || seen[*value.ID] {
				return nil, lab.ErrUnresolved
			}
			seen[*value.ID] = true
			if *value.Name == name {
				if found != nil {
					return nil, lab.ErrUnresolved
				}
				found = value
			}
		}
		if len(values) < 2 {
			return found, nil
		}
	}
	return nil, lab.ErrUnresolved
}

func (h holidayImportCleanup) attendantAbsent(ctx context.Context, name string) (bool, error) {
	attendant := importAttendantName(name)
	if h.attendants == nil || attendant == "" {
		return false, lab.ErrUnresolved
	}
	seen := map[string]bool{}
	for page := int32(0); page < 4; page++ {
		values, _, err := h.attendants.List(ctx, &aa.ListOptions{First: new(int32(2)), Skip: new(page * 2), NameFilter: &attendant, ExcludeContent: new(true)})
		if err != nil {
			return false, err
		}
		if values == nil || len(values) > 2 {
			return false, lab.ErrUnresolved
		}
		for _, value := range values {
			if value == nil || value.ID == nil || !labkit.DirectoryID.MatchString(*value.ID) || value.Name == nil || seen[*value.ID] {
				return false, lab.ErrUnresolved
			}
			seen[*value.ID] = true
			if *value.Name == attendant {
				return false, nil
			}
		}
		if len(values) < 2 {
			return true, nil
		}
	}
	return false, lab.ErrUnresolved
}

func importedRange(ranges []sched.DateTimeRange) bool {
	if len(ranges) != 1 {
		return false
	}
	// Fixed schedule replies use ISO; the already-qualified holiday
	// visualization uses invariant day-first text. Compare exact boundaries,
	// without transferring either reply representation to the CSV request.
	for i, value := range []string{ranges[0].Start, ranges[0].End} {
		want := []string{importStart, importEnd}[i]
		matched := false
		for _, layout := range []string{"2006-01-02T15:04:05", "02/01/2006 15:04"} {
			date, err := time.Parse(layout, value)
			matched = matched || (err == nil && date.Format("2006-01-02T15:04:05") == want)
		}
		if !matched {
			return false
		}
	}
	return true
}

func ownedImportedSchedule(value *sched.Schedule, name string) bool {
	return importAttendantName(name) != "" && value != nil && value.Name != nil && *value.Name == name && value.ID != nil && labkit.DirectoryID.MatchString(*value.ID) && value.Type != nil && *value.Type == "Fixed" && value.FixedSchedule != nil && importedRange(value.FixedSchedule.DateTimeRanges) && value.WeeklyRecurrentSchedule == nil
}

func (h holidayImportCleanup) Resolve(ctx context.Context, entry lab.Entry) (string, error) {
	absent, err := h.attendantAbsent(ctx, entry.Fixture)
	if err != nil || !absent {
		return "", errors.Join(err, lab.ErrUnresolved)
	}
	value, err := h.completeScheduleMatch(ctx, entry.Fixture)
	if err != nil {
		return "", err
	}
	// No match cannot reconcile an ambiguous import. Retain its journal.
	if !ownedImportedSchedule(value, entry.Fixture) {
		return "", lab.ErrUnresolved
	}
	return *value.ID, nil
}

func (h holidayImportCleanup) Delete(ctx context.Context, entry lab.Entry) error {
	if !labkit.DirectoryID.MatchString(entry.ResourceID) {
		return lab.ErrUnresolved
	}
	absent, err := h.attendantAbsent(ctx, entry.Fixture)
	if err != nil || !absent {
		return errors.Join(err, lab.ErrUnresolved)
	}
	value, _, err := h.schedules.GetByID(ctx, entry.ResourceID)
	if !labkit.IsHTTP(err, 404) {
		if err != nil {
			return err
		}
		if !ownedImportedSchedule(value, entry.Fixture) || *value.ID != entry.ResourceID || value.AssociatedConfigurationIDs == nil || len(value.AssociatedConfigurationIDs) != 0 {
			return lab.ErrUnresolved
		}
		if _, err := h.schedules.DeleteByID(ctx, entry.ResourceID); err != nil && !labkit.IsHTTP(err, 404) {
			return err
		}
	}
	return labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
		_, _, err := h.schedules.GetByID(ctx, entry.ResourceID)
		if !labkit.IsHTTP(err, 404) {
			return false, err
		}
		remaining, err := h.completeScheduleMatch(ctx, entry.Fixture)
		return remaining == nil && err == nil, err
	})
}

func (holidayImportCleanup) Restore(context.Context, lab.Entry) error { return lab.ErrUnresolved }

func importSucceeded(result *sched.HolidayImportResult, name string) bool {
	if result == nil || len(result.Statuses) != 1 || result.Statuses[0] == nil {
		return false
	}
	status := result.Statuses[0]
	return status.Name != nil && *status.Name == name && status.Succeeded != nil && *status.Succeeded && (status.FailureReason == nil || *status.FailureReason == "") && importedRange(status.DateTimeRanges)
}

// The primary Import/Export docs specify a header and d/m/yyyy H:mm ranges
// via New-CsOnlineDateTimeRange. Do not substitute ISO draft input here.
func holidayCSV(name string) []byte {
	return []byte("HolidayName,StartDateTime1,EndDateTime1\r\n" + name + ",24/12/2028 09:00,27/12/2028 00:00\r\n")
}

func exportedHolidayMatches(content []byte, name string) bool {
	if len(content) > 64<<10 || !utf8.Valid(content) {
		return false
	}
	reader := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(content), "\ufeff")))
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	// The primary import/export contract ignores the header record. Its text
	// is not a data value and need not match our illustrative input header.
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
	for i, want := range []string{importStart, importEnd} {
		value, err := time.Parse("2/1/2006 15:04", row[i+1])
		if err != nil || value.Format("2006-01-02T15:04:05") != want {
			return false
		}
	}
	_, err = reader.Read()
	return errors.Is(err, io.EOF)
}
