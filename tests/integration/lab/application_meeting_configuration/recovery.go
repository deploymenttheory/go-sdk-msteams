package applicationmeetingconfigurationacc

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/application_meeting_configuration"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

type applicationMeetingCleanup struct {
	service *resource.Service
	appID   string
}

type applicationMeetingSnapshot struct {
	AppID         string `json:"app_id"`
	EmptyOriginal *bool  `json:"empty_original"`
}

func RecoveryHandlers(sdk *msteams.Client) map[string]lab.Handler {
	info, _ := sdk.SessionInfo()
	return map[string]lab.Handler{"application-meeting-config": applicationMeetingCleanup{sdk.TeamsAdminAPI.ApplicationMeetingConfigurations, info.IdentityID}}
}

func applicationMeetingIDs(v *resource.Configuration) ([]string, error) {
	if v == nil || v.Identity != "Global" {
		return nil, lab.ErrUnresolved
	}
	raw := bytes.TrimSpace(v.RawFields["AllowRemoveParticipantAppIds"])
	var ids []string
	if len(raw) == 0 || raw[0] != '[' || json.Unmarshal(raw, &ids) != nil || ids == nil {
		return nil, lab.ErrUnresolved
	}
	return ids, nil
}

func (applicationMeetingCleanup) Resolve(context.Context, lab.Entry) (string, error) {
	return "", lab.ErrUnresolved
}
func (applicationMeetingCleanup) Delete(context.Context, lab.Entry) error { return lab.ErrUnresolved }

func (h applicationMeetingCleanup) Restore(ctx context.Context, entry lab.Entry) error {
	var original applicationMeetingSnapshot
	d := json.NewDecoder(bytes.NewReader(entry.Snapshot))
	d.DisallowUnknownFields()
	if entry.ResourceID != "Global" || d.Decode(&original) != nil || d.Decode(new(any)) != io.EOF || original.EmptyOriginal == nil || !*original.EmptyOriginal || !labkit.DirectoryID.MatchString(h.appID) || !strings.EqualFold(original.AppID, h.appID) {
		return lab.ErrUnresolved
	}
	current, _, err := h.service.GetById(ctx, "Global")
	if err != nil {
		return err
	}
	ids, err := applicationMeetingIDs(current)
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	// Never clear another application's permission or a concurrently edited list.
	if len(ids) != 1 || !strings.EqualFold(ids[0], h.appID) {
		return lab.ErrUnresolved
	}
	if _, err := h.service.UpdateById(ctx, "Global", resource.UpdateRequest{AppIDs: policy.Strings()}); err != nil {
		return err
	}
	return labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
		v, _, err := h.service.GetById(ctx, "Global")
		if err != nil {
			return false, err
		}
		ids, err := applicationMeetingIDs(v)
		return err == nil && len(ids) == 0, err
	})
}
