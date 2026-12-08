package graphacc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/group"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team"
	teamoperation "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team_operation"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
	"github.com/go-resty/resty/v2"
)

const lifecycleFixtureKind = "team-lifecycle"

var lifecycleDirectoryID = regexp.MustCompile(`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$`)

var lifecycleFixtureName = regexp.MustCompile(`^msteams-sdk-[a-z2-7]{26,64}-(team|native-team|migration)$`)

type lifecycleOwner struct {
	Tenant string `json:"tenant_id"`
	UserID string `json:"owner_user_id"`
}

func loadLifecycleOwner(file, binding string) (lifecycleOwner, error) {
	var value lifecycleOwner
	raw, err := labkit.PrivateFile(file)
	if err != nil {
		return value, lab.ErrConfig
	}
	defer clear(raw)
	tenant, _, ok := strings.Cut(binding, "|")
	if json.Unmarshal(raw, &value) != nil || !ok || !strings.EqualFold(value.Tenant, tenant) || !lifecycleDirectoryID.MatchString(value.UserID) {
		return lifecycleOwner{}, lab.ErrConfig
	}
	return value, nil
}

// Recovery only deletes a positively identified run-owned team and its matching
// Unified backing group. Failed/incomplete creation can require manual recovery.
type lifecycleCleanup struct{ sdk *msteams.Client }

func (h lifecycleCleanup) Resolve(ctx context.Context, entry lab.Entry) (string, error) {
	if !lifecycleFixtureName.MatchString(entry.Fixture) {
		return "", lab.ErrUnresolved
	}
	listed, err := h.sdk.GraphAPI.Groups.ListAll(ctx, group.ListOptions{
		Filter: "displayName eq '" + entry.Fixture + "'", Select: []string{"id", "displayName", "mailNickname"}}, client.PagingOptions{MaxPages: 16})
	if err != nil {
		return "", err
	}
	id := ""
	for _, value := range listed.Items {
		if value.DisplayName == nil || *value.DisplayName != entry.Fixture || !lifecycleDirectoryID.MatchString(value.ID) {
			return "", lab.ErrUnresolved
		}
		// Native POST /teams assigns its own backing-group alias.
		if !strings.HasSuffix(entry.Fixture, "-native-team") && (value.MailNickname == nil || *value.MailNickname != entry.Fixture) {
			return "", lab.ErrUnresolved
		}
		if id != "" && !strings.EqualFold(id, value.ID) {
			return "", lab.ErrUnresolved
		}
		id = value.ID
	}
	if id == "" {
		return "", lab.ErrUnresolved
	}
	return id, nil
}

func (h lifecycleCleanup) Delete(ctx context.Context, entry lab.Entry) error {
	if !lifecycleFixtureName.MatchString(entry.Fixture) || !lifecycleDirectoryID.MatchString(entry.ResourceID) {
		return lab.ErrUnresolved
	}
	backing, _, err := h.sdk.GraphAPI.Groups.GetByID(ctx, entry.ResourceID, group.ReadOptions{})
	if labkit.IsHTTP(err, http.StatusNotFound) {
		// A prior delete may have completed before the journal was persisted.
		// Confirm both resources independently; a single missing read is not enough.
		return lifecycleObserveAbsent(ctx, h.sdk, entry.ResourceID)
	}
	if err != nil {
		return err
	}
	value, _, err := h.sdk.GraphAPI.Teams.GetById(ctx, entry.ResourceID)
	if err != nil {
		return err
	}
	if backing == nil || !strings.EqualFold(backing.ID, entry.ResourceID) || backing.DisplayName == nil || *backing.DisplayName != entry.Fixture ||
		value == nil || !strings.EqualFold(value.ID, entry.ResourceID) || value.DisplayName == nil || *value.DisplayName != entry.Fixture {
		return lab.ErrUnresolved
	}
	if !strings.HasSuffix(entry.Fixture, "-native-team") && (backing.MailNickname == nil || *backing.MailNickname != entry.Fixture) {
		return lab.ErrUnresolved
	}
	unified := false
	for _, kind := range backing.GroupTypes {
		unified = unified || kind == "Unified"
	}
	if !unified {
		return lab.ErrUnresolved
	}
	_, err = h.sdk.GraphAPI.Teams.DeleteById(ctx, entry.ResourceID)
	if err != nil && !labkit.IsHTTP(err, http.StatusNotFound) {
		return err
	}
	// Journal.Recover must not mark this entry cleaned on the receipt alone.
	return lifecycleObserveAbsent(ctx, h.sdk, entry.ResourceID)
}

func (lifecycleCleanup) Restore(context.Context, lab.Entry) error { return lab.ErrUnresolved }

func lifecycleLabConfig(t *testing.T) lab.Config {
	t.Helper()
	cfg, err := lab.Load()
	if err != nil {
		t.Fatal("invalid lab enablement")
	}
	if err := cfg.Require(lab.Consequential); errors.Is(err, lab.ErrDisabled) {
		t.Skip("team lifecycle lab requires explicit read-only, mutation and consequential opt-ins")
	} else if err != nil {
		t.Fatal("invalid team lifecycle enablement")
	}
	return cfg
}

func lifecycleJournal(t *testing.T, cfg lab.Config, sdk *msteams.Client, binding, suffix string) (*lab.Journal, string, string) {
	t.Helper()
	journal, err := lab.NewJournal(cfg.JournalDirectory, binding)
	if err != nil {
		t.Fatal("private lifecycle journal unavailable")
	}
	t.Logf("private recovery journal=%s", journal.FileName())
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), cfg.Timeout)
		defer cancel()
		if _, err := journal.Recover(ctx, map[string]lab.Handler{lifecycleFixtureKind: lifecycleCleanup{sdk: sdk}}); err != nil {
			t.Error("team cleanup remains unresolved; retain private journal for recovery")
		}
		if err := journal.Close(); err != nil {
			t.Error("private lifecycle journal close failed")
		}
	})
	fixture, err := journal.FixtureName(suffix)
	if err != nil {
		t.Fatal("lifecycle fixture allocation failed")
	}
	intent, err := journal.PlanCreate(lifecycleFixtureKind, fixture)
	if err != nil {
		t.Fatal("lifecycle creation intent could not be persisted")
	}
	return journal, fixture, intent
}

// TestAccTeamLifecycle creates a fresh fixture for each creation path. Existing
// resource IDs are never accepted as mutation targets. No tenant roles are set.
func TestAccTeamLifecycle(t *testing.T) {
	cfg := lifecycleLabConfig(t)
	_ = labkit.OracleEnabled(t) // Validate the optional oracle before fixture writes.
	sdk, binding, _ := labkit.SDKClient(t)
	owner, err := loadLifecycleOwner(os.Getenv("MSTEAMS_LAB_TEAM_OWNER_FILE"), binding)
	if err != nil {
		t.Fatal("explicit private same-tenant owner fixture is required")
	}
	for _, mode := range []string{"native-team", "migration"} {
		t.Run(mode, func(t *testing.T) {
			journal, fixture, intent := lifecycleJournal(t, cfg, sdk, binding, mode)
			ctx, cancel := context.WithTimeout(t.Context(), cfg.Timeout)
			defer cancel()
			var id string
			if mode == "native-team" {
				receipt, _, createErr := sdk.GraphAPI.Teams.Create(ctx, team.CreateRequest{
					DisplayName: fixture, Members: []team.InitialMember{{UserID: owner.UserID, Owner: true}}})
				if receipt != nil && lifecycleDirectoryID.MatchString(receipt.TeamID) {
					id = receipt.TeamID
					if err := journal.Applied(intent, id); err != nil {
						t.Fatal("accepted team identity could not be journalled")
					}
				}
				if createErr != nil || receipt == nil || id == "" {
					t.Fatal("native team creation was not accepted; retain journal")
				}
				if err := observeTeamOperation(ctx, sdk, receipt); err != nil {
					t.Fatal("team creation did not complete successfully; retain journal")
				}
			} else {
				request, buildErr := group.NewMicrosoft365Group(fixture, fixture)
				if buildErr != nil {
					t.Fatal("migration fixture input invalid")
				}
				request.OwnerIDs, request.MemberIDs = []string{owner.UserID}, []string{owner.UserID}
				created, _, createErr := sdk.GraphAPI.Groups.Create(ctx, request)
				if created != nil && lifecycleDirectoryID.MatchString(created.ID) {
					if err := journal.Applied(intent, created.ID); err != nil {
						t.Fatal("migration group identity could not be journalled")
					}
				}
				if createErr != nil || created == nil {
					t.Fatal("migration group creation failed; retain journal")
				}
				id = created.ID
				// A newly created group may not yet be replicated to Teams.
				for attempt := 0; ; attempt++ {
					_, _, err := sdk.GraphAPI.Teams.CreateFromGroup(ctx, id, team.Settings{})
					if err == nil {
						break
					}
					if !labkit.IsHTTP(err, http.StatusNotFound) || attempt == 2 {
						t.Fatal("group teamification failed; retain journal")
					}
					timer := time.NewTimer(10 * time.Second)
					select {
					case <-ctx.Done():
						timer.Stop()
						t.Fatal("group replication timed out; retain journal")
					case <-timer.C:
					}
				}
			}
			cancel()
			checkLifecycleTeam(t, cfg, sdk, id, fixture, owner.UserID)
			deleteCtx, stop := context.WithTimeout(t.Context(), cfg.Timeout)
			defer stop()
			// The same ownership-checked journal handler performs the explicit
			// delete, verifies both resource absences and only then persists completion.
			if _, err := journal.Recover(deleteCtx, map[string]lab.Handler{lifecycleFixtureKind: lifecycleCleanup{sdk: sdk}}); err != nil {
				t.Fatal("explicit owned-team deletion remains unresolved")
			}
			if err := lifecycleObserveAbsent(deleteCtx, sdk, id); err != nil {
				t.Fatal("team/group readback did not confirm deletion")
			}
			t.Log("team lifecycle observations passed; education and delegated qualification remain separate")
		})
	}
}

func checkLifecycleTeam(t *testing.T, cfg lab.Config, sdk *msteams.Client, id, fixture, ownerID string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), cfg.Timeout)
	defer cancel()
	backing, _, err := sdk.GraphAPI.Groups.GetByID(ctx, id, group.ReadOptions{})
	if err != nil || backing == nil || backing.DisplayName == nil || *backing.DisplayName != fixture {
		t.Fatal("group read did not confirm creation")
	}
	value, _, err := sdk.GraphAPI.Teams.GetById(ctx, id)
	if err != nil || value == nil || value.DisplayName == nil || *value.DisplayName != fixture {
		t.Fatal("team read did not confirm creation")
	}
	comparePowerShellTeam(t, ctx, backing, value, fixture, ownerID)
	tenantTeams, err := sdk.GraphAPI.Teams.ListAll(ctx, team.ListOptions{Filter: "displayName eq '" + fixture + "'", MaxPages: 16})
	if err != nil {
		t.Fatal("bounded tenant team list did not complete")
	}
	joinedTeams, err := sdk.GraphAPI.Teams.ListJoinedAll(ctx, ownerID, client.PagingOptions{MaxPages: 16})
	if err != nil {
		t.Fatal("bounded joined-team list did not complete")
	}
	for _, listed := range [][]team.Team{tenantTeams.Items, joinedTeams.Items} {
		found := false
		for _, value := range listed {
			found = found || strings.EqualFold(value.ID, id)
		}
		if !found {
			t.Fatal("tenant/user team list did not confirm fixture")
		}
	}
	description, disabled := "SDK lifecycle updated description", false
	if _, err := sdk.GraphAPI.Groups.UpdateByID(ctx, id, group.UpdateRequest{Description: &description}); err != nil {
		t.Fatal("group description update failed")
	}
	if _, err := sdk.GraphAPI.Teams.UpdateById(ctx, id, team.Settings{FunSettings: &team.FunSettings{AllowGiphy: &disabled}}); err != nil {
		t.Fatal("team settings update failed")
	}
	backing, _, err = sdk.GraphAPI.Groups.GetByID(ctx, id, group.ReadOptions{})
	if err != nil || backing == nil || backing.Description == nil || *backing.Description != description {
		t.Fatal("group readback did not confirm description update")
	}
	value, _, err = sdk.GraphAPI.Teams.GetById(ctx, id)
	if err != nil || value == nil || value.FunSettings == nil || value.FunSettings.AllowGiphy == nil || *value.FunSettings.AllowGiphy {
		t.Fatal("team readback did not confirm settings update")
	}
	comparePowerShellTeam(t, ctx, backing, value, fixture, ownerID)
	cancel()
	for _, archived := range []bool{true, false} {
		actionCtx, stop := context.WithTimeout(t.Context(), cfg.Timeout)
		defer stop()
		var receipt *team.OperationReceipt
		if archived {
			receipt, _, err = sdk.GraphAPI.Teams.Archive(actionCtx, id, team.ArchiveOptions{})
		} else {
			receipt, _, err = sdk.GraphAPI.Teams.Unarchive(actionCtx, id)
		}
		if err != nil || receipt == nil {
			stop()
			t.Fatal("archive transition was not accepted; do not resubmit")
		}
		if err := observeTeamOperation(actionCtx, sdk, receipt); err != nil {
			t.Fatal("archive operation did not complete successfully; retain journal")
		}
		value, _, err = sdk.GraphAPI.Teams.GetById(actionCtx, id)
		if err != nil || value == nil || value.IsArchived == nil || *value.IsArchived != archived {
			stop()
			t.Fatal("team readback did not confirm archive transition")
		}
		comparePowerShellTeam(t, actionCtx, backing, value, fixture, ownerID)
		stop()
	}
	photoCtx, stop := context.WithTimeout(t.Context(), cfg.Timeout)
	defer stop()
	var photo bytes.Buffer
	pixels := image.NewRGBA(image.Rect(0, 0, 48, 48))
	draw.Draw(pixels, pixels.Bounds(), image.NewUniform(color.RGBA{R: 40, G: 110, B: 190, A: 255}), image.Point{}, draw.Src)
	if err := jpeg.Encode(&photo, pixels, nil); err != nil {
		t.Fatal("synthetic valid JPEG unavailable")
	}
	if _, err := sdk.GraphAPI.Teams.UploadPicture(photoCtx, id, io.NopCloser(bytes.NewReader(photo.Bytes()))); err != nil {
		t.Fatal("owned-team picture upload failed")
	}
	// Graph may resize/re-encode a stored photo. Confirm a nonempty valid JPEG,
	// rather than inventing a server byte-identity guarantee.
	var downloaded bytes.Buffer
	response, count, err := sdk.GraphAPI.Scope().Download(photoCtx, client.Request{Method: http.MethodGet,
		Path: []string{"v1.0", "groups", id, "photo", "$value"}}, &downloaded, team.MaxPictureBytes)
	if err != nil || response == nil || response.StatusCode() != http.StatusOK || count == 0 {
		t.Fatal("uploaded group photo readback failed")
	}
	if _, err := jpeg.DecodeConfig(bytes.NewReader(downloaded.Bytes())); err != nil {
		t.Fatal("stored group photo was not a valid JPEG")
	}
}

func observeTeamOperation(ctx context.Context, sdk *msteams.Client, receipt *team.OperationReceipt) error {
	if receipt == nil || receipt.TeamID == "" || receipt.OperationID == "" {
		return client.ErrRequest
	}
	_, err := observeOperation(ctx, func(ctx context.Context) (*teamoperation.Operation, *resty.Response, error) {
		return sdk.GraphAPI.Teams.GetOperationById(ctx, receipt.TeamID, receipt.OperationID)
	})
	return err
}

// Tests schedule explicit native status reads; each caller selects its API route.
func observeOperation(ctx context.Context, read func(context.Context) (*teamoperation.Operation, *resty.Response, error)) (*teamoperation.Operation, error) {
	for {
		value, response, err := read(ctx)
		if err != nil {
			return nil, err
		}
		if value == nil || value.Status == nil {
			return value, client.ErrDecode
		}
		switch *value.Status {
		case teamoperation.Succeeded:
			return value, nil
		case teamoperation.NotStarted, teamoperation.InProgress:
		default:
			return value, errors.New("team operation did not succeed")
		}
		// Graph requires operation reads more than 30 seconds apart.
		delay := 31 * time.Second
		retryAfter := strings.TrimSpace(response.Header().Get("Retry-After"))
		if seconds, err := strconv.ParseUint(retryAfter, 10, 64); err == nil || errors.Is(err, strconv.ErrRange) {
			const maxSeconds = uint64((1<<63 - 1) / time.Second)
			delay = max(delay, time.Duration(min(seconds, maxSeconds))*time.Second)
		} else if date, err := http.ParseTime(retryAfter); err == nil {
			delay = max(delay, time.Until(date))
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return value, ctx.Err()
		case <-timer.C:
		}
	}
}

func lifecycleObserveAbsent(ctx context.Context, sdk *msteams.Client, id string) error {
	for {
		_, _, groupErr := sdk.GraphAPI.Groups.GetByID(ctx, id, group.ReadOptions{})
		_, _, teamErr := sdk.GraphAPI.Teams.GetById(ctx, id)
		missing := func(err error) bool {
			var apiError *client.APIError
			return errors.As(err, &apiError) && apiError.Backend == client.Graph && apiError.StatusCode == http.StatusNotFound
		}
		if missing(groupErr) && missing(teamErr) {
			return nil
		}
		for _, err := range []error{groupErr, teamErr} {
			if err != nil && !missing(err) {
				return err
			}
		}
		timer := time.NewTimer(2 * time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func TestAccRecoverTeamLifecycle(t *testing.T) {
	cfg := lifecycleLabConfig(t)
	sdk, binding, _ := labkit.SDKClient(t)
	file := os.Getenv("MSTEAMS_LAB_RECOVERY_JOURNAL")
	if file == "" {
		t.Skip("explicit private recovery journal is required")
	}
	journal, err := lab.OpenJournal(file, binding)
	if err != nil {
		t.Fatal("private lifecycle recovery journal unavailable for this binding")
	}
	defer func() { _ = journal.Close() }()
	ctx, cancel := context.WithTimeout(t.Context(), cfg.Timeout)
	defer cancel()
	if _, err := journal.Recover(ctx, map[string]lab.Handler{lifecycleFixtureKind: lifecycleCleanup{sdk: sdk}}); err != nil {
		t.Fatal("lifecycle recovery remains unresolved")
	}
}
